package liftrs

import (
	"fmt"
	"io"
	"math"
	"sync"
	"time"
)

// ResidentIOStats separates backing-file requests from logical encoder I/O.
// Backing calls can still hit the OS page cache; these are not physical disk
// measurements. ResidentBytes is a peak, while the other byte/call totals sum.
// Load/Flush are included in complete encoding time, not FFT phase clocks.
type ResidentIOStats struct {
	BorrowedCalls, BorrowedValues                               uint64 `json:",omitempty"` // Successful synchronous updates; values avoid both staging copies.
	ResidentBytes, ReadCalls, ReadBytes, WriteCalls, WriteBytes uint64
	CachedReadBytes, CachedWriteBytes, LoadBytes, FlushBytes    uint64
	Load, Flush                                                 time.Duration
}

// residentExtent retains a fixed serialized prefix of one private file region
// across stages. It is not a checkpoint or LRU: uncached bytes go straight to
// the existing file. A fixed prefix avoids scan eviction between full passes.
// Readers/writers may overlap only as already allowed by the file executor.
type residentExtent struct {
	file           wordFile
	offset, length uint64
	data           []byte
	mu             sync.Mutex
	dirty          bool
	stats          ResidentIOStats
}

const residentChunk = 8 << 20

// allocateResidentExtent allocates private storage only. Callers must preload it
// or establish the coefficient workspace's write-before-read invariant.
func allocateResidentExtent(file wordFile, offset, length, capacity uint64) (*residentExtent, error) {
	if file == nil || length == 0 || capacity == 0 || capacity > length || capacity > uint64(^uint(0)>>1) || offset > math.MaxInt64 || length > math.MaxInt64-offset {
		return nil, fmt.Errorf("resident extent/capacity")
	}
	r := &residentExtent{file: file, offset: offset, length: length, data: make([]byte, int(capacity))}
	r.stats.ResidentBytes = capacity
	return r, nil
}

func newResidentExtent(file wordFile, offset, length, capacity uint64, notice func(string, uint64, uint64)) (*residentExtent, error) {
	r, err := allocateResidentExtent(file, offset, length, capacity)
	if err != nil {
		return nil, err
	}
	began := time.Now()
	if notice != nil {
		notice("file-resident-load", 0, capacity)
	}
	for done := uint64(0); done < capacity; {
		take := min(uint64(residentChunk), capacity-done)
		n, err := file.ReadAt(r.data[done:done+take], int64(offset+done))
		r.stats.ReadCalls++
		r.stats.ReadBytes += uint64(n)
		r.stats.LoadBytes += uint64(n)
		if n != int(take) || (err != nil && err != io.EOF) {
			if err == nil {
				err = io.ErrUnexpectedEOF
			}
			return nil, err
		}
		done += take
		if notice != nil {
			notice("file-resident-load", done, capacity)
		}
	}
	r.stats.Load = time.Since(began)
	return r, nil
}

func (r *residentExtent) ReadAt(p []byte, offset int64) (int, error) {
	if offset < 0 || uint64(offset) < r.offset || uint64(offset)-r.offset > r.length || uint64(len(p)) > r.length-(uint64(offset)-r.offset) {
		return 0, io.ErrUnexpectedEOF
	}
	position := uint64(offset) - r.offset
	cached := 0
	if position < uint64(len(r.data)) {
		r.mu.Lock()
		cached = copy(p, r.data[position:])
		r.stats.CachedReadBytes += uint64(cached)
		r.mu.Unlock()
	}
	if cached == len(p) {
		return cached, nil
	}
	n, err := r.file.ReadAt(p[cached:], offset+int64(cached))
	r.mu.Lock()
	r.stats.ReadCalls++
	r.stats.ReadBytes += uint64(n)
	r.mu.Unlock()
	return cached + n, err
}

func (r *residentExtent) WriteAt(p []byte, offset int64) (int, error) {
	if offset < 0 || uint64(offset) < r.offset || uint64(offset)-r.offset > r.length || uint64(len(p)) > r.length-(uint64(offset)-r.offset) {
		return 0, io.ErrShortWrite
	}
	position := uint64(offset) - r.offset
	cached := 0
	if position < uint64(len(r.data)) {
		r.mu.Lock()
		cached = copy(r.data[position:], p)
		r.dirty = r.dirty || cached != 0
		r.stats.CachedWriteBytes += uint64(cached)
		r.mu.Unlock()
	}
	if cached == len(p) {
		return cached, nil
	}
	n, err := r.file.WriteAt(p[cached:], offset+int64(cached))
	r.mu.Lock()
	r.stats.WriteCalls++
	r.stats.WriteBytes += uint64(n)
	r.mu.Unlock()
	return cached + n, err
}

// flush runs only after the executor joins pending reads. Keep dirty state on
// failure so an explicit retry can succeed; callers must not publish on error.
func (r *residentExtent) flush(notice func(string, uint64, uint64)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.dirty {
		return nil
	}
	began := time.Now()
	defer func() { r.stats.Flush += time.Since(began) }()
	size := uint64(len(r.data))
	if notice != nil {
		notice("file-resident-flush", 0, size)
	}
	for done := uint64(0); done < size; {
		take := min(uint64(residentChunk), size-done)
		n, err := r.file.WriteAt(r.data[done:done+take], int64(r.offset+done))
		r.stats.WriteCalls++
		r.stats.WriteBytes += uint64(n)
		r.stats.FlushBytes += uint64(n)
		if n != int(take) || err != nil {
			if err == nil {
				err = io.ErrShortWrite
			}
			return err
		}
		done += take
		if notice != nil {
			notice("file-resident-flush", done, size)
		}
	}
	r.dirty = false
	return nil
}

func (r *residentExtent) snapshot() ResidentIOStats {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stats
}

func (r fileRegion) readPhysical(p []byte, offset int64) (int, error) {
	if r.native != nil {
		return 0, fmt.Errorf("native workspace requires native views")
	}
	if r.resident != nil {
		return r.resident.ReadAt(p, offset)
	}
	return r.file.ReadAt(p, offset)
}
func (r fileRegion) writePhysical(p []byte, offset int64) (int, error) {
	if r.native != nil {
		return 0, fmt.Errorf("native workspace requires native views")
	}
	if r.resident != nil {
		return r.resident.WriteAt(p, offset)
	}
	return r.file.WriteAt(p, offset)
}

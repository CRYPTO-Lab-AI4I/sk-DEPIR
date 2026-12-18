//go:build linux && amd64

package liftrs

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

func stridedSlot(role, row, column, edge uint64) uint64 {
	return (role << 30) ^ (row*edge+column)*13 ^ 7
}

// A bounded pair shares one sparse row band. Each row has the true domain's
// serialized spacing, but the two regions sit side by side rather than in two
// full-domain row bands. This measures row-stride I/O, not a full matrix transpose.
func stridedLocalIO(t *testing.T, dir, out string, s int, edge, stride uint64, mode string, concurrency ...int) map[string]any {
	t.Helper()
	readers := 1
	if len(concurrency) > 1 {
		t.Fatal("one optional read concurrency")
	}
	if len(concurrency) == 1 {
		readers = concurrency[0]
	}
	if readers != 1 && readers != 4 && readers != 16 {
		t.Fatal("read concurrency must be1,4 or16")
	}
	logical := edge * stride * 8
	physical := edge * stride * 5
	path := filepath.Join(dir, "strided-band.bin")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = f.Truncate(int64(physical)); err != nil {
		t.Fatal(err)
	}
	region, err := newFieldRegion(f, 0, logical, 2*s)
	if err != nil {
		t.Fatal(err)
	}
	a, b := make([]byte, edge*edge*8), make([]byte, edge*edge*8)
	staging := make([]byte, edge*5)
	for role, data := range [][]byte{a, b} {
		for r := uint64(0); r < edge; r++ {
			for c := uint64(0); c < edge; c++ {
				binary.LittleEndian.PutUint64(data[(r*edge+c)*8:], stridedSlot(uint64(role), r, c, edge))
			}
		}
		for r := uint64(0); r < edge; r++ {
			if n, e := region.writeFieldsBuffer(data[r*edge*8:(r+1)*edge*8], int64((r*stride+uint64(role)*edge)*8), staging); e != nil || uint64(n) != edge*8 {
				t.Fatal(n, e)
			}
		}
	}
	if err = f.Sync(); err != nil {
		t.Fatal(err)
	}
	var samples []map[string]any
	for _, inverse := range []bool{false, true} {
		advice := 0
		if mode == "advised-eviction" {
			// Linux/amd64 POSIX_FADV_DONTNEED=4, own fsynced file only. Success is an
			// accepted advisory request, not proof of cold device/controller caches.
			_, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
			advice = int(errno)
		} else {
			if e := stridedReadPair(region, a, b, edge, stride, readers); e != nil {
				t.Fatal(e)
			}
		}
		runtime.GC()
		start := time.Now()
		if e := stridedReadPair(region, a, b, edge, stride, readers); e != nil {
			t.Fatal(e)
		}
		read := time.Since(start).Seconds()
		start = time.Now()
		transposeSquareSlots(a, edge, 8)
		transposeSquareSlots(b, edge, 8)
		layout := time.Since(start).Seconds()
		start = time.Now()
		// Exchange the transposed pair. Repeating the operation restores every slot.
		for role, data := range [][]byte{b, a} {
			for r := uint64(0); r < edge; r++ {
				if n, e := region.writeFieldsBuffer(data[r*edge*8:(r+1)*edge*8], int64((r*stride+uint64(role)*edge)*8), staging); e != nil || uint64(n) != edge*8 {
					t.Fatal(n, e)
				}
			}
		}
		write := time.Since(start).Seconds()
		start = time.Now()
		if e := f.Sync(); e != nil {
			t.Fatal(e)
		}
		flush := time.Since(start).Seconds()
		for role := uint64(0); role < 2; role++ {
			for r := uint64(0); r < edge; r++ {
				row := a[:edge*8]
				if n, e := region.ReadAt(row, int64((r*stride+role*edge)*8)); e != nil || uint64(n) != edge*8 {
					t.Fatal(n, e)
				}
				for c := uint64(0); c < edge; c++ {
					want := stridedSlot(role, r, c, edge)
					if !inverse {
						want = stridedSlot(1-role, c, r, edge)
					}
					if binary.LittleEndian.Uint64(row[c*8:]) != want {
						t.Fatal("strided coordinate", role, r, c)
					}
				}
			}
		}
		sample := map[string]any{"inverse": inverse, "read_seconds": read, "layout_seconds": layout, "write_seconds": write, "flush_seconds": flush,
			"advice_errno": advice, "read_calls": 2 * edge, "write_calls": 2 * edge, "read_bytes": 2 * edge * edge * 5, "write_bytes": 2 * edge * edge * 5, "coordinates_match": true}
		samples = append(samples, sample)
		streamTileEvent(fmt.Sprintf("strided-s%d-%s", s, mode), "progress", uint64(len(samples)), 2, "passes", nil)
	}
	// Persist just the active rows plus recipe. Sparse unused holes are not data.
	// The next case can reuse the scratch file after this durable capture.
	target := filepath.Join(out, fmt.Sprintf("active-s%d-%s-r%d.bin", s, mode, readers))
	dst, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	for role := uint64(0); role < 2; role++ {
		for r := uint64(0); r < edge; r++ {
			row := a[:edge*8]
			if _, e = region.ReadAt(row, int64((r*stride+role*edge)*8)); e != nil {
				t.Fatal(e)
			}
			layout, e := newFieldByteLayout(2 * s)
			if e != nil {
				t.Fatal(e)
			}
			if e = layout.encode(row, staging); e != nil {
				t.Fatal(e)
			}
			if n, e := dst.Write(staging); e != nil || n != len(staging) {
				t.Fatal(n, e)
			}
		}
	}
	if e = dst.Sync(); e != nil {
		t.Fatal(e)
	}
	if e = dst.Close(); e != nil {
		t.Fatal(e)
	}
	return map[string]any{"readers": readers, "read_staging_bytes": uint64(readers) * edge * 5, "s": s, "edge": edge, "stride_slots": stride, "stride_bytes": stride * 5,
		"mode": mode, "sparse_extent_bytes": physical, "active_bytes": 2 * edge * edge * 5, "tile_bytes": 2 * edge * edge * 8, "staging_bytes": edge * 5,
		"active_path": target, "samples": samples, "scope": "Synthetic side-by-side pair at actual field row spacing;own-file eviction advisory only,not full-domain/cold consumer SSD calibration."}
}

func TestStreamingStridedLocalCPU(t *testing.T) {
	for _, mode := range []string{"warm", "advised-eviction"} {
		stridedLocalIO(t, t.TempDir(), t.TempDir(), 17, 8, 64, mode)
	}
}

func TestStreamingStridedLocalProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	active := os.Getenv("PIR_STREAM_ACTIVE_CACHE")
	if out == "" || cache == "" || active == "" {
		t.Skip("explicit bounded local true-stride probe")
	}
	var rows []map[string]any
	for _, s := range []int{17, 18} {
		for _, mode := range []string{"warm", "advised-eviction"} {
			rows = append(rows, stridedLocalIO(t, cache, active, s, 2048, uint64(1)<<uint(s), mode))
			raw, e := json.MarshalIndent(rows, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(out, "cases.json"), raw, 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
}

// Only the opt-in I/O experiment calls this helper. Concurrent readers own
// disjoint row destinations and one conversion buffer each. All reads complete
// before transpose/write. A bounded job queue prevents error-path deadlocks;
// errors are returned after every worker joins. The production encoder is unchanged.
func stridedReadPair(region fileRegion, a, b []byte, edge, stride uint64, readers int) error {
	if edge == 0 || edge > 1<<20 || stride < 2*edge || uint64(len(a)) != edge*edge*8 || len(b) != len(a) || (readers != 1 && readers != 4 && readers != 16) {
		return fmt.Errorf("strided reader shape/concurrency")
	}

	if readers == 1 {
		raw := make([]byte, edge*5)
		for role, data := range [][]byte{a, b} {
			for r := uint64(0); r < edge; r++ {
				if n, e := region.readFieldsBuffer(data[r*edge*8:(r+1)*edge*8], int64((r*stride+uint64(role)*edge)*8), raw); e != nil {
					return e
				} else if uint64(n) != edge*8 {
					return io.ErrUnexpectedEOF
				}
			}
		}
		return nil
	}
	jobs := make(chan uint64, 2*edge)
	for j := uint64(0); j < 2*edge; j++ {
		jobs <- j
	}
	close(jobs)
	errors := make(chan error, readers)
	var wg sync.WaitGroup
	for worker := 0; worker < readers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			raw := make([]byte, edge*5)
			for job := range jobs {
				role, row := job/edge, job%edge
				data := a
				if role == 1 {
					data = b
				}
				n, e := region.readFieldsBuffer(data[row*edge*8:(row+1)*edge*8], int64((row*stride+role*edge)*8), raw)
				if e == nil && uint64(n) != edge*8 {
					e = io.ErrUnexpectedEOF
				}
				if e != nil {
					errors <- e
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errors)
	for e := range errors {
		return e
	}
	return nil
}

func TestStreamingStridedReadersCPU(t *testing.T) {
	for _, readers := range []int{1, 4, 16} {
		stridedLocalIO(t, t.TempDir(), t.TempDir(), 17, 8, 64, "warm", readers)
	}
	// A failed reader must not strand the producer or another worker.
	if e := stridedReadPair(fileRegion{}, make([]byte, 512), make([]byte, 512), 8, 64, 16); e == nil {
		t.Fatal("read failure accepted")
	}
}

func TestStreamingStridedReadersProfile(t *testing.T) {
	out, cache, active := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE"), os.Getenv("PIR_STREAM_ACTIVE_CACHE")
	if out == "" || cache == "" || active == "" {
		t.Skip("explicit bounded read concurrency probe")
	}
	var rows []map[string]any
	for _, s := range []int{17, 18} {
		for _, mode := range []string{"warm", "advised-eviction"} {
			for _, readers := range []int{1, 4, 16} {
				rows = append(rows, stridedLocalIO(t, cache, active, s, 2048, uint64(1)<<uint(s), mode, readers))
				data, e := json.MarshalIndent(rows, "", "  ")
				if e != nil {
					t.Fatal(e)
				}
				if e = os.WriteFile(filepath.Join(out, "cases.json"), data, 0600); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
}

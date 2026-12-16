package liftrs

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sync"
)

// packedMessageReader borrows an immutable, tightly packed local message file.
// Its internal ReaderAt boundary exposes aligned uint32 base-field slots to the
// existing prefix schedule, without an expanded input file or full input array.
// Only aligned, in-range requests of at most maxWords are supported. Calls are
// serialized because they reuse scratch. File ownership remains with the caller.
// File identity checks detect ordinary mutation, not adversarial inode/mtime reuse.
type packedMessageReader struct {
	source                          io.ReaderAt // Range sources verify chunks; local files additionally retain inode checks.
	mu                              sync.Mutex
	file                            *os.File
	identity                        os.FileInfo
	elements, maxWords, packedBytes uint64
	bits                            int
	scratch                         []byte
	ReadCalls, ReadBytes            uint64 // Physical packed payload reads, excluding constructor/padding metadata checks.
}

func newPackedMessageReader(file *os.File, elements uint64, s int, maxWords, hostLimit uint64) (*packedMessageReader, error) {
	if file == nil {
		return nil, fmt.Errorf("packed message file")
	}
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() < 0 {
		return nil, fmt.Errorf("packed message file extent")
	}
	reader, err := newPackedMessageSource(file, uint64(info.Size()), elements, s, maxWords, hostLimit)
	if err != nil {
		return nil, err
	}
	after, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !sameCodeFile(info, after) {
		return nil, fmt.Errorf("packed message changed during admission")
	}
	reader.file = file
	reader.identity = after
	return reader, nil
}

// Both local and range inputs share packed-window bounds, padding and decoding.
// A range source must verify every returned byte against its trusted manifest.
func newPackedMessageSource(source io.ReaderAt, size, elements uint64, s int, maxWords, hostLimit uint64) (*packedMessageReader, error) {
	if source == nil || s < 2 || s > 20 || elements == 0 || elements > 1<<40 || maxWords == 0 || maxWords > 1<<40 {
		return nil, fmt.Errorf("packed message shape")
	}
	maxWords = min(maxWords, elements)
	capacity := (maxWords*uint64(s)+7)/8 + 1
	if capacity > hostLimit || capacity > uint64(^uint(0)>>1) {
		return nil, fmt.Errorf("packed message staging cap")
	}
	expected := (elements*uint64(s) + 7) / 8
	if size != expected {
		return nil, fmt.Errorf("packed message file extent")
	}
	if used := elements * uint64(s) % 8; used != 0 {
		var tail [1]byte
		if _, err := source.ReadAt(tail[:], int64(size-1)); err != nil {
			return nil, err
		}
		if tail[0]>>used != 0 {
			return nil, fmt.Errorf("packed message nonzero padding")
		}
	}
	return &packedMessageReader{source: source, elements: elements, maxWords: maxWords, packedBytes: size, bits: s, scratch: make([]byte, capacity)}, nil
}

func (r *packedMessageReader) ReadAt(out []byte, offset int64) (int, error) {
	if r == nil || (r.file == nil && r.source == nil) {
		return 0, fmt.Errorf("nil packed message")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if offset < 0 || offset%4 != 0 || len(out)%4 != 0 {
		return 0, fmt.Errorf("packed message aligned slots required")
	}
	first, count := uint64(offset/4), uint64(len(out)/4)
	if first > r.elements || count > r.elements-first || count > r.maxWords {
		return 0, fmt.Errorf("packed message read extent")
	}
	if r.file != nil {
		info, err := r.file.Stat()
		if err != nil {
			return 0, err
		}
		if !sameCodeFile(r.identity, info) {
			return 0, fmt.Errorf("packed message changed")
		}
	}
	if count == 0 {
		return 0, nil
	}
	bit := first * uint64(r.bits)
	head := bit % 8
	raw := r.scratch[:(head+count*uint64(r.bits)+7)/8]
	source := r.source
	if source == nil {
		source = r.file
	}
	n, err := source.ReadAt(raw, int64(bit/8))
	r.ReadCalls++
	r.ReadBytes += uint64(n)
	if n != len(raw) || err != nil {
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		return 0, err
	}
	if r.file != nil {
		after, err := r.file.Stat()
		if err != nil {
			return 0, err
		}
		if !sameCodeFile(r.identity, after) {
			return 0, fmt.Errorf("packed message changed during read")
		}
	}
	acc := uint64(raw[0]) >> head
	available, next := 8-head, 1
	mask := uint64(1)<<uint(r.bits) - 1
	for j := uint64(0); j < count; j++ {
		for available < uint64(r.bits) {
			acc |= uint64(raw[next]) << available
			available += 8
			next++
		}
		binary.LittleEndian.PutUint32(out[j*4:], uint32(acc&mask))
		acc >>= uint(r.bits)
		available -= uint64(r.bits)
	}
	return len(out), nil
}

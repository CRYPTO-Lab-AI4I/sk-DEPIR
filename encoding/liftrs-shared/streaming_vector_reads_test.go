package liftrs

import (
	"encoding/binary"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"
)

type vectorReadMemory struct {
	data       []byte
	read       func(int64) error
	writeError error
}

func (m *vectorReadMemory) ReadAt(out []byte, offset int64) (int, error) {
	if m.read != nil {
		if err := m.read(offset); err != nil {
			return 0, err
		}
	}
	if offset < 0 || offset >= int64(len(m.data)) {
		return 0, io.EOF
	}
	n := copy(out, m.data[offset:])
	if n != len(out) {
		return n, io.EOF
	}
	return n, nil
}
func (m *vectorReadMemory) WriteAt(in []byte, offset int64) (int, error) {
	if m.writeError != nil {
		return 0, m.writeError
	}
	if offset < 0 || int64(len(in)) > int64(len(m.data))-offset {
		return 0, io.ErrShortWrite
	}
	return copy(m.data[offset:], in), nil
}

func checkVectorReadAhead[Word transposeWord](t *testing.T) {
	width := uint64(8)
	var zero Word
	if _, ok := any(zero).(uint32); ok {
		width = 4
	}
	for _, total := range []uint64{1, 4, 13} {
		const length, capacity = uint64(3), uint64(12)
		input := make([]byte, total*length*width)
		for j := uint64(0); j < total*length; j++ {
			if width == 4 {
				binary.LittleEndian.PutUint32(input[j*width:], uint32(j+1))
			} else {
				binary.LittleEndian.PutUint64(input[j*width:], j+1)
			}
		}
		var expected []byte
		var counters fileFFTStats
		for _, ahead := range []bool{false, true} {
			memory := &vectorReadMemory{data: append([]byte(nil), input...)}
			var stats fileFFTStats
			store := fileWordStore[Word]{file: memory, raw: make([]byte, capacity*width), width: width, stats: &stats}
			var completed uint64
			backend := fileFFTBackend[Word]{Vectors: func(words []Word, columns, inverse bool, first, count uint64) error {
				if !columns || inverse {
					t.Fatal("vector flags")
				}
				for j := range words {
					words[j] ^= Word(first + uint64(j) + 1)
				}
				return nil
			}}
			err := fileVectorBatches(&store, make([]Word, capacity), length, total, true, false, backend, ahead, func(done uint64) {
				if done <= completed || done > total {
					t.Fatal("vector progress", done)
				}
				completed = done
			})
			if err != nil || completed != total {
				t.Fatal("vector batch", err, completed)
			}
			if !ahead {
				expected = append([]byte(nil), memory.data...)
				counters = stats
			} else if !reflect.DeepEqual(expected, memory.data) || stats != counters {
				t.Fatal("read-ahead output/I/O differs", total, stats, counters)
			}
		}
	}
}

func TestStreamingVectorReadAhead(t *testing.T) {
	checkVectorReadAhead[uint32](t)
	checkVectorReadAhead[uint64](t)
	// The next read must start during the current callback, not after its return.
	entered, release := make(chan struct{}), make(chan struct{})
	memory := &vectorReadMemory{data: make([]byte, 8*8), read: func(offset int64) error {
		if offset == 4*8 {
			close(entered)
			<-release
		}
		return nil
	}}
	var stats fileFFTStats
	store := fileWordStore[uint64]{file: memory, raw: make([]byte, 4*8), width: 8, stats: &stats}
	backend := fileFFTBackend[uint64]{Vectors: func(_ []uint64, _, _ bool, first, _ uint64) error {
		if first == 0 {
			select {
			case <-entered:
				close(release)
			case <-time.After(time.Second):
				t.Fatal("next read did not overlap callback")
			}
		}
		return nil
	}}
	if err := fileVectorBatches(&store, make([]uint64, 4), 2, 4, false, false, backend, true, nil); err != nil {
		t.Fatal(err)
	}
}

func TestStreamingVectorReadAheadErrors(t *testing.T) {
	sentinel := errors.New("read-ahead sentinel")
	for _, phase := range []string{"first-read", "next-read", "compute", "write"} {
		memory := &vectorReadMemory{data: make([]byte, 8*8)}
		memory.read = func(offset int64) error {
			if phase == "first-read" || (phase == "next-read" && offset >= 4*8) {
				return sentinel
			}
			return nil
		}
		if phase == "write" {
			memory.writeError = sentinel
		}
		var stats fileFFTStats
		store := fileWordStore[uint64]{file: memory, raw: make([]byte, 4*8), width: 8, stats: &stats}
		backend := fileFFTBackend[uint64]{Vectors: func([]uint64, bool, bool, uint64, uint64) error {
			if phase == "compute" {
				return sentinel
			}
			return nil
		}}
		if err := fileVectorBatches(&store, make([]uint64, 4), 2, 4, false, false, backend, true, nil); err != sentinel {
			t.Fatal("lost error", phase, err)
		}
	}
	// A short prefetched read must propagate without consuming a partial tile.
	short := &vectorReadMemory{data: make([]byte, 6*8)}
	var shortStats fileFFTStats
	shortStore := fileWordStore[uint64]{file: short, raw: make([]byte, 4*8), width: 8, stats: &shortStats}
	noOp := fileFFTBackend[uint64]{Vectors: func([]uint64, bool, bool, uint64, uint64) error { return nil }}
	if err := fileVectorBatches(&shortStore, make([]uint64, 4), 2, 4, false, false, noOp, true, nil); err != io.EOF {
		t.Fatal("short prefetched read", err)
	}
	// Backend failure cannot return while a background read still owns its tile.
	entered, release, returned := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	memory := &vectorReadMemory{data: make([]byte, 8*8), read: func(offset int64) error {
		if offset == 4*8 {
			close(entered)
			<-release
		}
		return nil
	}}
	var stats fileFFTStats
	store := fileWordStore[uint64]{file: memory, raw: make([]byte, 4*8), width: 8, stats: &stats}
	backend := fileFFTBackend[uint64]{Vectors: func([]uint64, bool, bool, uint64, uint64) error { <-entered; return sentinel }}
	go func() {
		returned <- fileVectorBatches(&store, make([]uint64, 4), 2, 4, false, false, backend, true, nil)
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("reader not started")
	}
	select {
	case <-returned:
		t.Fatal("returned while reader owned buffer")
	case <-time.After(10 * time.Millisecond):
	}
	close(release)
	select {
	case err := <-returned:
		if err != sentinel {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("reader was not joined")
	}
}

func TestStreamingVectorReadAheadPlan(t *testing.T) {
	o := fileFFTOptions{Elements: 1 << 22, Width: 8, TileBytes: 8 << 20, TransposeEdge: 512, HostLimit: 64 << 20, InPlace: true, FieldBits: 36, TaylorReads: "coalesced"}
	base, err := newFileFFTPlan(o)
	if err != nil {
		t.Fatal(err)
	}
	o.VectorReadAhead = true
	p, err := newFileFFTPlan(o)
	if err != nil || p.HostPayloadBytes-base.HostPayloadBytes != 2*o.TileBytes {
		t.Fatal("read-ahead buffer ledger", p, err)
	}
	o.HostLimit = p.HostPayloadBytes - 1
	if _, err = newFileFFTPlan(o); err == nil {
		t.Fatal("read-ahead exceeded host admission")
	}
}

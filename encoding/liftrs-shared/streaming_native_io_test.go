package liftrs

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func checkNativeWordsIO[Word transposeWord](t *testing.T, width uint64) {
	t.Helper()
	values := []Word{0, 1, Word(0x87654321), ^Word(0), Word(0x12345678)}
	var expected bytes.Buffer
	if err := binary.Write(&expected, binary.LittleEndian, values); err != nil {
		t.Fatal(err)
	}
	for _, little := range []bool{false, true} {
		if little && !streamingLittleEndian {
			continue // A real big-endian host must never borrow native bytes as LE.
		}
		staging := make([]byte, len(expected.Bytes()))
		encoded := encodeFileWords(values, staging, little)
		if !bytes.Equal(encoded, expected.Bytes()) {
			t.Fatal("native/fallback encoding", width, little)
		}
		decoded := make([]Word, len(values))
		decodeFileWords(decoded, expected.Bytes(), little)
		if !slices.Equal(decoded, values) {
			t.Fatal("native/fallback decoding", width, little)
		}
		if little {
			// Prove the write helper borrows rather than copying a second tile.
			values[0] = 7
			if encoded[0] != 7 {
				t.Fatal("write allocated/copied")
			}
			values[0] = 0
		}
		if len(encodeFileWords([]Word(nil), nil, little)) != 0 {
			t.Fatal("empty encoding")
		}
		decodeFileWords([]Word(nil), nil, little)
	}
	guard := bytes.Repeat([]byte{0xa7}, 13)
	want := append(append(append([]byte{}, guard...), expected.Bytes()...), guard...)
	path := filepath.Join(t.TempDir(), "native-fields")
	if err := os.WriteFile(path, want, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	region, err := newFieldRegion(file, uint64(len(guard)), uint64(expected.Len()), 0)
	if err != nil {
		t.Fatal(err)
	}
	stats := fileFFTStats{}
	store := fileWordStore[Word]{file: region, raw: make([]byte, expected.Len()), width: width, stats: &stats}
	got := make([]Word, len(values))
	if err = store.Read(0, got); err != nil || !slices.Equal(got, values) {
		t.Fatal("unaligned file section", width, err)
	}
	if err = store.Write(0, values); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, want) || !slices.Equal(got, values) {
		t.Fatal("sibling/source bytes changed", width, err)
	}
	if stats.ReadCalls != 1 || stats.WriteCalls != 1 || stats.ReadBytes != uint64(expected.Len()) || stats.WriteBytes != stats.ReadBytes {
		t.Fatal("native counters", stats)
	}
	// Nonzero element offsets and unaligned artifact sections both remain valid.
	if err = store.Read(1, got[:2]); err != nil || !slices.Equal(got[:2], values[1:3]) {
		t.Fatal("element offset", err)
	}
	if err = store.Write(1, values[1:3]); err != nil {
		t.Fatal("element write offset", err)
	}
	if err = store.Read(math.MaxUint64, got[:1]); err == nil {
		t.Fatal("read offset overflow")
	}
	if err = store.Write(math.MaxUint64, values[:1]); err == nil {
		t.Fatal("write offset overflow")
	}
	if err = store.Read(uint64(len(values)), nil); err != nil {
		t.Fatal("empty read", err)
	}
	if err = store.Write(uint64(len(values)), nil); err != nil {
		t.Fatal("empty write", err)
	}
}

func TestStreamingNativeIO(t *testing.T) {
	checkNativeWordsIO[uint32](t, 4)
	checkNativeWordsIO[uint64](t, 8)
}

type nativeIOFault struct {
	n     int
	err   error
	calls int
}

func (f *nativeIOFault) ReadAt(p []byte, _ int64) (int, error) {
	f.calls++
	for j := range p[:f.n] {
		p[j] = 0xff
	}
	return f.n, f.err
}
func (f *nativeIOFault) WriteAt([]byte, int64) (int, error) {
	f.calls++
	return f.n, f.err
}

func TestStreamingNativeIOErrors(t *testing.T) {
	sentinel := errors.New("I/O fault")
	// ReaderAt may return a complete buffer with EOF; retain the old acceptance.
	full := &nativeIOFault{n: 16, err: io.EOF}
	fullStats := fileFFTStats{}
	fullStore := fileWordStore[uint64]{file: full, raw: make([]byte, 16), width: 8, stats: &fullStats}
	fullValues := make([]uint64, 2)
	if err := fullStore.Read(0, fullValues); err != nil || fullValues[0] != math.MaxUint64 || fullValues[1] != math.MaxUint64 {
		t.Fatal("complete read with EOF", err, fullValues)
	}
	for _, c := range []struct {
		n    int
		err  error
		want error
	}{{7, nil, io.ErrUnexpectedEOF}, {7, io.EOF, io.EOF}, {16, sentinel, sentinel}} {
		fault := &nativeIOFault{n: c.n, err: c.err}
		stats := fileFFTStats{}
		store := fileWordStore[uint64]{file: fault, raw: make([]byte, 16), width: 8, stats: &stats}
		values := []uint64{1 << 35, 91}
		if err := store.Read(0, values); !errors.Is(err, c.want) || !slices.Equal(values, []uint64{1 << 35, 91}) {
			t.Fatal("failed read changed words", c, err, values)
		}
		if stats.ReadCalls != 1 || stats.ReadBytes != uint64(c.n) {
			t.Fatal("failed read counters", stats)
		}
	}
	for _, c := range []struct {
		n    int
		err  error
		want error
	}{{7, nil, io.ErrShortWrite}, {7, sentinel, sentinel}, {16, sentinel, sentinel}} {
		fault := &nativeIOFault{n: c.n, err: c.err}
		stats := fileFFTStats{}
		store := fileWordStore[uint64]{file: fault, raw: make([]byte, 16), width: 8, stats: &stats}
		values := []uint64{1 << 35, 91}
		if err := store.Write(0, values); !errors.Is(err, c.want) || !slices.Equal(values, []uint64{1 << 35, 91}) {
			t.Fatal("write error/source changed", c, err)
		}
		if stats.WriteCalls != 1 || stats.WriteBytes != uint64(c.n) {
			t.Fatal("failed write counters", stats)
		}
	}
	fault := &nativeIOFault{}
	store := fileWordStore[uint64]{file: fault, raw: make([]byte, 7), width: 8, stats: &fileFFTStats{}}
	if store.Read(0, []uint64{1}) == nil || store.Write(0, []uint64{1}) == nil || fault.calls != 0 {
		t.Fatal("staging limit bypassed")
	}
}

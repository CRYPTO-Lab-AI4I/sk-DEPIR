package liftrs

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

func rangeFixture(t *testing.T, raw []byte, chunk uint64) (*StreamingRangeReader, StreamingRangeManifest) {
	t.Helper()
	hash := fmt.Sprintf("%x", sha256.Sum256(raw))
	m, err := BuildStreamingRangeManifest(bytes.NewReader(raw), "fixture@v1", uint64(len(raw)), chunk, hash, 1<<20, nil)
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewStreamingRangeReader(bytes.NewReader(raw), m, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	return r, m
}

func TestStreamingRangeReader(t *testing.T) {
	raw := []byte("verified range input with an uneven tail")
	r, m := rangeFixture(t, raw, 7)
	m.Chunks[0] = fmt.Sprintf("%x", sha256.Sum256([]byte("changed")))
	for _, window := range [][2]int{{0, 3}, {4, 17}, {8, 1}, {len(raw) - 2, 5}, {len(raw), 0}} {
		got := make([]byte, window[1])
		want := make([]byte, window[1])
		n, e := r.ReadAt(got, int64(window[0]))
		nn, ee := bytes.NewReader(raw).ReadAt(want, int64(window[0]))
		if n != nn || (e == nil) != (ee == nil) || !bytes.Equal(got, want) {
			t.Fatal("range semantics", window, n, e, got, want)
		}
	}
	var wg sync.WaitGroup
	failures := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 8; j++ {
				got := make([]byte, len(raw))
				if _, e := r.ReadAt(got, 0); e != nil || !bytes.Equal(got, raw) {
					failures <- fmt.Errorf("concurrent range read: %v", e)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(failures)
	for e := range failures {
		t.Fatal(e)
	}

	if _, err := NewStreamingRangeReader(bytes.NewReader(raw), m, 1); err == nil {
		t.Fatal("metadata/buffer cap")
	}
	if _, err := BuildStreamingRangeManifest(bytes.NewReader(append(raw, 1)), "fixture", uint64(len(raw)), 7, r.digest, 1<<20, nil); err == nil {
		t.Fatal("trailing data")
	}
	if _, err := BuildStreamingRangeManifest(bytes.NewReader(raw), "fixture", uint64(len(raw)), 7, "bad", 1<<20, nil); err == nil {
		t.Fatal("digest")
	}
	_, m = rangeFixture(t, raw, 7)
	corrupt := append([]byte(nil), raw...)
	corrupt[9] ^= 1
	checked, err := NewStreamingRangeReader(bytes.NewReader(corrupt), m, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	out := bytes.Repeat([]byte{255}, 14)
	n, err := checked.ReadAt(out, 0)
	if err == nil || n != 7 || !bytes.Equal(out[:7], raw[:7]) || !bytes.Equal(out[7:], bytes.Repeat([]byte{255}, 7)) {
		t.Fatal("corruption leaked unverified data", n, err, out)
	}
	short, err := NewStreamingRangeReader(bytes.NewReader(raw[:8]), m, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = short.ReadAt(out, 7); err == nil {
		t.Fatal("short source")
	}
}

type rangeTestUpload struct {
	bytes.Buffer
	commits, aborts       int
	commit                StreamingUploadCommit
	failWrite, failCommit bool
}

func (u *rangeTestUpload) Write(data []byte) (int, error) {
	if u.failWrite {
		return 0, io.ErrClosedPipe
	}
	return u.Buffer.Write(data)
}
func (u *rangeTestUpload) Commit(c StreamingUploadCommit) error {
	u.commits++
	u.commit = c
	if u.failCommit {
		return io.ErrClosedPipe
	}
	if c.Bytes != uint64(u.Len()) || c.OutputSHA256 != fmt.Sprintf("%x", sha256.Sum256(u.Bytes())) {
		return fmt.Errorf("upload extent/digest")
	}
	return nil
}
func (u *rangeTestUpload) Abort() error { u.aborts++; return nil }

func rangeClientFixture(t *testing.T, s int) (*StreamingCodeRanges, *StreamingRangeReader, []byte) {
	t.Helper()

	_, raw, message, _ := coefficientFileFixture(t, s)
	source, _ := rangeFixture(t, raw, 17)
	code, err := OpenStreamingCodeRanges(source, ScalingCodeLimits{1 << uint(2*s), 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	inputPath := filepath.Join(t.TempDir(), "packed")
	writePackedMessageFixture(t, inputPath, message, s)
	packed, err := os.ReadFile(inputPath)
	if err != nil {
		t.Fatal(err)
	}
	input, _ := rangeFixture(t, packed, 3)
	return code, input, message
}

func TestStreamingRangePlan(t *testing.T) {
	code, input, message := rangeClientFixture(t, 4)
	source := code.source
	for _, backend := range []string{"cpu", "cuda"} {
		o := smallPublicClientOptions(backend, "/trusted/plugin.so")
		o.DiskMode = "reuse"
		o.FieldPacking = "byte"
		p, err := PlanStreamingRangeClient(code, input, o)
		if err != nil {
			t.Fatal(err)
		}
		if p.LocalFileBytes != p.Numerical.WorkspaceBytes || p.HostBytes != p.Numerical.EncodingHostBytes+p.Numerical.ManagedHostReserveBytes+source.ResourceBytes()+input.ResourceBytes() {
			t.Fatal("range resource ledger", p)
		}
		o.HostBufferLimit = p.Numerical.EncodingHostBytes + p.Numerical.ManagedHostReserveBytes
		if _, err = PlanStreamingRangeClient(code, input, o); err == nil {
			t.Fatal("range metadata omitted from host cap")
		}
	}
	p, err := newPackedMessageSource(input, input.size, code.header.K, 4, code.header.K, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len(message))
	if _, err = p.ReadAt(got, 0); err != nil || !reflect.DeepEqual(got, message) {
		t.Fatal("packed range decoder", err)
	}
	upload := &rangeTestUpload{}
	if _, err = EncodeStreamingRanges(code, input, [2]*os.File{}, upload, "bad", smallPublicClientOptions("cpu", ""), nil); err == nil || upload.commits != 0 || upload.aborts != 1 {
		t.Fatal("preflight must abort provisional output", err)
	}
}

func TestStreamingRangeFieldAndUpload(t *testing.T) {
	for _, bits := range []int{20, 36} {
		width := uint64(4)
		if bits > 32 {
			width = 8
		}
		raw := make([]byte, width*2)
		if width == 4 {
			binary.LittleEndian.PutUint32(raw, uint32(1)<<uint(bits))
		} else {
			binary.LittleEndian.PutUint64(raw, uint64(1)<<uint(bits))
		}
		r := checkedCodeRange{bytes.NewReader(raw), width, bits}
		if _, err := r.ReadAt(make([]byte, width*2), 0); err == nil {
			t.Fatal("invalid range field value", bits)
		}
		if _, err := r.ReadAt(make([]byte, width), 1); err == nil {
			t.Fatal("misaligned range field")
		}
	}
	writer := &rangeUploadWriter{target: io.Discard, limit: 4}
	if _, err := writer.Write(make([]byte, 5)); err == nil || writer.written != 0 {
		t.Fatal("unbounded upload")
	}
	if n, err := writer.Write(make([]byte, 4)); err != nil || n != 4 {
		t.Fatal("bounded upload", err)
	}
}

// Stop at metadata admission, before arithmetic or file mutation. This checks the
// transport boundary without depending on native code or a scheduler allocation.
func TestStreamingRangePrefixAdmission(t *testing.T) {
	_, raw, message, _ := coefficientFileFixture(t, 4)
	source, _ := rangeFixture(t, raw, 17)
	code, err := OpenStreamingCodeRanges(source, ScalingCodeLimits{1 << 10, 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "packed")
	writePackedMessageFixture(t, path, message, 4)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	input, _ := rangeFixture(t, data, 3)
	options := smallPublicClientOptions("cpu", "")
	options.DiskMode = "reuse"
	plan, err := PlanStreamingRangeClient(code, input, options)
	if err != nil {
		t.Fatal(err)
	}
	p := plan.Numerical.internal
	packed, err := newPackedMessageSource(input, input.size, code.header.K, 4, p.Prefix.TileWords, p.InputStagingBytes)
	if err != nil {
		t.Fatal(err)
	}
	a, err := os.Create(filepath.Join(t.TempDir(), "a"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := os.Create(filepath.Join(t.TempDir(), "b"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	reached := errors.New("prefix reached backend metadata")
	backend := fileFFTBackend[uint32]{Degrees: func(int) ([]uint64, error) { return nil, reached }, Vectors: func([]uint32, bool, bool, uint64, uint64) error { return nil }, Window: func([]uint32, int, bool, uint64, uint64, uint64) error { return nil }, Blocks: func([]uint32, int, int, bool) error { return nil }}
	invoke := func() error {
		_, e := filePrefixProduct(p.Prefix, code.header.N, code.header.K, 4, a, b, bytes.NewReader(raw), packed, backend, func([]uint32, []uint32) error { return nil }, nil)
		return e
	}
	if err = invoke(); !errors.Is(err, reached) {
		t.Fatal("valid range message rejected before metadata", err)
	}
	packed.source = nil
	if err = invoke(); err == nil || errors.Is(err, reached) {
		t.Fatal("missing source reached backend", err)
	}
	packed.source = input
	packed.elements++
	if err = invoke(); err == nil || errors.Is(err, reached) {
		t.Fatal("wrong message shape reached backend", err)
	}
	// Relaxing the transport guard must not relax ordinary local inode checks.
	if _, err = a.WriteAt(data, 0); err != nil {
		t.Fatal(err)
	}
	packed, err = newPackedMessageReader(a, code.header.K, 4, p.Prefix.TileWords, p.InputStagingBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err = invoke(); err == nil || errors.Is(err, reached) {
		t.Fatal("aliased local message reached backend", err)
	}

}

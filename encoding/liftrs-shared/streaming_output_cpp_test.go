//go:build liftrs_cpp && cgo

package liftrs

import (
	"bytes"
	"encoding/binary"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	"os"
	"path/filepath"
	"testing"
)

func nativeCanonicalTags[Word transposeWord](t *testing.T, h ScalingCodeHeader) (canonicalTagApply[Word], func()) {
	t.Helper()
	owner, err := cpp.NewCanonicalTagger(h.Spec.FieldDegree, h.Polynomial, h.Omega)
	if err != nil {
		t.Fatal(err)
	}
	apply := func(input []Word, tags []uint64, first uint64) (uint32, error) {
		switch v := any(input).(type) {
		case []uint32:
			return owner.Tags32(v, tags, first, 4)
		case []uint64:
			return owner.Tags64(v, tags, first, 4)
		}
		return 0, nil
	}
	return apply, func() { owner.Close() }
}
func TestStreamingCanonicalGenuine(t *testing.T) {
	for _, s := range []int{3, 4} {
		reference, raw, message, coefficients := coefficientFileFixture(t, s)
		// Use direct scalar polynomial multiplication/canonical mapping as an
		// independent whole-codeword oracle, rather than a native FFT/scatter.
		direct := *reference
		direct.spectrum = nil
		input := make([]uint32, len(message)/4)
		for j := range input {
			input[j] = binary.LittleEndian.Uint32(message[j*4:])
		}
		word, err := direct.Encode(input)
		if err != nil {
			t.Fatal(err)
		}
		expected := canonicalPackedOracle(word, s)
		h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		tag, closeTag := nativeCanonicalTags[uint32](t, h)
		for _, mode := range []string{"radix", "bucket"} {
			p, err := newFileOutputPlan(h, fileOutputOptions{Mode: mode, BucketBits: 4, TagBytes: 128, BucketBytes: 32, ChunkBytes: 13, HostLimit: 8192})
			if err != nil {
				t.Fatal(err)
			}
			directory := t.TempDir()
			path := filepath.Join(directory, "coefficients")
			if err = os.WriteFile(path, fileFFTWordBytes(coefficients, 4), 0600); err != nil {
				t.Fatal(err)
			}
			a, err := os.OpenFile(path, os.O_RDWR, 0600)
			if err != nil {
				t.Fatal(err)
			}
			b, err := os.Create(filepath.Join(directory, "scratch"))
			if err != nil {
				t.Fatal(err)
			}
			var sink bytes.Buffer
			stats, err := fileCanonicalPacked(p, a, b, &sink, tag, nil)
			a.Close()
			b.Close()
			if err != nil || !bytes.Equal(sink.Bytes(), expected) || stats.PackedBytes != uint64(len(expected)) {
				t.Fatal("genuine canonical packed bytes", s, mode, err)
			}
		}
		closeTag()
	}
}

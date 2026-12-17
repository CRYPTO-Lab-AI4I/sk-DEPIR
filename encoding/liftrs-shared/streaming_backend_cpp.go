//go:build liftrs_cpp && cgo

package liftrs

import (
	"fmt"
	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	"math/bits"
)

func nativeStreamingAvailable() bool { return true }

// Same coefficient-major callback adapter used by the bounded reference suites.
func cppFileFFTBackend[Word transposeWord](m *cpp.WideMatrix, p fileFFTPlan, workers int) fileFFTBackend[Word] {
	scratch := make([]uint64, max(min(uint64(workers), p.TileWords/p.Rows)*p.Rows, min(uint64(workers), p.TileWords/p.Columns)*p.Columns))
	return fileFFTBackend[Word]{Degrees: m.TaylorDegrees,
		Vectors: func(data []Word, columns, inverse bool, first, count uint64) error {
			var err error
			switch v := any(data).(type) {
			case []uint32:
				_, err = m.ApplyVectors32(v, scratch, workers, columns, inverse, first, count)
			case []uint64:
				_, err = m.ApplyVectors64(v, scratch, workers, columns, inverse, first, count)
			}
			return err
		},
		Window: func(data []Word, level int, q bool, block, first, count uint64) error {
			tile := cpp.TaylorWindow{Level: level, Quotient: q, Block: block, First: first, Count: count}
			var err error
			switch v := any(data).(type) {
			case []uint32:
				_, err = m.ApplyTaylorWindow32(v, workers, tile)
			case []uint64:
				_, err = m.ApplyTaylorWindow64(v, workers, tile)
			}
			return err
		},
		UnionWindow: func(data []Word, level int, q bool, block, first, count uint64) error {
			tile := cpp.TaylorWindow{Level: level, Quotient: q, Block: block, First: first, Count: count}
			switch v := any(data).(type) {
			case []uint32:
				_, err := m.ApplyTaylorUnion32(v, workers, tile)
				return err
			case []uint64:
				_, err := m.ApplyTaylorUnion64(v, workers, tile)
				return err
			}
			return fmt.Errorf("CPU union slot width")
		},
		Blocks: func(data []Word, first, end int, inverse bool) error {
			var err error
			switch v := any(data).(type) {
			case []uint32:
				_, err = m.ApplyTaylorBlocks32(v, workers, first, end, inverse)
			case []uint64:
				_, err = m.ApplyTaylorBlocks64(v, workers, first, end, inverse)
			}
			return err
		},
	}
}

// Both client backends share this optional layout adapter; CUDA still owns its
// arithmetic/transfer selection. No additional tile or Go pointer is retained.
func cppVectorLayout[Word transposeWord](workers int) func([]Word, []Word, uint64, uint64) error {
	return func(source, destination []Word, rows, columns uint64) error {
		switch src := any(source).(type) {
		case []uint32:
			return cpp.Transpose32(src, any(destination).([]uint32), rows, columns, workers)
		case []uint64:
			return cpp.Transpose64(src, any(destination).([]uint64), rows, columns, workers)
		}
		return fmt.Errorf("unsupported native layout word")
	}
}

// Private field storage conversion is independent of CPU/GPU arithmetic and
// borrows the same raw/word tiles; no codec is selected by default.
func cppFieldWordCodec(decodeOnly bool) *fieldWordCodec {
	codec := &fieldWordCodec{Decode: cpp.DecodeField40, Encode: cpp.EncodeField40}
	if decodeOnly {
		codec.Encode = nil
	} // Nil retains the shared Go writer.
	return codec
}

func cppFileProduct[Word transposeWord](m *cpp.WideMatrix, workers int) func([]Word, []Word) error {
	return func(a, b []Word) error {
		var err error
		switch values := any(a).(type) {
		case []uint32:
			_, err = m.Pointwise32(values, any(b).([]uint32), workers)
		case []uint64:
			_, err = m.Pointwise64(values, any(b).([]uint64), workers)
		}
		return err
	}
}
func cppFileTags[Word transposeWord](owner *cpp.CanonicalTagger, workers int) canonicalTagApply[Word] {
	return func(values []Word, tags []uint64, first uint64) (uint32, error) {
		switch data := any(values).(type) {
		case []uint32:
			return owner.Tags32(data, tags, first, workers)
		case []uint64:
			return owner.Tags64(data, tags, first, workers)
		}
		return 0, fmt.Errorf("streaming tag slot width")
	}
}
func newCPUStreamingBackend[Word transposeWord](p fileClientPlan) (out streamingBackendOwner[Word], err error) {
	h := p.Header
	build := func(plan fileFFTPlan) (*cpp.WideMatrix, error) {
		dim := bits.Len64(plan.Options.Elements) - 1
		if p.Options.CPUArithmetic != "" {
			return cpp.NewWideMatrixWithArithmetic(h.Spec.FieldDegree, h.Polynomial, dim, dim/2, p.Options.CPUArithmetic)
		}
		return cpp.NewWideMatrix(h.Spec.FieldDegree, h.Polynomial, dim, dim/2)
	}
	pre, err := build(p.Prefix)
	if err != nil {
		return out, err
	}
	full, err := build(p.Full)
	if err != nil {
		pre.Close()
		return out, err
	}
	var tags *cpp.CanonicalTagger
	if p.Options.CPUArithmetic == "" {
		tags, err = cpp.NewCanonicalTagger(h.Spec.FieldDegree, h.Polynomial, h.Omega)
	} else {
		tags, err = cpp.NewCanonicalTaggerWithArithmetic(h.Spec.FieldDegree, h.Polynomial, h.Omega, p.Options.CPUArithmetic)
	}
	if err != nil {
		pre.Close()
		full.Close()
		return out, err
	}
	closeAll := func() { tags.Close(); full.Close(); pre.Close() }
	owned := pre.OwnedBytes() + full.OwnedBytes() + tags.OwnedBytes()
	if owned > p.Options.BackendHostReserve {
		closeAll()
		return out, fmt.Errorf("native metadata exceeds host reserve")
	}
	out = streamingBackendOwner[Word]{backend: fileClientBackend[Word]{Name: "cpu", Prefix: cppFileFFTBackend[Word](pre, p.Prefix, p.Options.Workers), Full: cppFileFFTBackend[Word](full, p.Full, p.Options.Workers), PrefixProduct: cppFileProduct[Word](pre, p.Options.Workers), FullProduct: cppFileProduct[Word](full, p.Options.Workers), Tags: cppFileTags[Word](tags, p.Options.Workers), OwnedDeviceBytes: func() uint64 { return 0 }}, close: closeAll, hostBytes: owned}
	if err := validateFieldCodec(p.Options.FieldCodec, p.Options.FieldPacking); err != nil {
		closeAll()
		return streamingBackendOwner[Word]{}, err
	}
	if p.Options.FieldCodec == "native" || p.Options.FieldCodec == "native-decode" {
		codec := cppFieldWordCodec(p.Options.FieldCodec == "native-decode")
		out.backend.Prefix.FieldCodec = codec
		out.backend.Full.FieldCodec = codec
	}
	if p.Options.VectorLayout == "native" {
		out.backend.Prefix.Layout = cppVectorLayout[Word](p.Options.Workers)
		out.backend.Full.Layout = cppVectorLayout[Word](p.Options.Workers)
	}
	return out, nil
}

// CPU feature probing is separate from allocation-free planning. Callers must
// include only available variants in a deployment's trusted runtime model.
func nativeCPUArithmeticAvailable(mode string) bool { return cpp.CPUArithmeticAvailable(mode) }

package liftrs

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// fileCyclicCoefficients composes the mathematical cyclic coefficient stages:
// H=(P*M) mod X^K, Y=G*H. Result Y remains in first, in polynomial coefficient
// order, NOT canonical codeword order and NOT s-bit packed. No output publication,
// secret permutation/masking or TRL claim follows from completing this function.
// Backend callbacks must derive from the same verified header; selection remains
// explicit. The source is rechecked around the whole operation, with two private
// work files and bounded source/transform buffers; runtime/backend costs are extra.
func fileCyclicCoefficients[Word transposeWord](code streamingCodeSections, prefix, full fileFFTPlan, first, second *os.File, message io.ReaderAt, prefixBackend, fullBackend fileFFTBackend[Word], prefixProduct, fullProduct func([]Word, []Word) error, notice func(string, uint64, uint64)) (fileFFTStats, error) {
	return fileCyclicCoefficientsWorkspace(code, prefix, full, first, second, message, prefixBackend, fullBackend, prefixProduct, fullProduct, notice, coefficientMemory{})
}

func fileCyclicCoefficientsWorkspace[Word transposeWord](code streamingCodeSections, prefix, full fileFFTPlan, first, second *os.File, message io.ReaderAt, prefixBackend, fullBackend fileFFTBackend[Word], prefixProduct, fullProduct func([]Word, []Word) error, notice func(string, uint64, uint64), memory coefficientMemory) (fileFFTStats, error) {
	var stats fileFFTStats
	if code == nil || message == nil || prefixProduct == nil || fullProduct == nil {
		return stats, fmt.Errorf("coefficient code/input/products")
	}
	poolBytes := memory.bytes
	workspace := &coefficientWorkspace{codec: fullBackend.FieldCodec, borrow: memory.borrow, capacity: poolBytes, format: memory.format, width: full.Options.Width, fieldBits: full.Options.FieldBits, flushWords: min(uint64(1<<20), prefix.TileWords, full.TileWords)}
	if poolBytes != 0 {
		for _, p := range []fileFFTPlan{prefix, full} {
			if !p.Options.InPlace || p.Options.ResidentBytes != 0 || p.HostPayloadBytes > p.Options.HostLimit || poolBytes > p.Options.HostLimit-p.HostPayloadBytes {
				return stats, fmt.Errorf("coefficient workspace storage/host admission")
			}
		}
	}
	err := code.useSections(first, second, func(h ScalingCodeHeader, p, spectrum io.ReaderAt) error {
		if full.Options.Elements != h.N || full.Options.Width != uint64(h.ExtensionBytes) || prefix.Options.Width != full.Options.Width || prefix.Options.FieldBits != full.Options.FieldBits || (full.Options.FieldBits != 0 && full.Options.FieldBits != 2*h.Spec.FieldDegree) {
			return fmt.Errorf("coefficient plans differ from code")
		}
		checked, e := newFileFFTPlan(full.Options)
		if e != nil || checked != full {
			return fmt.Errorf("full coefficient plan")
		}
		if fullBackend.Degrees == nil || fullBackend.Vectors == nil || fullBackend.Window == nil || (full.Options.FuseLevels > 0 && fullBackend.Blocks == nil) {
			return fmt.Errorf("full coefficient backend")
		}
		// Admit full metadata before prefix preparation can mutate work.
		if _, e = fileFFTDegrees(full, fullBackend); e != nil {
			return e
		}
		current, e := filePrefixProductWorkspace(prefix, h.N, h.K, h.Spec.FieldDegree, first, second, p, message, prefixBackend, prefixProduct, notice, workspace)
		addFileFFTStats(&stats, current)
		if e != nil {
			return e
		}
		notify := func(phase string) func(string, uint64, uint64) {
			return func(stage string, done, total uint64) {
				if notice != nil {
					notice(phase+"-"+stage, done, total)
				}
			}
		}
		region, e := newFieldRegion(first, 0, h.N*full.Options.Width, full.Options.FieldBits)
		if e != nil {
			return e
		}
		region = workspace.bind(region)
		runFull := func(inverse bool) (fileFFTStats, error) {
			phase := "full-forward"
			if inverse {
				phase = "full-inverse"
			}
			if workspace.resident == nil && workspace.native == nil {
				return applyFileFFT(full, first, second, inverse, fullBackend, notify(phase))
			}
			return applyFileFFTRegions(full, region, region, inverse, fullBackend, notify(phase))
		}
		e = recordFileFFT(&stats, "full-forward", func() (fileFFTStats, error) {
			return runFull(false)
		})
		if e != nil {
			return e
		}
		pointNotice := func(done, total uint64) {
			if notice != nil {
				notice("full-spectrum-product", done, total)
			}
		}
		if workspace.resident == nil && workspace.native == nil {
			current, e = filePointwise(first, spectrum, 0, h.N, full.TileWords, full.Options.HostLimit, fullProduct, pointNotice, full.Options.FieldBits)
		} else {
			current, e = pointwiseFileRegion(region, spectrum, 0, h.N, full.TileWords, full.Options.HostLimit, fullProduct, pointNotice)
		}
		addFileFFTStats(&stats, current)
		if e != nil {
			return e
		}
		return recordFileFFT(&stats, "full-inverse", func() (fileFFTStats, error) {
			return runFull(true)
		})
	})
	flushErr := workspace.finish(&stats, notice)
	if err == nil {
		err = flushErr
	} else if flushErr != nil {
		err = errors.Join(err, flushErr)
	}
	return stats, err
}

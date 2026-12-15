package liftrs

import (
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
func fileCyclicCoefficients[Word transposeWord](code *streamingCodeFile, prefix, full fileFFTPlan, first, second *os.File, message io.ReaderAt, prefixBackend, fullBackend fileFFTBackend[Word], prefixProduct, fullProduct func([]Word, []Word) error, notice func(string, uint64, uint64)) (fileFFTStats, error) {
	var stats fileFFTStats
	if code == nil || message == nil || prefixProduct == nil || fullProduct == nil {
		return stats, fmt.Errorf("coefficient code/input/products")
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
		current, e := filePrefixProduct(prefix, h.N, h.K, h.Spec.FieldDegree, first, second, p, message, prefixBackend, prefixProduct, notice)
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
		e = recordFileFFT(&stats, "full-forward", func() (fileFFTStats, error) {
			return applyFileFFT(full, first, second, false, fullBackend, notify("full-forward"))
		})
		if e != nil {
			return e
		}
		current, e = filePointwise(first, spectrum, 0, h.N, full.TileWords, full.Options.HostLimit, fullProduct, func(done, total uint64) {
			if notice != nil {
				notice("full-spectrum-product", done, total)
			}
		}, full.Options.FieldBits)
		addFileFFTStats(&stats, current)
		if e != nil {
			return e
		}
		return recordFileFFT(&stats, "full-inverse", func() (fileFFTStats, error) {
			return applyFileFFT(full, first, second, true, fullBackend, notify("full-inverse"))
		})
	})
	return stats, err
}

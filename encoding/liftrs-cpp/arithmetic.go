//go:build liftrs_cpp && cgo

package liftrscpp

/*
#include "wide_api.h"
#include "canonical_api.h"
*/
import "C"

import "fmt"

// CPUArithmeticAvailable reports local native CPU support without allocating a
// plan,loading CUDA or changing a process-global policy. portable always exists;
// clmul requires a supported CPU/compiler. Unknown names return false.
func CPUArithmeticAvailable(mode string) bool {
	switch mode {
	case "", "portable":
		return true
	case "clmul":
		return C.liftrs_cpu_clmul_available() != 0
	default:
		return false
	}
}

func arithmeticCode(mode string) (C.uint, error) {
	if !CPUArithmeticAvailable(mode) {
		return 0, fmt.Errorf("CPU arithmetic %q unavailable", mode)
	}
	if mode == "clmul" {
		return 1, nil
	}
	return 0, nil
}

// NewWideMatrixWithArithmetic constructs a private owner with an explicit
// portable/clmul policy before publication. Empty means portable here;the legacy
// constructor retains experimental build-option semantics. No global mutable
// dispatch state or per-call policy change is introduced. clmul includes scalar
// shortcuts and errors on unavailable hardware so a model cannot time a fallback
// as accelerated work. Table widths/representation are unchanged.
func NewWideMatrixWithArithmetic(s int, polynomial uint32, dimension, split int, mode string) (*WideMatrix, error) {
	code, err := arithmeticCode(mode)
	if err != nil {
		return nil, err
	}
	m, err := NewWideMatrix(s, polynomial, dimension, split)
	if err != nil {
		return nil, err
	}
	var message [512]C.char
	if C.liftrs_wide_matrix_arithmetic(m.handle, code, &message[0], 512) != 0 {
		m.Close()
		return nil, fmt.Errorf("matrix arithmetic: %s", C.GoString(&message[0]))
	}
	return m, nil
}

// NewCanonicalTaggerWithArithmetic applies the same per-owner policy to tagging.
// Construction/setup still includes portable table preparation;only subsequent
// arithmetic uses the selected policy. Scratch/field/output contracts are unchanged.
func NewCanonicalTaggerWithArithmetic(s int, polynomial uint32, omega uint64, mode string) (*CanonicalTagger, error) {
	code, err := arithmeticCode(mode)
	if err != nil {
		return nil, err
	}
	t, err := NewCanonicalTagger(s, polynomial, omega)
	if err != nil {
		return nil, err
	}
	var message [512]C.char
	if C.liftrs_canonical_arithmetic(t.handle, code, &message[0], 512) != 0 {
		t.Close()
		return nil, fmt.Errorf("tagger arithmetic: %s", C.GoString(&message[0]))
	}
	return t, nil
}

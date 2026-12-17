//go:build liftrs_cpp && cgo

package liftrs

import (
	"fmt"
	"slices"
	"testing"

	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
)

func unionCPUTarget[Word transposeWord](owner *cpp.WideMatrix, data []Word, p rankTaylorPlan, t taylorTicket, compact bool) error {
	tile := cpp.TaylorWindow{Level: p.Level, Quotient: p.Quotient, Block: t.Block, First: t.First, Count: t.Count}
	var err error
	switch v := any(data).(type) {
	case []uint32:
		if compact {
			_, err = owner.ApplyTaylorUnion32(v, 4, tile)
		} else {
			_, err = owner.ApplyTaylorWindow32(v, 4, tile)
		}
	case []uint64:
		if compact {
			_, err = owner.ApplyTaylorUnion64(v, 4, tile)
		} else {
			_, err = owner.ApplyTaylorWindow64(v, 4, tile)
		}
	default:
		return fmt.Errorf("union CPU slot width")
	}
	return err
}

// Snapshot values are deterministic public fixtures, not protocol randomness.
func unionSource[Word transposeWord](s int) func(uint64, []Word) error {
	return func(first uint64, values []Word) error {
		mask := uint64(1)<<uint(2*s) - 1
		for j := range values {
			values[j] = Word(((first + uint64(j) + 1) * 0x9e3779b97f4a7c15) & mask)
		}
		return nil
	}
}

// Independent scalar Go linearized-subspace polynomial and target oracle.
// This is test-only algebra; native/GPU coefficients are not consulted.
func unionGoPolynomial(t *testing.T, s, split int, polynomial uint32) (wideOrbitField, []uint64) {
	t.Helper()
	f, err := newWideOrbitField(s, polynomial)
	if err != nil {
		t.Fatal(err)
	}
	p := []uint64{1}
	for k := 0; k < split; k++ {
		x := uint64(1) << uint(k)
		value := uint64(0)
		for _, c := range p {
			value ^= f.mul(c, x)
			x = f.mul(x, x)
		}
		next := make([]uint64, len(p)+1)
		for j, c := range p {
			next[j+1] ^= f.mul(c, c)
			next[j] ^= f.mul(value, c)
		}
		p = next
	}
	return f, p
}
func unionGoTarget[Word transposeWord](f wideOrbitField, polynomial []uint64, plan rankTaylorPlan, ticket taylorTicket, j uint64) Word {
	read := unionSource[Word](int(f.shift))
	one := make([]Word, 1)
	half := plan.Columns << uint(plan.Level)
	target := ticket.Block + ticket.First + j
	if plan.Quotient {
		target += half
	}
	_ = read(target, one)
	result := uint64(one[0])
	for degree, coefficient := range polynomial[:len(polynomial)-1] {
		d := uint64(1) << uint(degree+plan.Level)
		if coefficient == 0 || (plan.Quotient && d <= ticket.First+j) || (!plan.Quotient && d > ticket.First+j) {
			continue
		}
		for k := 0; k < plan.Level; k++ {
			coefficient = f.mul(coefficient, coefficient)
		}
		source := ticket.Block + half + ticket.First + j - d
		if plan.Quotient {
			source += half
		}
		_ = read(source, one)
		result ^= f.mul(coefficient, uint64(one[0]))
	}
	return Word(result)
}

func checkUnionCPUTarget[Word transposeWord](t *testing.T, s, dimension int) {
	t.Helper()
	h, _, err := canonicalScalingCodeHeader(s, 5, 1, 1<<uint(2*s))
	if err != nil {
		t.Fatal(err)
	}
	split := dimension / 2
	field, poly := unionGoPolynomial(t, s, split, h.Polynomial)
	for _, mode := range []string{"portable", "clmul"} {
		if !cpp.CPUArithmeticAvailable(mode) {
			continue
		}
		owner, err := cpp.NewWideMatrixWithArithmetic(s, h.Polynomial, dimension, split, mode)
		if err != nil {
			t.Fatal(err)
		}
		for _, level := range []int{0, (dimension - split) / 2, dimension - split - 1} {
			degrees, err := owner.TaylorDegrees(level)
			if err != nil {
				t.Fatal(err)
			}
			for _, q := range []bool{false, true} {
				p := rankTaylorPlan{Operation: 1, Domain: 1 << uint(dimension), Columns: 1 << uint(split), Capacity: 4096, Ranks: 1, Level: level, Degrees: degrees, Quotient: q}
				half, minimum, maximum, span, err := p.validate()
				if err != nil {
					t.Fatal(err)
				}
				begin, end := minimum, half
				if q {
					begin, end = 0, maximum
				}
				points := []uint64{begin, end - 1}
				for _, degree := range degrees {
					if degree >= begin && degree < end {
						points = append(points, degree)
					}
				}
				for _, first := range points {
					ticket := taylorTicket{Block: p.Domain - 2*half, First: first, Count: min(span, end-first, 97)}
					packed := make([]Word, ticket.Count*uint64(len(degrees)+1))
					compact := make([]Word, p.Capacity)
					if err = readTaylorSnapshot(p, ticket, 0, half, packed, unionSource[Word](s)); err != nil {
						t.Fatal(err)
					}
					used, err := readTaylorUnionSnapshot(p, ticket, 0, half, compact, unionSource[Word](s))
					if err != nil {
						t.Fatal(err)
					}
					compact = compact[:used]
					suffix := slices.Clone(compact[ticket.Count:])
					if err = unionCPUTarget(owner, packed, p, ticket, false); err != nil {
						t.Fatal(err)
					}
					for _, j := range []uint64{0, ticket.Count / 2, ticket.Count - 1} {
						if packed[j] != unionGoTarget[Word](field, poly, p, ticket, j) {
							t.Fatal("independent Go Taylor target", s, dimension, level, q, first, j)
						}
					}
					before := slices.Clone(compact)
					if err = unionCPUTarget(owner, compact[:len(compact)-1], p, ticket, true); err == nil || !slices.Equal(compact, before) {
						t.Fatal("bad union length accepted/mutated", s, level, q)
					}
					invalid := ticket
					invalid.Block++
					if err = unionCPUTarget(owner, compact, p, invalid, true); err == nil || !slices.Equal(compact, before) {
						t.Fatal("bad union block accepted/mutated")
					}
					if s != 16 {
						compact[0] = Word(uint64(1) << uint(2*s))
						bad := slices.Clone(compact)
						if err = unionCPUTarget(owner, compact, p, ticket, true); err == nil || !slices.Equal(compact, bad) {
							t.Fatal("bad union field accepted/mutated")
						}

					}
					copy(compact, before)
					if err = unionCPUTarget(owner, compact, p, ticket, true); err != nil || !slices.Equal(compact[:ticket.Count], packed[:ticket.Count]) || !slices.Equal(compact[ticket.Count:], suffix) {
						t.Fatal("union target/source mismatch", s, mode, level, q, first, err)
					}
				}
			}
		}
		owner.Close()
	}
}
func TestStreamingTaylorUnionCPU(t *testing.T) {
	checkUnionCPUTarget[uint32](t, 4, 8)
	checkUnionCPUTarget[uint32](t, 4, 7)
	checkUnionCPUTarget[uint32](t, 16, 31)
	checkUnionCPUTarget[uint64](t, 17, 33)
	checkUnionCPUTarget[uint64](t, 18, 35)
}

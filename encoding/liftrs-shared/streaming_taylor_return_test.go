//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"os"
	"slices"
	"testing"

	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	cuda "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cuda"
)

// Exercise the real Taylor API with both slot widths, read-only host suffixes,
// and s18 global coordinates above 2^32, without allocating a global domain.
func checkTaylorTargetReturn[Word transposeWord](t *testing.T, s int) {
	t.Helper()
	h, _, err := canonicalScalingCodeHeader(s, 5, 1, 1<<uint(2*s))
	if err != nil {
		t.Fatal(err)
	}
	cpu, err := cpp.NewWideMatrix(s, h.Polynomial, 2*s, s)
	if err != nil {
		t.Fatal(err)
	}
	defer cpu.Close()
	base, err := NewBinaryField(s, h.Polynomial)
	if err != nil {
		t.Fatal(err)
	}
	tables := newBoundedPreparationProducts(base, 18)
	capacity := min(uint64(1)<<uint(2*s), uint64(1)<<18)
	gpu, err := cuda.NewVectorPreparation(cuda.PreparationOptions{Path: os.Getenv("PIR_GPU_PREPARATION_LIBRARY"), S: s, Polynomial: h.Polynomial, Delta: h.Delta, Omega: h.Omega, Logs: tables.log, Powers: tables.powers, Devices: []int{0}, MaxElements: h.N, DeviceBytes: 64 << 20}, capacity)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.Close()
	degrees, err := cpu.TaylorDegrees(s - 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, quotient := range []bool{false, true} {
		plan := rankTaylorPlan{Operation: 1, Domain: h.N, Columns: 1 << uint(s), Capacity: capacity, Ranks: 1, Level: s - 1, Quotient: quotient, Degrees: degrees}
		half, minimum, maximum, span, err := plan.validate()
		if err != nil {
			t.Fatal(err)
		}
		cursor := newTaylorCursor(plan, 0, half, minimum, maximum, min(span, 17))
		ticket, ok := cursor.take()
		if !ok {
			t.Fatal("no bounded target")
		}
		data := make([]Word, ticket.Count*uint64(len(degrees)+1))
		read := func(first uint64, values []Word) error {
			mask := uint64(1)<<uint(2*s) - 1
			for j := range values {
				values[j] = Word(((first + uint64(j) + 1) * 0x9e3779b97f4a7c15) & mask)
			}
			return nil
		}
		if err = readTaylorSnapshot(plan, ticket, 0, half, data, read); err != nil {
			t.Fatal(err)
		}
		expected := slices.Clone(data)
		suffix := slices.Clone(data[ticket.Count:])
		host := cpp.TaylorWindow{Level: plan.Level, Quotient: quotient, Block: ticket.Block, First: ticket.First, Count: ticket.Count}
		device := cuda.TaylorTile{Level: plan.Level, Quotient: quotient, Block: ticket.Block, First: ticket.First, Count: ticket.Count}
		switch v := any(expected).(type) {
		case []uint32:
			_, err = cpu.ApplyTaylorWindow32(v, 4, host)
		case []uint64:
			_, err = cpu.ApplyTaylorWindow64(v, 4, host)
		}
		if err != nil {
			t.Fatal(err)
		}
		switch v := any(data).(type) {
		case []uint32:
			err = gpu.Taylor32(v, device)
		case []uint64:
			err = gpu.Taylor64(v, device)
		}
		if err != nil || !slices.Equal(data, expected) || !slices.Equal(data[ticket.Count:], suffix) {
			t.Fatal("target/suffix mismatch", s, quotient, err)
		}
		before := slices.Clone(data)
		device.Count = 0
		switch v := any(data).(type) {
		case []uint32:
			err = gpu.Taylor32(v, device)
		case []uint64:
			err = gpu.Taylor64(v, device)
		}
		if err == nil || !slices.Equal(data, before) {
			t.Fatal("invalid target mutated host", s)
		}
	}
	if gpu.OwnedBytes() > 64<<20 {
		t.Fatal("focused owned-device cap")
	}
}

func TestStreamingTaylorTargetReturn(t *testing.T) {
	if os.Getenv("PIR_GPU_PREPARATION_LIBRARY") == "" {
		t.Skip("explicit GPU target-return check")
	}
	checkTaylorTargetReturn[uint32](t, 4)
	checkTaylorTargetReturn[uint64](t, 18)
}

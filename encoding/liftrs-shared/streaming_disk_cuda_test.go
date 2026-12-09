//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Share the established genuine-code and transform harnesses. No coefficient
// fixture is restored between phases of an encoding; standard/reuse each start
// from the same immutable code and packed message. Save each completed case.
func TestStreamingDiskReuseIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_DISK_REUSE_OUT"), os.Getenv("PIR_DISK_REUSE_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded CPU/CUDA disk comparison")
	}
	result := map[string]any{"scope": "small genuine encoding; 32/64-bit square/rectangular transforms, not full s16–18", "transforms": []map[string]any{}, "encodings": []map[string]any{}}
	save := func() {
		raw, e := json.MarshalIndent(result, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(out, "cases.json"), append(raw, '\n'), 0600); e != nil {
			t.Fatal(e)
		}
	}
	for _, reuse := range []bool{false, true} {
		directory := filepath.Join(cache, fmt.Sprintf("reuse-%t", reuse))
		if e := os.Mkdir(directory, 0700); e != nil {
			t.Fatal(e)
		}
		config := fileFFTIntegrationConfig{InPlace: reuse, ReadMode: "packed", TileWords: 1024, Edge: 16, Fused: 2}
		for _, dim := range []int{10, 11} {
			for _, s := range []int{16, 18} {
				var row map[string]any
				if s == 16 {
					row = measureFileFFTIntegration[uint32](t, s, dim, directory, config)
				} else {
					row = measureFileFFTIntegration[uint64](t, s, dim, directory, config)
				}
				row["reuse"] = reuse
				result["transforms"] = append(result["transforms"].([]map[string]any), row)
				save()
			}
		}
		for _, s := range []int{4, 6} {
			row := measureVerifiedFileCoefficients(t, s, directory, coefficientFixtureOptions{DiskReuse: reuse, PackedInput: true, CompleteMode: "bucket"})
			row["reuse"] = reuse
			result["encodings"] = append(result["encodings"].([]map[string]any), row)
			save()
		}
	}
}

// Larger bounded transform traffic, independent of the complete s10 CLI trial.
// This measures the new storage version; 94467 remains the original tiny proof.
func TestStreamingDiskReuseScale(t *testing.T) {
	out, cache := os.Getenv("PIR_DISK_SCALE_OUT"), os.Getenv("PIR_DISK_SCALE_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit representative disk I/O measurement")
	}
	var cases []map[string]any
	for _, reuse := range []bool{false, true} {
		directory := filepath.Join(cache, fmt.Sprintf("reuse-%t", reuse))
		if e := os.Mkdir(directory, 0700); e != nil {
			t.Fatal(e)
		}
		config := fileFFTIntegrationConfig{InPlace: reuse, ReadMode: "packed", TileWords: 65536, Edge: 256, Fused: 6}
		for _, dim := range []int{20, 21} {
			for _, s := range []int{16, 18} {
				var row map[string]any
				if s == 16 {
					row = measureFileFFTIntegration[uint32](t, s, dim, directory, config)
				} else {
					row = measureFileFFTIntegration[uint64](t, s, dim, directory, config)
				}
				row["reuse"] = reuse
				cases = append(cases, row)
				raw, e := json.MarshalIndent(cases, "", "  ")
				if e != nil {
					t.Fatal(e)
				}
				if e = os.WriteFile(filepath.Join(out, "fft-cases.json"), append(raw, '\n'), 0600); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
}

func TestStreamingByteRecordsIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_RECORDS_OUT"), os.Getenv("PIR_RECORDS_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit temporary-record packing comparison")
	}
	var cases []map[string]any
	for _, packing := range []string{"native", "byte"} {
		directory := filepath.Join(cache, packing)
		if e := os.Mkdir(directory, 0700); e != nil {
			t.Fatal(e)
		}
		for _, s := range []int{4, 6} {
			row := measureVerifiedFileCoefficients(t, s, directory, coefficientFixtureOptions{DiskReuse: true, RecordPacking: packing, PackedInput: true, CompleteMode: "bucket"})
			row["record_packing"] = packing
			cases = append(cases, row)
			raw, e := json.MarshalIndent(cases, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(out, "record-cases.json"), append(raw, '\n'), 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
}

func TestStreamingByteFieldsIntegration(t *testing.T) {
	out, cache := os.Getenv("PIR_FIELDS_OUT"), os.Getenv("PIR_FIELDS_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit temporary field storage comparison")
	}
	result := map[string]any{"encodings": []map[string]any{}, "transforms": []map[string]any{}}
	save := func() {
		raw, e := json.MarshalIndent(result, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(out, "field-cases.json"), append(raw, '\n'), 0600); e != nil {
			t.Fatal(e)
		}
	}
	for _, packed := range []bool{false, true} {
		directory := filepath.Join(cache, fmt.Sprintf("field-byte-%t", packed))
		if e := os.Mkdir(directory, 0700); e != nil {
			t.Fatal(e)
		}
		config := fileFFTIntegrationConfig{FieldPacking: packed, InPlace: true, ReadMode: "packed", TileWords: 8192, Edge: 64, Fused: 3}
		for _, dim := range []int{14, 15} {
			row := measureFileFFTIntegration[uint64](t, 18, dim, directory, config)
			row["field_byte"] = packed
			result["transforms"] = append(result["transforms"].([]map[string]any), row)
			save()
		}
		for _, s := range []int{4, 6} {
			row := measureVerifiedFileCoefficients(t, s, directory, coefficientFixtureOptions{FieldPacking: packed, DiskReuse: true, RecordPacking: "byte", PackedInput: true, CompleteMode: "bucket"})
			row["field_byte"] = packed
			result["encodings"] = append(result["encodings"].([]map[string]any), row)
			save()
		}
	}
}

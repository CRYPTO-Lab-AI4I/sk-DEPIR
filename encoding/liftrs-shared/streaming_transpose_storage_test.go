package liftrs

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func transposeStorageValue(index uint64) uint64 { return (index*97 + 3) ^ (index >> 4) }

// Verify every persisted opaque slot by coordinate mapping, using the generic Go
// file view, after flushing any serialized prefix. No backend/reference kernel is
// used to construct the expected transposed values.
func checkTransposeStorage(t *testing.T, region fileRegion, rows, columns uint64, transposed bool) {
	t.Helper()
	region.resident = nil
	raw := make([]byte, 1<<20)
	for first := uint64(0); first < rows*columns; {
		count := min(uint64(len(raw)/8), rows*columns-first)
		if n, err := region.ReadAt(raw[:count*8], int64(first*8)); err != nil || uint64(n) != count*8 {
			t.Fatal(n, err)
		}
		for j := uint64(0); j < count; j++ {
			index := first + j
			if transposed {
				index = (index%rows)*columns + index/rows
			}
			if binary.LittleEndian.Uint64(raw[j*8:]) != transposeStorageValue(index) {
				t.Fatal("persisted coordinate", first+j, index)
			}
		}
		first += count
	}
}

func profileTransposeStorage(t *testing.T, dir string, rows, columns, edge uint64, fieldBits, percent int, order []bool) map[string]any {
	t.Helper()
	logical := rows * columns * 8
	stored := uint64(8)
	if fieldBits != 0 {
		stored = uint64((fieldBits + 7) / 8)
	}
	path := filepath.Join(dir, fmt.Sprintf("%dx%d-edge%d-field%d-cache%d.bin", rows, columns, edge, fieldBits, percent))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = f.Truncate(int64(rows * columns * stored)); err != nil {
		t.Fatal(err)
	}
	region, err := newFieldRegion(f, 0, logical, fieldBits)
	if err != nil {
		t.Fatal(err)
	}
	// One bounded setup chunk, outside measured transpose clocks.
	raw := make([]byte, 1<<20)
	for first := uint64(0); first < rows*columns; {
		count := min(uint64(len(raw)/8), rows*columns-first)
		for j := uint64(0); j < count; j++ {
			binary.LittleEndian.PutUint64(raw[j*8:], transposeStorageValue(first+j))
		}
		if n, e := region.WriteAt(raw[:count*8], int64(first*8)); e != nil || uint64(n) != count*8 {
			t.Fatal(n, e)
		}
		first += count
	}
	if err = f.Sync(); err != nil {
		t.Fatal(err)
	}
	if percent != 0 {
		region.resident, err = newResidentExtent(f, 0, rows*columns*stored, rows*columns*stored*uint64(percent)/100, nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	var samples []map[string]any
	for _, observed := range order {
		for _, inverse := range []bool{false, true} {
			a, b := rows, columns
			if inverse {
				a, b = b, a
			}
			plan, e := newFileTransposePlan(a, b, 8, edge, edge, 2*edge*edge*8)
			if e != nil {
				t.Fatal(e)
			}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			last := time.Now()
			notice := func(done, total uint64) {
				if done == 0 || done == total || time.Since(last) >= 30*time.Second {
					streamTileEvent(fmt.Sprintf("transpose-%dx%d-edge%d-field%d-cache%d-observed%t-inverse%t", rows, columns, edge, fieldBits, percent, observed, inverse), "progress", done, total, "slots", nil)
					last = time.Now()
				}
			}
			began := time.Now()
			stats, e := transposeFileInPlaceObserved(plan, region, notice, observed)
			elapsed := time.Since(began).Seconds()
			passes, calls := uint64(1), rows*columns/edge
			if edge == min(rows, columns) {
				calls = rows * columns / (edge * edge)
			}
			if rows != columns {
				passes = 2
				calls += 2 * min(rows, columns)
			}
			if stats.ReadBytes != passes*rows*columns*stored || stats.WriteBytes != stats.ReadBytes || stats.ReadCalls != calls || stats.WriteCalls != calls {
				t.Fatal("transpose logical I/O", stats, passes, calls)
			}

			if observed {
				if stats.Read <= 0 || stats.Write <= 0 || stats.Layout <= 0 || (stats.Read+stats.Write+stats.Layout).Seconds() > elapsed+1e-6 {
					t.Fatal("transpose clocks", stats, elapsed)
				}
			} else if stats.Read != 0 || stats.Write != 0 || stats.Layout != 0 {
				t.Fatal("ordinary path enabled clocks")
			}

			runtime.ReadMemStats(&after)
			if e != nil {
				t.Fatal(e)
			}
			flush := time.Now()
			if region.resident != nil {
				if e = region.resident.flush(nil); e != nil {
					t.Fatal(e)
				}
			}
			if e = f.Sync(); e != nil {
				t.Fatal(e)
			}
			flushSeconds := time.Since(flush).Seconds()
			checkTransposeStorage(t, region, rows, columns, !inverse)
			sample := map[string]any{"observed": observed, "inverse": inverse, "seconds": elapsed, "stats": stats,
				"flush_seconds": flushSeconds, "allocation_bytes": after.TotalAlloc - before.TotalAlloc,
				"allocation_count": after.Mallocs - before.Mallocs, "persisted_coordinates_match": true}
			if region.resident != nil {
				sample["resident"] = region.resident.snapshot()
			}
			samples = append(samples, sample)
		}
	}
	return map[string]any{"rows": rows, "columns": columns, "edge": edge, "field_bits": fieldBits,
		"cache_percent": percent, "stored_bytes": rows * columns * stored, "tile_buffer_bytes": 2 * edge * edge * 8,
		"samples": samples, "path": path, "scope": "Shared CPU/GPU host transpose only;profile clocks include conversion/allocation and warm backing I/O,fsync separate;not full encoding or physical disk latency."}
}

func TestStreamingTransposeStorageCPU(t *testing.T) {
	profileTransposeStorage(t, t.TempDir(), 64, 128, 32, 36, 16, []bool{false, true})
}

func TestStreamingTransposeStorageProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded shared transpose storage probe")
	}
	var rows []map[string]any
	for _, shape := range [][2]uint64{{4096, 4096}, {2048, 4096}} {
		for _, edge := range []uint64{256, min(shape[0], shape[1]) / 2} {
			for _, bits := range []int{0, 36} {
				for _, percent := range []int{0, 16} {
					order := []bool{false, true}
					if len(rows)%2 == 1 {
						order = []bool{true, false}
					}
					rows = append(rows, profileTransposeStorage(t, cache, shape[0], shape[1], edge, bits, percent, order))
					data, e := json.MarshalIndent(rows, "", "  ")
					if e != nil {
						t.Fatal(e)
					}
					if e = os.WriteFile(filepath.Join(out, "cases.json"), data, 0600); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
	}
}

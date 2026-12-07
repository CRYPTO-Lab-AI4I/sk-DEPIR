package liftrs

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A deterministic public fixture, not protocol randomness. Direct index lookup
// lets readback validate every canonical coordinate without a full input array.
func transposeFixtureWord(index, width uint64) uint64 {
	v := index + 0x9e3779b97f4a7c15
	v = (v ^ (v >> 30)) * 0xbf58476d1ce4e5b9
	v = (v ^ (v >> 27)) * 0x94d049bb133111eb
	v ^= v >> 31
	bits := uint(32)
	if width == 8 {
		bits = 36
	}
	return v & ((uint64(1) << bits) - 1)
}

func transposeFixtureBytes(data []byte, first, width, rows, columns uint64, transposed bool) {
	for j := uint64(0); j < uint64(len(data))/width; j++ {
		index := first + j
		if transposed {
			index = (index%rows)*columns + index/rows
		}
		v := transposeFixtureWord(index, width)
		if width == 4 {
			binary.LittleEndian.PutUint32(data[j*width:], uint32(v))
		} else {
			binary.LittleEndian.PutUint64(data[j*width:], v)
		}
	}
}

// Stream validation in64KiB chunks; never construct full input/output matrices.
func checkTransposeFixture(path string, width, rows, columns uint64, transposed bool) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if uint64(info.Size()) != rows*columns*width {
		return "", fmt.Errorf("transpose fixture size")
	}
	raw, want := make([]byte, 65536), make([]byte, 65536)
	hash := sha256.New()
	for first := uint64(0); first < rows*columns; {
		count := min(uint64(len(raw))/width, rows*columns-first)
		data := raw[:count*width]
		if _, err = file.ReadAt(data, int64(first*width)); err != nil {
			return "", err
		}
		transposeFixtureBytes(want[:count*width], first, width, rows, columns, transposed)
		for j, v := range data {
			if v != want[j] {
				return "", fmt.Errorf("transpose coordinate at byte%d", first*width+uint64(j))
			}
		}
		hash.Write(data)
		first += count
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func measureFileTranspose(t *testing.T, cache string, width, rows, columns uint64) map[string]any {
	t.Helper()
	directory := filepath.Join(cache, fmt.Sprintf("width%d", width))
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "input.bin")
	source, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	raw := make([]byte, 65536)
	for first := uint64(0); first < rows*columns; {
		count := min(uint64(len(raw))/width, rows*columns-first)
		transposeFixtureBytes(raw[:count*width], first, width, rows, columns, false)
		if _, err = source.Write(raw[:count*width]); err != nil {
			t.Fatal(err)
		}
		first += count
	}
	if err = source.Sync(); err != nil {
		t.Fatal(err)
	}
	inputHash, err := checkTransposeFixture(path, width, rows, columns, false)
	if err != nil {
		t.Fatal(err)
	}
	var samples []map[string]any
	var reference string
	event := func(phase, kind string, done, total uint64, elapsed float64) {
		if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"utc": time.Now().UTC().Format(time.RFC3339Nano), "phase": phase, "event": kind, "completed_values": done, "total_values": total, "elapsed_seconds": elapsed}); err != nil {
			t.Fatal(err)
		}
	}
	for repeat := 0; repeat < 2; repeat++ {
		modes := []string{"small", "batched"}
		if repeat == 1 {
			modes[0], modes[1] = modes[1], modes[0]
		}
		for _, mode := range modes {
			edge := uint64(256)
			if mode == "batched" {
				edge = 2048
			}
			// Small preflight shapes use exactly the same worker, tails and
			// coordinate checks with a proportionally bounded tile.
			tileRows, tileColumns := min(edge, rows), min(edge, columns)
			plan, err := newFileTransposePlan(rows, columns, width, tileRows, tileColumns, 64<<20)
			if err != nil {
				t.Fatal(err)
			}
			name := fmt.Sprintf("%s-%d", mode, repeat)
			outPath := filepath.Join(directory, name+".bin")
			output, err := os.OpenFile(outPath, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
			if err != nil {
				t.Fatal(err)
			}
			phase := fmt.Sprintf("width%d-%s", width, name)
			start, last := time.Now(), time.Now()
			stats, err := transposeWordFile(plan, source, output, func(done, total uint64) {
				if done == 0 || done == total || time.Since(last) >= 30*time.Second {
					kind := "progress"
					if done == 0 {
						kind = "started"
					}
					if done == total {
						kind = "tiles-completed"
					}
					event(phase, kind, done, total, time.Since(start).Seconds())
					last = time.Now()
				}
			})
			if err != nil {
				output.Close()
				t.Fatal(err)
			}
			syncStart := time.Now()
			if err = output.Sync(); err != nil {
				output.Close()
				t.Fatal(err)
			}
			syncSeconds := time.Since(syncStart).Seconds()
			seconds := time.Since(start).Seconds()
			event(phase, "completed", rows*columns, rows*columns, seconds)
			if err = output.Close(); err != nil {
				t.Fatal(err)
			}
			if stats.ReadCalls != plan.ReadCalls || stats.WriteCalls != plan.WriteCalls || stats.ReadBytes != plan.Bytes || stats.WriteBytes != plan.Bytes {
				t.Fatal("transpose traffic does not reconcile")
			}
			hash, err := checkTransposeFixture(outPath, width, rows, columns, true)
			if err != nil {
				t.Fatal(err)
			}
			if reference == "" {
				reference = hash
			}
			if reference != hash {
				t.Fatal("transpose tile hashes differ")
			}
			samples = append(samples, map[string]any{"mode": mode, "repeat": repeat, "tile_rows": tileRows, "tile_columns": tileColumns, "buffer_bytes": plan.BufferBytes, "read_calls": stats.ReadCalls, "write_calls": stats.WriteCalls, "read_bytes": stats.ReadBytes, "write_bytes": stats.WriteBytes, "read_seconds": stats.Read.Seconds(), "layout_seconds": stats.Layout.Seconds(), "write_seconds": stats.Write.Seconds(), "sync_seconds": syncSeconds, "total_seconds": seconds, "output_sha256": hash, "coordinates_verified": true})
			event(phase, "verified", rows*columns, rows*columns, time.Since(start).Seconds())
		}
	}
	return map[string]any{"width": width, "rows": rows, "columns": columns, "bytes": rows * columns * width, "input_sha256": inputHash, "samples": samples}
}

func TestStreamingTransposeFiles(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_TRANSPOSE_OUT"), os.Getenv("PIR_STREAM_TRANSPOSE_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit bounded file-transpose measurement")
	}
	var cases []map[string]any
	for _, width := range []uint64{4, 8} {
		cases = append(cases, measureFileTranspose(t, cache, width, 2048, 4096))
		data, err := json.MarshalIndent(cases, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(out, "cases.json"), append(data, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStreamingTransposeFileWorker(t *testing.T) {
	// Odd dimensions exercise partial final tiles and retained output readback.
	row := measureFileTranspose(t, t.TempDir(), 8, 257, 513)
	if len(row["samples"].([]map[string]any)) != 4 {
		t.Fatal("missing samples")
	}
}

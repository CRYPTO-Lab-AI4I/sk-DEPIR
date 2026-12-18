//go:build linux && amd64

package liftrs

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func stridedSlot(role, row, column, edge uint64) uint64 {
	return (role << 30) ^ (row*edge+column)*13 ^ 7
}

// A bounded pair shares one sparse row band. Each row has the true domain's
// serialized spacing, but the two regions sit side by side rather than in two
// full-domain row bands. This measures row-stride I/O, not a full matrix transpose.
func stridedLocalIO(t *testing.T, dir, out string, s int, edge, stride uint64, mode string) map[string]any {
	t.Helper()
	logical := edge * stride * 8
	physical := edge * stride * 5
	path := filepath.Join(dir, "strided-band.bin")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = f.Truncate(int64(physical)); err != nil {
		t.Fatal(err)
	}
	region, err := newFieldRegion(f, 0, logical, 2*s)
	if err != nil {
		t.Fatal(err)
	}
	a, b := make([]byte, edge*edge*8), make([]byte, edge*edge*8)
	staging := make([]byte, edge*5)
	for role, data := range [][]byte{a, b} {
		for r := uint64(0); r < edge; r++ {
			for c := uint64(0); c < edge; c++ {
				binary.LittleEndian.PutUint64(data[(r*edge+c)*8:], stridedSlot(uint64(role), r, c, edge))
			}
		}
		for r := uint64(0); r < edge; r++ {
			if n, e := region.writeFieldsBuffer(data[r*edge*8:(r+1)*edge*8], int64((r*stride+uint64(role)*edge)*8), staging); e != nil || uint64(n) != edge*8 {
				t.Fatal(n, e)
			}
		}
	}
	if err = f.Sync(); err != nil {
		t.Fatal(err)
	}
	var samples []map[string]any
	for _, inverse := range []bool{false, true} {
		advice := 0
		if mode == "advised-eviction" {
			// Linux/amd64 POSIX_FADV_DONTNEED=4, own fsynced file only. Success is an
			// accepted advisory request, not proof of cold device/controller caches.
			_, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
			advice = int(errno)
		} else {
			for role, data := range [][]byte{a, b} {
				for r := uint64(0); r < edge; r++ {
					if n, e := region.readFieldsBuffer(data[r*edge*8:(r+1)*edge*8], int64((r*stride+uint64(role)*edge)*8), staging); e != nil || uint64(n) != edge*8 {
						t.Fatal(n, e)
					}
				}
			}
		}
		runtime.GC()
		start := time.Now()
		for role, data := range [][]byte{a, b} {
			for r := uint64(0); r < edge; r++ {
				if n, e := region.readFieldsBuffer(data[r*edge*8:(r+1)*edge*8], int64((r*stride+uint64(role)*edge)*8), staging); e != nil || uint64(n) != edge*8 {
					t.Fatal(n, e)
				}
			}
		}
		read := time.Since(start).Seconds()
		start = time.Now()
		transposeSquareSlots(a, edge, 8)
		transposeSquareSlots(b, edge, 8)
		layout := time.Since(start).Seconds()
		start = time.Now()
		// Exchange the transposed pair. Repeating the operation restores every slot.
		for role, data := range [][]byte{b, a} {
			for r := uint64(0); r < edge; r++ {
				if n, e := region.writeFieldsBuffer(data[r*edge*8:(r+1)*edge*8], int64((r*stride+uint64(role)*edge)*8), staging); e != nil || uint64(n) != edge*8 {
					t.Fatal(n, e)
				}
			}
		}
		write := time.Since(start).Seconds()
		start = time.Now()
		if e := f.Sync(); e != nil {
			t.Fatal(e)
		}
		flush := time.Since(start).Seconds()
		for role := uint64(0); role < 2; role++ {
			for r := uint64(0); r < edge; r++ {
				row := a[:edge*8]
				if n, e := region.ReadAt(row, int64((r*stride+role*edge)*8)); e != nil || uint64(n) != edge*8 {
					t.Fatal(n, e)
				}
				for c := uint64(0); c < edge; c++ {
					want := stridedSlot(role, r, c, edge)
					if !inverse {
						want = stridedSlot(1-role, c, r, edge)
					}
					if binary.LittleEndian.Uint64(row[c*8:]) != want {
						t.Fatal("strided coordinate", role, r, c)
					}
				}
			}
		}
		sample := map[string]any{"inverse": inverse, "read_seconds": read, "layout_seconds": layout, "write_seconds": write, "flush_seconds": flush,
			"advice_errno": advice, "read_calls": 2 * edge, "write_calls": 2 * edge, "read_bytes": 2 * edge * edge * 5, "write_bytes": 2 * edge * edge * 5, "coordinates_match": true}
		samples = append(samples, sample)
		streamTileEvent(fmt.Sprintf("strided-s%d-%s", s, mode), "progress", uint64(len(samples)), 2, "passes", nil)
	}
	// Persist just the active rows plus recipe. Sparse unused holes are not data.
	// The next case can reuse the scratch file after this durable capture.
	target := filepath.Join(out, fmt.Sprintf("active-s%d-%s.bin", s, mode))
	dst, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	for role := uint64(0); role < 2; role++ {
		for r := uint64(0); r < edge; r++ {
			row := a[:edge*8]
			if _, e = region.ReadAt(row, int64((r*stride+role*edge)*8)); e != nil {
				t.Fatal(e)
			}
			layout, e := newFieldByteLayout(2 * s)
			if e != nil {
				t.Fatal(e)
			}
			if e = layout.encode(row, staging); e != nil {
				t.Fatal(e)
			}
			if n, e := dst.Write(staging); e != nil || n != len(staging) {
				t.Fatal(n, e)
			}
		}
	}
	if e = dst.Sync(); e != nil {
		t.Fatal(e)
	}
	if e = dst.Close(); e != nil {
		t.Fatal(e)
	}
	return map[string]any{"s": s, "edge": edge, "stride_slots": stride, "stride_bytes": stride * 5,
		"mode": mode, "sparse_extent_bytes": physical, "active_bytes": 2 * edge * edge * 5, "tile_bytes": 2 * edge * edge * 8, "staging_bytes": edge * 5,
		"active_path": target, "samples": samples, "scope": "Synthetic side-by-side pair at actual field row spacing;own-file eviction advisory only,not full-domain/cold consumer SSD calibration."}
}

func TestStreamingStridedLocalCPU(t *testing.T) {
	for _, mode := range []string{"warm", "advised-eviction"} {
		stridedLocalIO(t, t.TempDir(), t.TempDir(), 17, 8, 64, mode)
	}
}

func TestStreamingStridedLocalProfile(t *testing.T) {
	out, cache := os.Getenv("PIR_STREAM_FFT_OUT"), os.Getenv("PIR_STREAM_FFT_CACHE")
	active := os.Getenv("PIR_STREAM_ACTIVE_CACHE")
	if out == "" || cache == "" || active == "" {
		t.Skip("explicit bounded local true-stride probe")
	}
	var rows []map[string]any
	for _, s := range []int{17, 18} {
		for _, mode := range []string{"warm", "advised-eviction"} {
			rows = append(rows, stridedLocalIO(t, cache, active, s, 2048, uint64(1)<<uint(s), mode))
			raw, e := json.MarshalIndent(rows, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(out, "cases.json"), raw, 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
}

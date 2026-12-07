//go:build liftrs_cpp && cgo

// Measure complete-block Taylor pass fusion with identical native arithmetic
// and bounded buffers. This is a component, not a full streaming transform.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/pprof"
	"syscall"
	"time"

	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	field "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared/field"
)

type word interface{ uint32 | uint64 }

func event(stage, kind string, done, total int, seconds float64) {
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"utc": time.Now().UTC().Format(time.RFC3339Nano), "phase": stage, "event": kind, "completed_passes": done, "total_passes": total, "elapsed_seconds": seconds}); err != nil {
		panic(err)
	}
}

func encode[W word](raw []byte, data []W, width int) {
	for j, v := range data {
		if width == 4 {
			binary.LittleEndian.PutUint32(raw[j*width:], uint32(v))
		} else {
			binary.LittleEndian.PutUint64(raw[j*width:], uint64(v))
		}
	}
}

func measure[W word](s int, cache string) (map[string]any, error) {
	const levels, workers = 4, 8
	width := 4
	if s > 16 {
		width = 8
	}
	length := 32 * (1 << uint(s)) // Two complete blocks spanning four local levels.
	raw, data := make([]byte, length*width), make([]W, length)
	random := uint64(0x9e3779b97f4a7c15) + uint64(s)
	mask := uint64(1)<<uint(2*s) - 1
	for j := range data {
		random ^= random << 13
		random ^= random >> 7
		random ^= random << 17
		data[j] = W(random & mask)
	}
	encode(raw, data, width)
	inputHash := fmt.Sprintf("%x", sha256.Sum256(raw))
	directory := filepath.Join(cache, fmt.Sprintf("s%d", s))
	if err := os.Mkdir(directory, 0700); err != nil {
		return nil, err
	}
	source := filepath.Join(directory, "input.bin")
	if err := os.WriteFile(source, raw, 0600); err != nil {
		return nil, err
	}
	poly, err := field.BinaryPolynomial(s)
	if err != nil {
		return nil, err
	}
	matrix, err := cpp.NewWideMatrix(s, poly, 2*s, s)
	if err != nil {
		return nil, err
	}
	defer matrix.Close()
	apply := func(first, end int, inverse bool) error {
		var e error
		switch values := any(data).(type) {
		case []uint32:
			_, e = matrix.ApplyTaylorBlocks32(values, workers, first, end, inverse)
		case []uint64:
			_, e = matrix.ApplyTaylorBlocks64(values, workers, first, end, inverse)
		}
		return e
	}
	var samples []map[string]any
	var reference string
	for repeat := 0; repeat < 2; repeat++ {
		modes := []string{"per-level", "fused"}
		if repeat == 1 {
			modes[0], modes[1] = modes[1], modes[0]
		}
		for _, mode := range modes {
			name := fmt.Sprintf("%s-%d", mode, repeat)
			path := filepath.Join(directory, name+".bin")
			output, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
			if err != nil {
				return nil, err
			}
			passes := levels
			if mode == "fused" {
				passes = 1
			}
			start := time.Now()
			event(name, "started", 0, passes, 0)
			var readTime, backendTime, writeTime time.Duration
			for pass := 0; pass < passes; pass++ {
				began := time.Now()
				input := output
				if pass == 0 {
					input, err = os.Open(source)
					if err != nil {
						output.Close()
						return nil, err
					}
				}
				_, err = input.ReadAt(raw, 0)
				if pass == 0 {
					input.Close()
				}
				if err != nil {
					output.Close()
					return nil, err
				}
				for j := range data {
					if width == 4 {
						data[j] = W(binary.LittleEndian.Uint32(raw[j*width:]))
					} else {
						data[j] = W(binary.LittleEndian.Uint64(raw[j*width:]))
					}
				}
				readTime += time.Since(began)
				first, end := levels-1-pass, levels-pass
				if mode == "fused" {
					first, end = 0, levels
				}
				began = time.Now()
				if err = apply(first, end, false); err != nil {
					output.Close()
					return nil, err
				}
				backendTime += time.Since(began)
				began = time.Now()
				encode(raw, data, width)
				if _, err = output.WriteAt(raw, 0); err != nil {
					output.Close()
					return nil, err
				}
				if err = output.Sync(); err != nil {
					output.Close()
					return nil, err
				}
				writeTime += time.Since(began)
				event(name, "progress", pass+1, passes, time.Since(start).Seconds())
			}
			seconds := time.Since(start).Seconds()
			if err = output.Close(); err != nil {
				return nil, err
			}
			hash := fmt.Sprintf("%x", sha256.Sum256(raw))
			if reference == "" {
				reference = hash
			}
			if hash != reference {
				return nil, fmt.Errorf("Taylor fusion output differs")
			}
			if err = apply(0, levels, true); err != nil {
				return nil, err
			}
			encode(raw, data, width)
			if fmt.Sprintf("%x", sha256.Sum256(raw)) != inputHash {
				return nil, fmt.Errorf("Taylor inverse differs")
			}
			samples = append(samples, map[string]any{"mode": mode, "repeat": repeat, "passes": passes, "total_seconds": seconds, "read_decode_seconds": readTime.Seconds(), "backend_call_seconds": backendTime.Seconds(), "pack_write_sync_seconds": writeTime.Seconds(), "logical_read_bytes": passes * len(raw), "logical_write_bytes": passes * len(raw), "output_sha256": hash, "inverse_matches": true})
			event(name, "verified", passes, passes, time.Since(start).Seconds())
		}
	}
	return map[string]any{"s": s, "levels": levels, "words": length, "workers": workers, "tile_bytes": len(raw), "host_payload_bytes": 2 * len(raw), "input_sha256": inputHash, "samples": samples}, nil
}

func run() error {
	cache := flag.String("cache", "", "fresh retained payload directory")
	out := flag.String("out", "", "result directory")
	flag.Parse()
	if *cache == "" || *out == "" {
		return fmt.Errorf("cache/out required")
	}
	profile, err := os.Create(filepath.Join(*out, "cpu.pprof"))
	if err != nil {
		return err
	}
	defer profile.Close()
	if err = pprof.StartCPUProfile(profile); err != nil {
		return err
	}
	defer pprof.StopCPUProfile()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(signals)
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		select {
		case <-signals:
			pprof.StopCPUProfile()
			_ = profile.Close()
			event("suite", "terminated", 0, 2, 0)
			os.Exit(143)
		case <-finished:
		}
	}()
	var cases []map[string]any
	for _, s := range []int{16, 18} {
		var row map[string]any
		if s == 16 {
			row, err = measure[uint32](s, *cache)
		} else {
			row, err = measure[uint64](s, *cache)
		}
		if err != nil {
			return err
		}
		cases = append(cases, row)
		data, e := json.MarshalIndent(cases, "", "  ")
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(*out, "cases.json"), append(data, '\n'), 0600); e != nil {
			return e
		}
	}
	event("suite", "passed", 2, 2, 0)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

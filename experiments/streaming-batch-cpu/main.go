//go:build liftrs_cpp && cgo

// This component measurement isolates batch parallelism on real s16/s18 vector
// lengths. It is not a full encoding, disk benchmark, or GPU measurement.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"runtime/pprof"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	cpp "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-cpp"
	field "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared/field"
)

func event(stage string, fields map[string]any) {
	fields["utc"], fields["stage"] = time.Now().UTC().Format(time.RFC3339Nano), stage
	if err := json.NewEncoder(os.Stdout).Encode(fields); err != nil {
		panic(err)
	}
}

func apply(p *cpp.WidePlan, data []uint64, length, batch, workers int, inverse bool, label string) (float64, error) {
	began := time.Now()
	var done atomic.Uint64
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		var previous uint64
		for {
			select {
			case <-ticker.C:
				completed := done.Load()
				kind := "progress"
				if completed == previous {
					kind = "heartbeat-no-completed-vector"
				}
				event(label, map[string]any{"event": kind, "completed_vectors": completed, "total_vectors": len(data) / length, "elapsed_seconds": time.Since(began).Seconds()})
				previous = completed
			case <-stop:
				return
			}
		}
	}()
	defer func() { close(stop); <-stopped }()
	event(label, map[string]any{"event": "started", "batch_vectors": batch, "workers": workers})
	for first := 0; first < len(data)/length; first += batch {
		count := min(batch, len(data)/length-first)
		var next atomic.Uint64
		errors := make(chan error, count)
		work := func() {
			for {
				j := int(next.Add(1)) - 1
				if j >= count {
					return
				}
				index := first + j
				// Nonzero global origins exercise affine row coordinates. No caller
				// buffer overlaps; the plan's read lock permits native concurrency.
				_, err := p.ApplyAt(data[index*length:(index+1)*length], uint64(index+7)*uint64(length), inverse)
				if err != nil {
					errors <- err
					return
				}
				done.Add(1)
			}
		}
		var wg sync.WaitGroup
		for j := 1; j < min(workers, count); j++ {
			wg.Add(1)
			go func() { defer wg.Done(); work() }()
		}
		work()
		wg.Wait()
		close(errors)
		for err := range errors {
			return 0, err
		}
	}
	seconds := time.Since(began).Seconds()
	event(label, map[string]any{"event": "completed", "completed_vectors": done.Load(), "total_vectors": len(data) / length, "seconds": seconds})
	return seconds, nil
}

func digest(data []uint64) string {
	h := sha256.New()
	var raw [8192]byte
	for first := 0; first < len(data); {
		take := min(len(data)-first, len(raw)/8)
		for j := 0; j < take; j++ {
			binary.LittleEndian.PutUint64(raw[8*j:], data[first+j])
		}
		h.Write(raw[:8*take])
		first += take
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func main() {
	if err := run(); err != nil {
		event("error", map[string]any{"event": "failed", "error": err.Error()})
		os.Exit(1)
	}
}

func run() error {
	profile := flag.String("cpuprofile", "", "required retained CPU profile path")
	flag.Parse()
	if *profile == "" {
		panic("CPU profile required")
	}
	f, err := os.Create(*profile)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err = pprof.StartCPUProfile(f); err != nil {
		panic(err)
	}
	defer pprof.StopCPUProfile()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(signals)
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		select {
		case sig := <-signals:
			pprof.StopCPUProfile()
			_ = f.Close()
			event("suite", map[string]any{"event": "terminated", "signal": sig.String()})
			os.Exit(143)
		case <-finished:
		}
	}()
	for _, s := range []int{16, 18} {
		if err = measure(s); err != nil {
			// Returning flushes the profile before main reports failure.
			return err
		}
	}
	event("suite", map[string]any{"event": "passed", "cases": 2})
	return nil
}

func measure(s int) error {
	poly, err := field.BinaryPolynomial(s)
	if err != nil {
		return err
	}
	basis := make([]uint64, s)
	for i := range basis {
		basis[i] = uint64(1) << uint(i)
	}
	p, err := cpp.NewWidePlan(s, poly, basis)
	if err != nil {
		return err
	}
	defer p.Close()
	length, vectors := 1<<uint(s), 16
	input := make([]uint64, length*vectors)
	random := rand.New(rand.NewSource(int64(208000 + s)))
	for j := range input {
		input[j] = random.Uint64() & ((uint64(1) << uint(2*s)) - 1)
	}
	serial, batched := append([]uint64(nil), input...), append([]uint64(nil), input...)
	label := fmt.Sprintf("s%d", s)
	old, err := apply(p, serial, length, 1, 16, false, label+"-one-vector")
	if err != nil {
		return err
	}
	changed, err := apply(p, batched, length, vectors, 16, false, label+"-batched")
	if err != nil {
		return err
	}
	want, got := digest(serial), digest(batched)
	if want != got {
		return fmt.Errorf("s%d forward batch mismatch", s)
	}
	if _, err = apply(p, batched, length, vectors, 16, true, label+"-inverse"); err != nil {
		return err
	}
	if digest(input) != digest(batched) {
		return fmt.Errorf("s%d inverse mismatch", s)
	}
	event(label, map[string]any{"event": "verified", "s": s, "vector_length": length, "vectors": vectors, "one_vector_seconds": old, "batched_seconds": changed,
		"component_speedup": old / changed, "forward_sha256": got, "input_sha256": digest(input), "inverse_matches": true, "array_bytes": 3 * uint64(len(input)) * 8,
		"scope": "64-bit native vector batching only; no SSD/encoding/GPU timing"})
	return nil
}

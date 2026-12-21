// pir-calibrate collects bounded encoding-kernel and workspace service probes.
// It does not encode a database, fetch preprocessing or contact remote storage.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"sort"
	"strconv"
	"strings"
	"time"

	lrs "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared"
)

var sourceRevision = "unknown" // Set with -ldflags for reproducible profiles.

func parseInts(s string) ([]int, error) {
	var out []int
	for _, value := range strings.Split(s, ",") {
		n, e := strconv.Atoi(value)
		if e != nil {
			return nil, e
		}
		out = append(out, n)
	}
	return out, nil
}

func run() error {
	var o lrs.StreamingHardwareOptions
	var output, workers, fields, profile string
	var ioMiB, hostMiB, deviceMiB, maximum, seconds int
	flag.StringVar(&o.Label, "label", "", "Hardware/environment label,required")
	flag.StringVar(&o.WorkDir, "work-dir", "", "Existing workspace directory;only new probe files are removed")
	flag.StringVar(&o.ResidualWorkDir, "residual-work-dir", "", "Optional second workspace matching historical nontranspose storage")
	flag.StringVar(&output, "output", "", "Fresh JSON profile path,required")
	flag.StringVar(&workers, "workers", "auto", "Comma-separated worker points,or auto:1/4/admitted maximum")
	flag.IntVar(&maximum, "cpu-workers", min(runtime.GOMAXPROCS(0), 16), "Admitted CPU maximum,1..16;not a resource reservation")
	flag.StringVar(&fields, "fields", "17,18", "Real field widths to probe:17,18")
	flag.IntVar(&o.Vectors, "vectors", 16, "Power-of-two vector batch2..64;must match comparison profile")
	flag.IntVar(&o.Repeats, "repeats", 3, "Samples per operation,1..9")
	flag.IntVar(&ioMiB, "io-mib", 16, "Workspace/copy probe size1..256MiB;must match comparison profile")
	flag.IntVar(&hostMiB, "host-mib", 256, "Principal host probe payload cap;runtime/context extra")
	flag.IntVar(&deviceMiB, "gpu-mib", 512, "Owned device cap;GPU context extra")
	flag.IntVar(&o.GPUHostWorkers, "gpu-host-workers", 4, "Host workers for optional GPU probes;must fit CPU admission")
	flag.StringVar(&o.CPUArithmetic, "arithmetic", "auto", "auto,portable,clmul")
	flag.StringVar(&o.CUDAPath, "cuda-library", "", "Trusted optional plugin path;empty never opens a GPU")
	flag.StringVar(&profile, "cpuprofile", "", "Fresh optional CPU profile path")
	flag.IntVar(&seconds, "max-seconds", 300, "Deadline checked between bounded synchronous native callbacks")
	flag.Parse()
	if output == "" || maximum < 1 || maximum > 16 || seconds < 1 || seconds > 600 || ioMiB < 1 || hostMiB < 1 || deviceMiB < 0 {
		return fmt.Errorf("fresh output,CPU1..16,positive budgets and deadline1..600 required")
	}
	var e error
	if workers == "auto" {
		counts := map[int]bool{1: true, min(4, maximum): true, maximum: true}
		for w := range counts {
			o.Workers = append(o.Workers, w)
		}
		sort.Ints(o.Workers)
	} else {
		o.Workers, e = parseInts(workers)
		if e != nil {
			return e
		}
	}
	for _, w := range o.Workers {
		if w > maximum {
			return fmt.Errorf("worker point exceeds admitted CPU maximum")
		}
	}
	o.Fields, e = parseInts(fields)
	if e != nil {
		return e
	}
	o.IOBytes, o.HostBudgetBytes, o.DeviceBudgetBytes = uint64(ioMiB)<<20, uint64(hostMiB)<<20, uint64(deviceMiB)<<20
	// Reserve the result before any work. A failed probe retains a partial record.
	file, e := os.OpenFile(output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer file.Close()
	if profile != "" {
		f, e := os.OpenFile(profile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		defer f.Close()
		if e = pprof.StartCPUProfile(f); e != nil {
			return e
		}
		defer pprof.StopCPUProfile()
	}
	began := time.Now()
	o.Notice = func(phase string, done, total uint64) {
		_ = json.NewEncoder(os.Stderr).Encode(map[string]any{"utc": time.Now().UTC().Format(time.RFC3339), "phase": phase, "completed": done, "total": total, "elapsed_seconds": time.Since(began).Seconds()})
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(seconds)*time.Second)
	defer cancel()
	p, e := lrs.CalibrateStreamingHardware(ctx, o)
	result := struct {
		lrs.StreamingHardwareProfile
		Revision string
		Error    string `json:",omitempty"`
	}{StreamingHardwareProfile: p, Revision: sourceRevision}
	if e != nil {
		result.Error = e.Error()
	}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	return e
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}

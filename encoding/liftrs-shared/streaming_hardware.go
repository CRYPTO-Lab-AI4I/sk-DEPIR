package liftrs

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"os"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"
)

// StreamingHardwarePoint measures seconds per value for kernels, per byte for
// memory/file service. Locations distinguish current workspace and legacy anchors.
// Kernel timings include synchronous GPU transfers when Backend is cuda.
type StreamingHardwarePoint struct {
	Kind, Backend, Location string
	S, Workers              int
	Units                   uint64
	SecondsPerUnit          float64
	Samples                 []float64
	Digest                  string `json:",omitempty"`
	OwnedDeviceBytes        uint64 `json:",omitempty"`
}

// StreamingHardwareProfile is a bounded component calibration, not an encoder
// throughput guarantee. Signature fixes workload shape; no source code is fetched.
// Complete=false profiles retain partial evidence but must not price execution.
type StreamingHardwareProfile struct {
	Version                                                  int
	Signature, Label, GOOS, GOARCH, GoVersion, CPUArithmetic string
	Vectors, Repeats, GPUHostWorkers                         int
	IOBytes, HostBudgetBytes, DeviceBudgetBytes              uint64
	StartedUTC                                               string
	Complete                                                 bool
	Points                                                   []StreamingHardwarePoint
	Skipped                                                  []string
	Seconds                                                  float64
}

// StreamingHardwareOptions controls explicit probes. HostBudgetBytes covers
// principal probe arrays/metadata; Go/runtime/OS and GPU context need extra room.
// No directories are created. Only new private temporary files beneath WorkDir
// and optional ResidualWorkDir are touched. All numerical callbacks are synchronous and bounded;
// context cancellation is checked between callbacks, not inside native kernels.
type StreamingHardwareOptions struct {
	Label, WorkDir, ResidualWorkDir, CPUArithmetic, CUDAPath string
	Workers                                                  []int
	Fields                                                   []int
	Vectors, Repeats, GPUHostWorkers                         int
	IOBytes, HostBudgetBytes, DeviceBudgetBytes              uint64
	Notice                                                   func(string, uint64, uint64)
}

// CalibrateStreamingHardware measures existing CPU/optional CUDA kernels plus
// copy and file service. It never allocates a database or reads preprocessing.
// Worker lists are explicit; callers own CPU/resource admission. No GPU is opened
// without CUDAPath. The caller should persist a returned partial profile on error.
func CalibrateStreamingHardware(ctx context.Context, o StreamingHardwareOptions) (p StreamingHardwareProfile, err error) {
	began := time.Now()
	p = StreamingHardwareProfile{Version: 1, Signature: "liftrs-hardware-v1", Label: o.Label, GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, GoVersion: runtime.Version(), Vectors: o.Vectors, Repeats: o.Repeats, IOBytes: o.IOBytes, HostBudgetBytes: o.HostBudgetBytes, DeviceBudgetBytes: o.DeviceBudgetBytes, GPUHostWorkers: o.GPUHostWorkers, StartedUTC: began.UTC().Format(time.RFC3339)}
	defer func() { p.Seconds = time.Since(began).Seconds() }()
	if ctx == nil || o.Label == "" || o.WorkDir == "" || len(o.Workers) == 0 || len(o.Workers) > 8 || len(o.Fields) == 0 || len(o.Fields) > 2 || o.Vectors < 2 || o.Vectors > 64 || o.Vectors&(o.Vectors-1) != 0 || o.Repeats < 1 || o.Repeats > 9 || o.IOBytes < 1<<20 || o.IOBytes > 256<<20 || o.IOBytes%65536 != 0 || o.HostBudgetBytes < o.IOBytes*2 {
		return p, fmt.Errorf("invalid bounded hardware probe options")
	}
	if !nativeStreamingAvailable() {
		return p, fmt.Errorf("calibration kernels require liftrs_cpp and cgo")
	}
	arithmetic := o.CPUArithmetic
	if arithmetic == "" || arithmetic == "auto" {
		arithmetic = "portable"
		if nativeCPUArithmeticAvailable("clmul") {
			arithmetic = "clmul"
		}
	}
	if arithmetic != "portable" && arithmetic != "clmul" {
		return p, fmt.Errorf("calibration arithmetic must be portable or clmul")
	}
	p.CPUArithmetic = arithmetic
	workers := slices.Clone(o.Workers)
	sort.Ints(workers)
	for i, w := range workers {
		if w < 1 || w > o.Vectors || (i > 0 && workers[i-1] == w) {
			return p, fmt.Errorf("probe workers must be unique, positive and fit the vector batch")
		}
	}
	if o.CUDAPath != "" && (o.GPUHostWorkers < 1 || o.GPUHostWorkers > workers[len(workers)-1] || o.DeviceBudgetBytes < 64<<20) {
		return p, fmt.Errorf("GPU probe needs admitted host workers and device budget")
	}
	digests := make(map[string]string)
	seen := map[int]bool{}
	for _, s := range o.Fields {
		if (s != 17 && s != 18) || seen[s] {
			return p, fmt.Errorf("calibration fields must be unique 17/18")
		}
		seen[s] = true
	}
	for _, s := range o.Fields {
		h, _, e := canonicalScalingCodeHeader(s, 5, 1, uint64(1)<<uint(2*s))
		if e != nil {
			return p, e
		}
		for _, backend := range []string{"cpu", "cuda"} {
			if backend == "cuda" && o.CUDAPath == "" {
				continue
			}
			counts := workers
			if backend == "cuda" {
				counts = []int{o.GPUHostWorkers}
			}
			for _, w := range counts {
				if e = ctx.Err(); e != nil {
					return p, e
				}
				points, e := probeHardwareKernels(ctx, o, h, arithmetic, backend, w, digests)
				p.Points = append(p.Points, points...)
				if e != nil {
					return p, e
				}
			}
		}
	}
	host, skipped, e := probeHardwareFiles(ctx, o)
	p.Points = append(p.Points, host...)
	p.Skipped = append(p.Skipped, skipped...)
	if e != nil {
		return p, e
	}
	p.Complete = true
	return p, nil
}

func hardwareDigest(data []uint64) string {
	h := sha256.New()
	raw := make([]byte, 64<<10)
	for len(data) > 0 {
		n := min(len(data), len(raw)/8)
		for i, v := range data[:n] {
			binary.LittleEndian.PutUint64(raw[i*8:], v)
		}
		h.Write(raw[:n*8])
		data = data[n:]
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func hardwareMedian(values []float64) float64 {
	v := slices.Clone(values)
	sort.Float64s(v)
	return v[len(v)/2]
}

func probeHardwareKernels(ctx context.Context, o StreamingHardwareOptions, h ScalingCodeHeader, arithmetic, backend string, workers int, digests map[string]string) (points []StreamingHardwarePoint, err error) {
	s := h.Spec.FieldDegree
	length := uint64(1) << uint(s)
	words := length * uint64(o.Vectors)
	wordBytes := 8 * words
	phase := func(n uint64) (fileFFTPlan, error) {
		return newFileFFTPlan(fileFFTOptions{Elements: n, Width: 8, TileBytes: wordBytes, TransposeEdge: 256, InPlace: true, HostLimit: 1 << 30})
	}
	pre, e := phase(h.N / 2)
	if e != nil {
		return nil, e
	}
	full, e := phase(h.N)
	if e != nil {
		return nil, e
	}
	scratch := uint64(0)
	for _, v := range []fileFFTPlan{pre, full} {
		scratch += 8 * max(min(uint64(workers), v.TileWords/v.Rows)*v.Rows, min(uint64(workers), v.TileWords/v.Columns)*v.Columns)
	}
	if 2*wordBytes+scratch+(64<<20) > o.HostBudgetBytes {
		return nil, fmt.Errorf("probe principal host budget exceeded")
	}
	options := fileClientOptions{Backend: backend, Workers: workers, CPUArithmetic: arithmetic, BackendHostReserve: 64 << 20, GPUBlocks: backend == "cuda"}
	if backend == "cuda" {
		if 4*wordBytes+(32<<20) > o.DeviceBudgetBytes {
			return nil, fmt.Errorf("probe device plan exceeds cap before allocation")
		}
		options.CUDAPath = o.CUDAPath
		options.DeviceLimit = o.DeviceBudgetBytes
		options.DeviceReserve = 32 << 20
	}
	plan := fileClientPlan{Header: h, Options: options, Prefix: pre, Full: full}
	if backend == "cuda" {
		plan.DevicePayloadBytes = o.DeviceBudgetBytes
	}
	owner, e := makeStreamingBackend[uint64](plan)
	if e != nil {
		return nil, e
	}
	defer owner.close()
	input, data := make([]uint64, words), make([]uint64, words)
	for i := range input {
		input[i] = (uint64(i)*0x9e3779b97f4a7c15 + uint64(s)) & (h.N - 1)
	}
	field, e := newWideOrbitField(s, h.Polynomial)
	if e != nil {
		return nil, e
	}
	for _, kind := range []string{"rows", "columns", "taylor", "pointwise"} {
		label := fmt.Sprintf("calibrate-s%d-%s-w%d-%s", s, backend, workers, kind)
		point := StreamingHardwarePoint{Kind: kind, Backend: backend, S: s, Workers: workers, Units: words, OwnedDeviceBytes: owner.backend.OwnedDeviceBytes()}
		for repeat := 0; repeat < o.Repeats; repeat++ {
			if e = ctx.Err(); e != nil {
				return points, e
			}
			if o.Notice != nil {
				o.Notice(label, uint64(repeat), uint64(o.Repeats))
			}
			copy(data, input)
			start := time.Now()
			switch kind {
			case "rows", "columns":
				e = owner.backend.Full.Vectors(data, kind == "columns", false, length-uint64(o.Vectors), uint64(o.Vectors))
			// Complete blocks need rows*2^end values;Vectors fixes the measured
			// low-level span,not the production fusion-depth policy.
			case "taylor":
				e = owner.backend.Full.Blocks(data, 0, bits.Len(uint(o.Vectors))-1, false)
			case "pointwise":
				e = owner.backend.FullProduct(data, input)
			}
			elapsed := time.Since(start).Seconds()
			if e != nil {
				return points, e
			}
			digest := hardwareDigest(data)
			key := fmt.Sprintf("s%d-%s", s, kind)
			if want, ok := digests[key]; ok && want != digest {
				return points, fmt.Errorf("calibration cross-worker/backend output mismatch:%s", label)
			}
			digests[key] = digest
			point.Digest = digest
			if kind == "pointwise" {
				for _, i := range []int{0, len(data) - 1} {
					if data[i] != field.mul(input[i], input[i]) {
						return points, fmt.Errorf("calibration product oracle")
					}
				}
			} else {
				start = time.Now()
				if kind == "taylor" {
					e = owner.backend.Full.Blocks(data, 0, bits.Len(uint(o.Vectors))-1, true)
				} else {
					e = owner.backend.Full.Vectors(data, kind == "columns", true, length-uint64(o.Vectors), uint64(o.Vectors))
				}
				elapsed += time.Since(start).Seconds()
				if e != nil {
					return points, e
				}
				if !slices.Equal(data, input) {
					return points, fmt.Errorf("calibration inverse mismatch:%s", label)
				}
				elapsed /= 2
			}
			point.Samples = append(point.Samples, elapsed/float64(words))
			if o.Notice != nil {
				o.Notice(label, uint64(repeat+1), uint64(o.Repeats))
			}
		}
		point.SecondsPerUnit = hardwareMedian(point.Samples)
		points = append(points, point)
	}
	return points, nil
}

func probeHardwareFiles(ctx context.Context, o StreamingHardwareOptions) (points []StreamingHardwarePoint, skipped []string, err error) {
	data, copyBuffer := make([]byte, o.IOBytes), make([]byte, o.IOBytes)
	for i := range data {
		data[i] = byte(i*17 + 3)
	}
	copyPoint := StreamingHardwarePoint{Kind: "memory-copy", Backend: "host", Workers: 1, Units: o.IOBytes}
	for i := 0; i < o.Repeats; i++ {
		if e := ctx.Err(); e != nil {
			return nil, nil, e
		}
		start := time.Now()
		copy(copyBuffer, data)
		copyPoint.Samples = append(copyPoint.Samples, time.Since(start).Seconds()/float64(o.IOBytes))
	}
	if !slices.Equal(copyBuffer, data) {
		return nil, nil, fmt.Errorf("copy calibration mismatch")
	}
	copyPoint.SecondsPerUnit = hardwareMedian(copyPoint.Samples)
	points = append(points, copyPoint)
	locations := []struct{ name, dir string }{{"workspace", o.WorkDir}}
	if o.ResidualWorkDir != "" {
		locations = append(locations, struct{ name, dir string }{"residual", o.ResidualWorkDir})
	}
	for _, location := range locations {
		f, e := os.CreateTemp(location.dir, "pir-calibration-*")
		if e != nil {
			return points, skipped, e
		}
		// Only newly created,cheap probe data is removed;preprocessing is never touched.
		measured, skippedAdvice, e := func() ([]StreamingHardwarePoint, string, error) {
			defer f.Close()
			defer os.Remove(f.Name())
			warm, e := probeHardwareFile(ctx, o, f, location.name, data, copyBuffer, false)
			if e != nil {
				return warm, "", e
			}
			advised, e := probeHardwareFile(ctx, o, f, location.name, data, copyBuffer, true)
			warm = append(warm, advised...)
			if errors.Is(e, errHardwareAdvice) {
				return warm, location.name + ":advised reads unavailable:" + e.Error(), nil
			}
			return warm, "", e
		}()
		points = append(points, measured...)
		if skippedAdvice != "" {
			skipped = append(skipped, skippedAdvice)
		}
		if e != nil {
			return points, skipped, e
		}
	}
	return points, skipped, nil
}

var errHardwareAdvice = errors.New("file cache advice unavailable")

// Warm and advised service share the same checked read loop. Only advice failure
// is missing coverage;I/O errors,corrupt readback and cancellation fail the probe.
func probeHardwareFile(ctx context.Context, o StreamingHardwareOptions, f *os.File, location string, data, buffer []byte, advised bool) (points []StreamingHardwarePoint, err error) {
	kinds := []string{"disk-write-sync", "disk-read-warm", "disk-stride-warm"}
	if advised {
		kinds = []string{"disk-read-advised", "disk-stride-advised"}
	}
	for _, kind := range kinds {
		stride := strings.Contains(kind, "stride")
		read := kind != "disk-write-sync"
		point := StreamingHardwarePoint{Kind: kind, Backend: "host", Location: location, Workers: 1, Units: o.IOBytes}
		if stride {
			point.Units /= 16
		}
		for repeat := 0; repeat < o.Repeats; repeat++ {
			if e := ctx.Err(); e != nil {
				return points, e
			}
			if advised {
				// Advisory,not a cold-device guarantee. Complete warm data was
				// flushed by the preceding write phase before this call.
				if e := adviseHardwareFile(f); e != nil {
					return points, fmt.Errorf("%w: %v", errHardwareAdvice, e)
				}
			}
			if read {
				clear(buffer)
			} // Keep stale data from hiding a broken read.
			if o.Notice != nil {
				o.Notice("calibrate-"+location+"-"+kind, uint64(repeat), uint64(o.Repeats))
			}
			start := time.Now()
			switch {
			case !read:
				_, err = f.WriteAt(data, 0)
				if err == nil {
					err = f.Sync()
				}
			case stride:
				for offset := 0; offset < len(data) && err == nil; offset += 65536 {
					_, err = f.ReadAt(buffer[offset:offset+4096], int64(offset))
				}
			default:
				_, err = f.ReadAt(buffer, 0)
			}
			if err != nil {
				return points, err
			}
			point.Samples = append(point.Samples, time.Since(start).Seconds()/float64(point.Units))
			if read {
				if stride {
					for offset := 0; offset < len(data); offset += 65536 {
						if !slices.Equal(buffer[offset:offset+4096], data[offset:offset+4096]) {
							return points, fmt.Errorf("strided calibration readback mismatch")
						}
					}
				} else if !slices.Equal(buffer, data) {
					return points, fmt.Errorf("calibration readback mismatch")
				}
			}
			if o.Notice != nil {
				o.Notice("calibrate-"+location+"-"+kind, uint64(repeat+1), uint64(o.Repeats))
			}
		}
		point.SecondsPerUnit = hardwareMedian(point.Samples)
		points = append(points, point)
	}
	return points, nil
}

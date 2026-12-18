package liftrs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// StreamingComputeAvailability declares what the application may use, not hardware
// detection or performance scaling. MaxCPUWorkers applies to GPU host work too.
// CUDADeviceBytes caps admitted owned-device buffers/reserve; leave additional room
// for driver/context allocations. CUDA=false needs neither CUDA nor a plugin.
// Only configurations with explicit prices for these compute settings can rank.
type StreamingComputeAvailability struct {
	MaxCPUWorkers   int
	CUDA            bool
	CUDADeviceBytes uint64
}

func (c StreamingComputeAvailability) admits(p StreamingRangePlan) bool {
	o := p.Numerical.Options
	if o.Workers > c.MaxCPUWorkers {
		return false
	}
	if o.Backend == "cpu" {
		return true
	}
	return c.CUDA && p.Numerical.DeviceBytes <= c.CUDADeviceBytes
}

// StreamingEncodingRequest composes trusted configs,caller constraints and already
// verified range adapters. Directory must be fresh with an existing parent;the
// client creates a 0700 directory and two 0600 workfiles, retaining them on success
// and failure. Readers/upload stay caller-owned. Source/manifest construction and
// their admission occur before this call;no cloud service or source secret is inferred.
//
// Preview selects/reports without workspace creation,upload/backend calls or
// source payload I/O. Otherwise Upload is required. OnSelected runs before creating
// files and may return an application error;it must not mutate shared adapters.
// Notice receives the existing phase counters. No automatic retry/resume is added.
type StreamingEncodingRequest struct {
	Code           *StreamingCodeRanges
	Message        *StreamingRangeReader
	Configurations []StreamingRangeClientConfig
	Budget         StreamingRangeMemoryBudget
	Compute        StreamingComputeAvailability
	Environment    string
	Directory      string
	Upload         StreamingUpload
	Preview        bool
	OnSelected     func(StreamingEncodingSelection) error
	Notice         func(string, uint64, uint64)
}

// StreamingEncodingSelection reports the exact admitted options,host/device/disk
// ledger and predicted latency/provenance before execution. Unranked includes both
// unavailable-compute and unpriced candidates;no missing cost is treated as zero.
// Prediction is not measured latency or proof of a globally fastest configuration.
type StreamingEncodingSelection struct {
	Environment string
	Compute     StreamingComputeAvailability
	Choice      StreamingRangeConfigChoice
	Rejected    int
	Unranked    int
}

// StreamingEncodingResult separates selection from measured encoding/publication.
// WorkPaths identify retained private files;no full local input/output copy is added.
// Committed remains authoritative if a later workfile-close error is returned.
type StreamingEncodingResult struct {
	SelectionSeconds, TotalSeconds float64 // Outer selection and complete call wall time,including workspace/report/close handling.
	Selection                      StreamingEncodingSelection
	Selected                       bool
	WorkPaths                      [2]string
	Encoding                       StreamingRangeBudgetResult
}

// RunStreamingEncoding selects under RAM/disk/compute constraints,creates a fresh
// private workspace and encodes verified streamed inputs to a provisional upload.
// It composes SelectStreamingRangeClient and the same CPU/optional-GPU schedule.
// No new numerical kernel,provider protocol,masking/permutation or calibration.
//
// Before delegating execution,errors abort a supplied unpublished upload once.
// After delegation,the existing encoder owns publication:in particular a Commit
// error is ambiguous and must not trigger Abort or automatic retry. A successful
// commit is never undone by workspace housekeeping. Private files are never deleted.
func RunStreamingEncoding(request StreamingEncodingRequest) (result StreamingEncodingResult, err error) {
	began := time.Now()
	defer func() { result.TotalSeconds = time.Since(began).Seconds() }()
	delegated := false
	defer func() {
		if err != nil && !delegated && !request.Preview && request.Upload != nil {
			err = errors.Join(err, request.Upload.Abort())
		}
	}()
	c := request.Compute
	if c.MaxCPUWorkers < 1 || c.MaxCPUWorkers > 64 || (c.CUDA && c.CUDADeviceBytes == 0) {
		return result, fmt.Errorf("explicit 1..64 CPU workers and positive CUDA budget when enabled required")
	}
	selectionBegan := time.Now()
	client, ranked, e := selectStreamingRangeClient(request.Code, request.Message, request.Configurations, request.Budget, request.Environment, c.admits)
	result.SelectionSeconds = time.Since(selectionBegan).Seconds()
	result.Selection = StreamingEncodingSelection{Environment: request.Environment, Compute: c, Rejected: len(ranked.Rejected), Unranked: ranked.Uncalibrated}
	if e != nil {
		return result, e
	}
	result.Selection.Choice = ranked.Choices[0]
	result.Selected = true
	if request.OnSelected != nil {
		if e = request.OnSelected(result.Selection); e != nil {
			return result, e
		}
	}
	if request.Preview {
		return result, nil
	}
	if request.Upload == nil {
		return result, fmt.Errorf("provisional upload required")
	}
	if request.Directory == "" {
		return result, fmt.Errorf("fresh private workspace directory required")
	}
	if e = os.Mkdir(request.Directory, 0700); e != nil {
		return result, fmt.Errorf("create private workspace: %w", e)
	}
	var work [2]*os.File
	defer func() {
		for _, file := range work {
			if file != nil {
				err = errors.Join(err, file.Close())
			}
		}
	}()
	for i := range work {
		path := filepath.Join(request.Directory, fmt.Sprintf("work-%d.bin", i))
		work[i], e = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if e != nil {
			return result, fmt.Errorf("create private workfile: %w", e)
		}
		result.WorkPaths[i] = path
	}
	delegated = true
	result.Encoding, err = client.Encode(request.Code, request.Message, work, request.Upload, request.Notice)
	return result, err
}

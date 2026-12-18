package liftrs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func encodingRequestFixture(t *testing.T) StreamingEncodingRequest {
	t.Helper()
	code, message, _ := rangeClientFixture(t, 4)
	cpu := rangeSelectionFixture(t, code, message, "cpu", "", 384)
	gpu := rangeSelectionFixture(t, code, message, "cuda", "/trusted/plugin.so", 384)
	for i := range gpu.Model.Cases {
		gpu.Model.Cases[i].LocalSeconds /= 100
	}
	budget := cpu.Budget
	budget.Memory.TotalBytes, budget.Memory.HeadroomBytes, budget.TransportBytes = 32<<20, 4<<20, 1<<20
	return StreamingEncodingRequest{Code: code, Message: message, Configurations: []StreamingRangeClientConfig{cpu, gpu},
		Budget: budget, Compute: StreamingComputeAvailability{MaxCPUWorkers: 4}, Environment: cpu.Environment,
		Directory: filepath.Join(t.TempDir(), "workspace"), Preview: true}
}

func TestStreamingEncodingPreviewAndCompute(t *testing.T) {
	r := encodingRequestFixture(t)
	beforeCode, beforeMessage := r.Code.source.Stats(), r.Message.Stats()
	upload := &rangeTestUpload{}
	r.Upload = upload
	result, e := RunStreamingEncoding(r)
	if e != nil || !result.Selected || result.Selection.Choice.Plan.Numerical.Options.Backend != "cpu" {
		t.Fatal("CPU selection", e)
	}
	if _, e = os.Stat(r.Directory); !os.IsNotExist(e) {
		t.Fatal("preview created workspace")
	}
	if upload.aborts != 0 || upload.commits != 0 || r.Code.source.Stats() != beforeCode || r.Message.Stats() != beforeMessage {
		t.Fatal("preview used adapters")
	}
	r.Compute.CUDA = true
	r.Compute.CUDADeviceBytes = 512 << 20
	result, e = RunStreamingEncoding(r)
	if e != nil || result.Selection.Choice.Plan.Numerical.Options.Backend != "cuda" {
		t.Fatal("available GPU", e)
	}
	r.Compute.CUDADeviceBytes = 1
	result, e = RunStreamingEncoding(r)
	if e != nil || result.Selection.Choice.Plan.Numerical.Options.Backend != "cpu" {
		t.Fatal("GPU budget ignored", e)
	}
	r.Compute.MaxCPUWorkers = 1
	if _, e = RunStreamingEncoding(r); !errors.Is(e, ErrStreamingRuntimeUncalibrated) {
		t.Fatal("missing compute price became fallback", e)
	}
}

func TestStreamingEncodingOwnershipErrors(t *testing.T) {
	for _, mode := range []string{"compute", "selected-callback", "existing-workspace"} {
		r := encodingRequestFixture(t)
		r.Preview = false
		upload := &rangeTestUpload{}
		r.Upload = upload
		switch mode {
		case "compute":
			r.Compute.MaxCPUWorkers = 0
		case "selected-callback":
			r.OnSelected = func(StreamingEncodingSelection) error { return errors.New("application stopped before execution") }
		case "existing-workspace":
			if e := os.Mkdir(r.Directory, 0700); e != nil {
				t.Fatal(e)
			}
		}
		_, e := RunStreamingEncoding(r)
		if e == nil || upload.aborts != 1 || upload.commits != 0 {
			t.Fatal(mode, e, upload)
		}
		if mode != "existing-workspace" {
			if _, e = os.Stat(r.Directory); !os.IsNotExist(e) {
				t.Fatal("premature workspace", mode)
			}
		}
	}
}

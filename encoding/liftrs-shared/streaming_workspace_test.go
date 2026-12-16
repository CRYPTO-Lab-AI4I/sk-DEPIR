package liftrs

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingWorkspaceViews(t *testing.T) {
	path := filepath.Join(t.TempDir(), "work")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err = file.Truncate(100); err != nil {
		t.Fatal(err)
	}
	workspace := &coefficientWorkspace{capacity: 37}
	if err = workspace.prepare(file, 100); err != nil {
		t.Fatal(err)
	}
	if workspace.resident.snapshot().LoadBytes != 0 {
		t.Fatal("workspace unexpectedly preloaded")
	}
	left, err := newFileRegion(file, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	right, err := newFileRegion(file, 20, 20)
	if err != nil {
		t.Fatal(err)
	}
	left, right = workspace.bind(left), workspace.bind(right)
	if err = checkFileRegions(left, right); err != nil {
		t.Fatal(err)
	}
	if _, err = left.WriteAt(bytes.Repeat([]byte{7}, 20), 0); err != nil {
		t.Fatal(err)
	}
	if _, err = right.WriteAt(bytes.Repeat([]byte{9}, 20), 0); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, 20)
	if _, err = right.ReadAt(got, 0); err != nil || !bytes.Equal(got, bytes.Repeat([]byte{9}, 20)) {
		t.Fatal("shared disjoint read", err)
	}
	// Data stays in RAM across operations. The suffix beyond the admitted pool
	// is visible in the backing file immediately; cached writes are not.
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if raw[0] != 0 || raw[20] != 0 || raw[39] != 9 {
		t.Fatal("cache prematurely flushed or suffix lost")
	}
	allocation := &workspace.resident.data[0]
	promoted, err := newFileRegion(file, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	promoted = workspace.bind(promoted)
	if _, err = promoted.ReadAt(got, 0); err != nil || got[0] != 7 || allocation != &workspace.resident.data[0] {
		t.Fatal("allocation/view handoff", err)
	}
	var stats fileFFTStats
	if err = workspace.finish(&stats, nil); err != nil {
		t.Fatal(err)
	}
	if stats.Resident == nil || stats.Resident.ResidentBytes != 37 || stats.Resident.LoadBytes != 0 || stats.Resident.FlushBytes != 37 {
		t.Fatal("workspace flush/accounting", stats)
	}
	raw, err = os.ReadFile(path)
	if err != nil || raw[0] != 7 || raw[20] != 9 || raw[40] != 0 {
		t.Fatal("final flush or untouched tail", err)
	}
	if err = workspace.prepare(file, 100); err == nil {
		t.Fatal("allocation initialized twice")
	}
	outside := promoted
	outside.offset = 1
	if err = validateFileRegion(outside); err == nil {
		t.Fatal("parent extent violation")
	}
}

func TestStreamingWorkspaceAdmission(t *testing.T) {
	for _, backend := range []string{"cpu", "cuda"} {
		_, raw, _, _ := coefficientFileFixture(t, 4)
		h, err := ReadScalingCodeHeader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		o := smallPublicClientOptions(backend, "/trusted/library.so")
		o.DiskMode = "reuse"
		base, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		o.ResidentScope = "pipeline"
		o.Prefix.ResidentBytes = 111
		o.Full.ResidentBytes = 333
		p, err := PlanStreamingClient(h, o)
		if err != nil {
			t.Fatal(err)
		}
		if p.ResidentPoolBytes != 333 || p.EncodingHostBytes != base.EncodingHostBytes+333 || p.internal.Prefix.ResidentBytes != 0 || p.internal.Full.ResidentBytes != 0 || p.DeviceBytes != base.DeviceBytes || p.WorkspaceBytes != base.WorkspaceBytes {
			t.Fatal("shared maximum/reserves", backend, p)
		}
		o.HostBufferLimit = p.EncodingHostBytes + p.ManagedHostReserveBytes
		if _, err = PlanStreamingClient(h, o); err != nil {
			t.Fatal("exact pool cap", err)
		}
		o.HostBufferLimit--
		if _, err = PlanStreamingClient(h, o); err == nil {
			t.Fatal("under-budget pool admitted")
		}
		o.HostBufferLimit = base.Options.HostBufferLimit
		o.DiskMode = "standard"
		if _, err = PlanStreamingClient(h, o); err == nil {
			t.Fatal("non-reuse pool admitted")
		}
		o.DiskMode = "reuse"
		o.ResidentScope = "invalid"
		if _, err = PlanStreamingClient(h, o); err == nil {
			t.Fatal("unknown lifetime admitted")
		}
	}
}

func TestStreamingWorkspaceFlushFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "readonly")
	if err := os.WriteFile(path, make([]byte, 64), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	workspace := &coefficientWorkspace{capacity: 64}
	if err = workspace.prepare(file, 64); err != nil {
		t.Fatal(err)
	}
	region, err := newFileRegion(file, 0, 64)
	if err != nil {
		t.Fatal(err)
	}
	region = workspace.bind(region)
	if _, err = region.WriteAt([]byte{9}, 0); err != nil {
		t.Fatal(err)
	}
	var stats fileFFTStats
	if err = workspace.finish(&stats, nil); err == nil || stats.Resident == nil || stats.Resident.WriteCalls == 0 {
		t.Fatal("terminal pool flush failure hidden", err, stats)
	}
}

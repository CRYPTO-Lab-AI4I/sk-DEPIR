package liftrs

import (
	"fmt"
	"math/bits"
)

// StreamingPlanOptions describes explicit CPU/CUDA tile-buffer admission, not a
// runnable encoder. HostBufferLimit includes pageable and pinned tile buffers;
// code/plan metadata, Go/native runtime and filesystem cache are additional.
// DeviceMemoryLimit includes the caller's DeviceReserve but excludes driver and
// context memory. A CUDA plan does not initialize CUDA or establish availability.
type StreamingPlanOptions struct {
	Backend                          string
	Workers                          int
	TileBytes, HostBufferLimit       uint64
	DeviceMemoryLimit, DeviceReserve uint64
}

// StreamingTransformPlan reports batch parallelism available to local kernels.
// These counts describe independent vectors, not measured CPU/GPU utilization.
// Dimension-one and constant transforms may have fewer jobs than Workers.
type StreamingTransformPlan struct {
	Elements, RowLength, ColumnLength           uint64
	RowVectorsPerBatch, ColumnVectorsPerBatch   uint64
	AvailableRowWorkers, AvailableColumnWorkers uint64
	Inverse                                     bool
}

// StreamingEncodingPlan is a bounded-size resource inventory for the proposed
// SSD encoder. It contains no database-sized arrays and allocates no workspace.
// HostBufferBytes counts at least four CPU tiles (more if wide worker scratch
// plus three I/O/layout tiles needs it) or six CUDA host tiles
// (two pinned) plus two64KiB I/O staging buffers. DeviceBufferBytes counts four
// CUDA tiles; DeviceReserve covers additional explicitly budgeted metadata.
// WorkspaceFileBytes allows reuse as64-bit coordinate/value records even when
// extension words are32 bits. Scratch contents are not restart checkpoints.
// This first slice covers transform/staging buffers only; ordering and source/
// sink queues need their own lifetime inventory within the host cap. Actual
// backend allocations must reconcile with a complete plan before execution.
type StreamingEncodingPlan struct {
	Backend                                                                     string
	Workers                                                                     int
	FieldDegree                                                                 int
	ExtensionBytes, PrefixElements, TileBytes                                   uint64
	HostBufferBytes, CPUVectorScratchBytes, LayoutScratchBytes, PinnedHostBytes uint64
	DeviceBufferBytes, DeviceReserve                                            uint64
	WorkspaceFileBytes, TotalWorkspaceBytes                                     uint64
	ArtifactPayloadBytes, MessagePackedBytes, OutputBytes                       uint64
	Transforms                                                                  [5]StreamingTransformPlan
}

// PlanStreamingEncoding checks shape, tile sizes and explicit buffer caps without
// loading payloads, creating files, or initializing a backend. The header must
// come from verified code data; this function checks only cardinalities/width,
// not field identifiers, payload hashes, code identities or PIR security.
// The current two-file schedule requires both prefix operands to fit one domain.
// This planning API does not claim a working streaming CPU or CUDA encoder.
func PlanStreamingEncoding(h ScalingCodeHeader, o StreamingPlanOptions) (StreamingEncodingPlan, error) {
	var p StreamingEncodingPlan
	if h.Spec.Dimension != 2 || !scalingCodeShape(h.Spec.FieldDegree, h.Spec.CurveDegree, h.K, h.N) {
		return p, fmt.Errorf("invalid streaming code shape")
	}
	width := uint64(4)
	if h.Spec.FieldDegree > 16 {
		width = 8
	}
	if uint64(h.ExtensionBytes) != width || o.Workers < 1 || o.Workers > 64 ||
		o.TileBytes == 0 || o.TileBytes%width != 0 || o.HostBufferLimit == 0 {
		return p, fmt.Errorf("invalid streaming width, workers, tile or host cap")
	}
	prefix := uint64(1) << uint(bits.Len64(2*h.K-2))
	if prefix > h.N/2 {
		return p, fmt.Errorf("streaming prefix operands exceed one domain")
	}
	// Shape checks above bound N to2^40, so byte/count products below fit64 bits.
	tile := min(o.TileBytes, width*h.N)
	if tile < width*(uint64(1)<<uint(h.Spec.FieldDegree)) {
		return p, fmt.Errorf("streaming tile cannot hold a full local vector")
	}
	p = StreamingEncodingPlan{Backend: o.Backend, Workers: o.Workers,
		FieldDegree: h.Spec.FieldDegree, ExtensionBytes: width,
		PrefixElements: prefix, TileBytes: tile,
		HostBufferBytes:      4*tile + 2*65536 + 32*33*width,
		LayoutScratchBytes:   32 * 33 * width,
		WorkspaceFileBytes:   max(width, uint64(8)) * h.N,
		ArtifactPayloadBytes: 4*(h.K+1) + width*h.N,
		MessagePackedBytes:   (h.K*uint64(h.Spec.FieldDegree) + 7) / 8,
		OutputBytes:          (h.N*uint64(h.Spec.FieldDegree) + 7) / 8}
	p.TotalWorkspaceBytes = 2 * p.WorkspaceFileBytes
	switch o.Backend {
	case "cpu":
		// Narrow storage still uses uint64 native vector scratch. Small batches
		// can need two storage-tile equivalents; expose that extra RAM.
		vectorLength := uint64(1) << uint(h.Spec.FieldDegree)
		active := min(uint64(o.Workers), tile/width/vectorLength)
		p.CPUVectorScratchBytes = active * vectorLength * 8
		p.HostBufferBytes = max(p.HostBufferBytes, 3*tile+p.CPUVectorScratchBytes+2*65536+p.LayoutScratchBytes)
		if o.DeviceMemoryLimit != 0 || o.DeviceReserve != 0 {
			return StreamingEncodingPlan{}, fmt.Errorf("CPU streaming plan has device options")
		}
	case "cuda":
		if o.DeviceReserve == 0 || o.DeviceReserve > o.DeviceMemoryLimit {
			return StreamingEncodingPlan{}, fmt.Errorf("CUDA streaming metadata reserve/cap required")
		}
		p.PinnedHostBytes = 2 * tile
		p.HostBufferBytes += p.PinnedHostBytes
		p.DeviceBufferBytes, p.DeviceReserve = 4*tile, o.DeviceReserve
		if p.DeviceBufferBytes > o.DeviceMemoryLimit-o.DeviceReserve {
			return StreamingEncodingPlan{}, fmt.Errorf("CUDA streaming device buffer cap exceeded")
		}
	default:
		return StreamingEncodingPlan{}, fmt.Errorf("explicit cpu/cuda streaming backend required")
	}
	if p.HostBufferBytes > o.HostBufferLimit {
		return StreamingEncodingPlan{}, fmt.Errorf("streaming host buffer cap exceeded")
	}
	lengths := [5]uint64{prefix, prefix, prefix, h.N, h.N}
	for i, n := range lengths {
		v := StreamingTransformPlan{Elements: n, Inverse: i == 2 || i == 4}
		if n > 1 {
			v.RowLength = uint64(1) << uint((bits.Len64(n)-1)/2)
			v.ColumnLength = n / v.RowLength
			v.RowVectorsPerBatch = min(tile/width/v.RowLength, v.ColumnLength)
			v.ColumnVectorsPerBatch = min(tile/width/v.ColumnLength, v.RowLength)
			v.AvailableRowWorkers = min(uint64(o.Workers), v.RowVectorsPerBatch)
			v.AvailableColumnWorkers = min(uint64(o.Workers), v.ColumnVectorsPerBatch)
		}
		p.Transforms[i] = v
	}
	return p, nil
}

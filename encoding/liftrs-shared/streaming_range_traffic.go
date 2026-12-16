package liftrs

import "fmt"

// StreamingRangeInputDemand forecasts fetched chunks, not logical field reads.
// This includes verified-chunk rounding and packed-message tail padding access.
type StreamingRangeInputDemand struct{ Code, Message StreamingRangeTraffic }

// PlanStreamingRangeInputTraffic predicts the current successful sequential input
// schedule in constant space/time, starting with cold one-chunk reader caches.
// The prefix reads the first K P coefficients and packed message in order; the
// full product reads the spectrum once. Packed padding is checked before message
// preparation. Backend, tile and private workspace cache choices do not change
// these source passes. Header construction is excluded; an already warm first
// chunk can reduce demand. Concurrent reader use,retries and failures invalidate
// this forecast. It is not a forecast of private workfile or network framing I/O.
func PlanStreamingRangeInputTraffic(plan StreamingRangePlan) (StreamingRangeInputDemand, error) {
	var out StreamingRangeInputDemand
	p, err := PlanStreamingClient(plan.Numerical.Header, plan.Numerical.Options)
	if err != nil {
		return out, err
	}
	if plan.CodeChunkBytes == 0 || plan.MessageChunkBytes == 0 {
		return out, fmt.Errorf("traffic needs positive verification chunks")
	}
	h := p.Header
	code := chunkTraffic{size: h.Bytes, chunk: plan.CodeChunkBytes}
	if err = code.read(h.POffset, 4*h.K); err != nil {
		return out, err
	}
	if err = code.read(h.SpectrumOffset, h.N*uint64(h.ExtensionBytes)); err != nil {
		return out, err
	}
	message := chunkTraffic{size: p.PackedInputBytes, chunk: plan.MessageChunkBytes}
	if h.K*uint64(h.Spec.FieldDegree)%8 != 0 {
		if err = message.read(message.size-1, 1); err != nil {
			return out, err
		}
	}
	if err = message.read(0, message.size); err != nil {
		return out, err
	}
	out.Code, out.Message = code.traffic, message.traffic
	return out, nil
}

// A contiguous logical span fetches consecutive whole chunks. Only its first
// chunk can hit the previous one-chunk cache; any other old cache is evicted by
// the first miss. Sum payload arithmetically, accounting for an object-tail chunk.
type chunkTraffic struct {
	size, chunk, cached uint64
	warm                bool
	traffic             StreamingRangeTraffic
}

func (r *chunkTraffic) read(offset, length uint64) error {
	if offset > r.size || length > r.size-offset {
		return fmt.Errorf("traffic span extent")
	}
	if length == 0 {
		return nil
	}
	first, last := offset/r.chunk, (offset+length-1)/r.chunk
	count := last - first + 1
	if r.warm && r.cached == first {
		count--
	}
	bytes := count * r.chunk
	if count != 0 && last == (r.size-1)/r.chunk {
		bytes -= r.chunk - ((r.size-1)%r.chunk + 1)
	}
	r.traffic.Calls += count
	r.traffic.Bytes += bytes
	r.cached, r.warm = last, true
	return nil
}

package liftrs

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
	"os"
	"time"
)

// A node has stable identity, even when its disk slot moves. Bucket links refer
// to node IDs; owners maps live slots back to nodes. Digests bind full tags.
type outputChunk struct {
	slot, next, bucket uint64
	digest             [32]byte
}

const noOutputChunk = ^uint64(0)

// fileConsumingOutput consumes only newly owned coefficients. Immutable source
// caches and inputs are never truncated. Failure leaves provisional work/output;
// the managed client's existing commit rules remain the publication boundary.
func fileConsumingOutput[Word transposeWord](p fileOutputPlan, coefficients, scratch *os.File, sink io.Writer, tag canonicalTagApply[Word], notice func(string, uint64, uint64)) (stats fileOutputStats, err error) {
	n, s, width := p.Header.N, uint(p.Header.Spec.FieldDegree), uint64(p.Header.ExtensionBytes)
	storedWidth := fileFFTOptions{Width: width, FieldBits: p.Options.FieldBits}.storedWidth()
	inputRegion, e := newFieldRegion(coefficients, 0, n*width, p.Options.FieldBits)
	if e != nil {
		return stats, e
	}
	per := p.RecordsPerBucket
	chunkBytes := min(p.Options.BucketBytes, per*8)
	records := chunkBytes / 8
	layout, err := newOutputRecordLayout(int(s), p.Options.BucketBits, p.Options.RecordPacking)
	if err != nil {
		return stats, err
	}
	diskChunkBytes := records * layout.width
	encoded := []byte(nil)
	if layout.compact {
		encoded = make([]byte, diskChunkBytes)
	}
	chunks := n / records
	nodes := make([]outputChunk, chunks)
	owners := make([]uint64, chunks)
	heads, tails := make([]uint64, p.Buckets), make([]uint64, p.Buckets)
	used, counts := make([]uint64, p.Buckets), make([]uint64, p.Buckets)
	for j := range heads {
		heads[j] = noOutputChunk
		tails[j] = noOutputChunk
	}
	buffers := make([]byte, p.Buckets*chunkBytes)
	live, created, remaining := uint64(0), uint64(0), n*storedWidth
	notify := func(phase string, done, total uint64) {
		if notice != nil {
			notice(phase, done, total)
		}
	}
	observe := func() {
		work := remaining + live*diskChunkBytes
		stats.PeakWorkBytes = max(stats.PeakWorkBytes, work)
		stats.PeakWorkAndOutputBytes = max(stats.PeakWorkAndOutputBytes, work+stats.PackedBytes)
	}
	if err = scratch.Truncate(0); err != nil {
		return stats, err
	}
	observe()
	flush := func(bucket uint64) error {
		raw := buffers[bucket*chunkBytes : (bucket+1)*chunkBytes]
		if used[bucket] != chunkBytes || created >= chunks {
			return fmt.Errorf("consuming output chunk/count")
		}
		digest := sha256.Sum256(raw) // Bind original full tags before dropping a common prefix.
		payload := raw
		if layout.compact {
			if e := layout.encode(raw, encoded, bucket); e != nil {
				return e
			}
			payload = encoded
		}
		if e := outputWrite(scratch, payload, live*diskChunkBytes, &stats); e != nil {
			return e
		}
		id := created
		created++
		nodes[id] = outputChunk{slot: live, next: noOutputChunk, digest: digest, bucket: bucket}
		owners[live] = id
		live++
		if tails[bucket] == noOutputChunk {
			heads[bucket] = id
		} else {
			nodes[tails[bucket]].next = id
		}
		tails[bucket] = id
		used[bucket] = 0
		observe()
		return nil
	}
	low := uint(bits.Len64(per) - 1)
	add := func(record uint64) error {
		key := record >> s
		if key >= n {
			return fmt.Errorf("consuming canonical key outside domain")
		}
		bucket := key >> low
		if counts[bucket] >= per {
			return fmt.Errorf("consuming canonical bucket overflow")
		}
		counts[bucket]++
		offset := bucket*chunkBytes + used[bucket]
		binary.LittleEndian.PutUint64(buffers[offset:], record)
		used[bucket] += 8
		if used[bucket] == chunkBytes {
			return flush(bucket)
		}
		return nil
	}
	began := time.Now()
	err = func() error {
		tile := min(p.Options.TagBytes/8, n)
		values, tags := make([]Word, tile), make([]uint64, tile)
		raw := make([]byte, tile*width)
		var parity uint32
		notify("canonical-consume-tags", 0, n)
		// The final zero slot is not a data coefficient. Read each other coefficient
		// once, then discard its suffix before any record chunk can grow the log.
		for end := n - 1; end > 0; {
			count := min(tile, end)
			first := end - count
			input := raw[:count*width]
			if e := outputRead(inputRegion, input, first*width, &stats); e != nil {
				return e
			}
			for j := uint64(0); j < count; j++ {
				if width == 4 {
					values[j] = Word(binary.LittleEndian.Uint32(input[j*width:]))
				} else {
					values[j] = Word(binary.LittleEndian.Uint64(input[j*width:]))
				}
			}
			native := time.Now()
			part, e := tag(values[:count], tags[:count], first)
			stats.NativeTags += time.Since(native)
			if e != nil {
				return e
			}
			parity ^= part
			if e = coefficients.Truncate(int64(first * storedWidth)); e != nil {
				return e
			}
			remaining = first * storedWidth
			observe()
			for _, record := range tags[:count] {
				if e = add(record); e != nil {
					return e
				}
			}
			end = first
			notify("canonical-consume-tags", n-1-end, n)
		}
		if uint64(parity) >= uint64(1)<<s {
			return fmt.Errorf("consuming parity outside field")
		}
		if e := add(uint64(parity)); e != nil {
			return e
		}
		for b := uint64(0); b < p.Buckets; b++ {
			if counts[b] != per || used[b] != 0 {
				return fmt.Errorf("consuming bucket underfill")
			}
		}
		if created != chunks || live != chunks {
			return fmt.Errorf("consuming chunk inventory")
		}
		notify("canonical-consume-tags", n, n)
		return nil
	}()
	stats.Tag = time.Since(began)
	if err != nil {
		return stats, err
	}
	began = time.Now()
	defer func() { stats.Pack = time.Since(began) }()
	encoded = nil // Packing stage admits two native chunk buffers, including decode staging.
	raw, moved := make([]byte, chunkBytes), make([]byte, chunkBytes)
	readChunk := func(node outputChunk) ([]byte, error) {
		payload := raw
		if layout.compact {
			payload = moved[:diskChunkBytes]
		}
		if e := outputRead(scratch, payload, node.slot*diskChunkBytes, &stats); e != nil {
			return nil, e
		}
		if layout.compact {
			if e := layout.decode(payload, raw, node.bucket); e != nil {
				return nil, e
			}
		}
		if sha256.Sum256(raw) != node.digest {
			return nil, fmt.Errorf("consuming chunk checksum")
		}
		return payload, nil
	}
	values := make([]uint32, per)
	hash := sha256.New()
	packed := packedFileSink{writer: sink, buffer: make([]byte, p.Options.ChunkBytes), stats: &stats, hash: hash, s: s}
	notify("canonical-consume-pack", 0, n)
	for bucket := uint64(0); bucket < p.Buckets; bucket++ {
		for j := range values {
			values[j] = ^uint32(0)
		}
		count := uint64(0)
		for id := heads[bucket]; id != noOutputChunk; {
			node := nodes[id]
			if node.slot >= live || owners[node.slot] != id || node.bucket != bucket {
				return stats, fmt.Errorf("consuming chunk ownership")
			}
			if _, err = readChunk(node); err != nil {
				return stats, err
			}
			for j := uint64(0); j < chunkBytes; j += 8 {
				record := binary.LittleEndian.Uint64(raw[j:])
				key := record >> s
				if key >= n || key>>low != bucket {
					return stats, fmt.Errorf("consuming bucket key")
				}
				index := key & (per - 1)
				if values[index] != ^uint32(0) {
					return stats, fmt.Errorf("consuming duplicate key")
				}
				values[index] = uint32(record & ((uint64(1) << s) - 1))
				count++
			}
			// Reclaim this slot by moving at most the tail; no holes or sparse-file
			// allocation assumptions. Moving preserves node identity and digest.
			last := live - 1
			if node.slot != last {
				owner := owners[last]
				payload, e := readChunk(nodes[owner])
				if e != nil {
					return stats, e
				}
				if err = outputWrite(scratch, payload, node.slot*diskChunkBytes, &stats); err != nil {
					return stats, err
				}
				owners[node.slot] = owner
				nodes[owner].slot = node.slot
				stats.ChunkRelocationBytes += 2 * diskChunkBytes
			}
			live--
			if err = scratch.Truncate(int64(live * diskChunkBytes)); err != nil {
				return stats, err
			}
			observe()
			id = node.next
			notify("canonical-consume-bucket-read", bucket*per+count, n)
		}
		if count != per {
			return stats, fmt.Errorf("consuming bucket missing records")
		}
		for _, value := range values {
			if value == ^uint32(0) {
				return stats, fmt.Errorf("consuming missing key")
			}
			if err = packed.value(value); err != nil {
				return stats, err
			}
		}
		// Flushing at a bucket boundary exposes the actual sink extent to the peak
		// ledger; only previously reclaimed chunks fund output growth.
		if err = packed.flush(); err != nil {
			return stats, err
		}
		observe()
		notify("canonical-consume-pack", (bucket+1)*per, n)
	}
	if packed.bits != 0 || live != 0 || stats.PackedBytes != p.PackedBytes {
		return stats, fmt.Errorf("consuming packed extent/tail")
	}
	stats.SHA256 = fmt.Sprintf("%x", hash.Sum(nil))
	return stats, nil
}

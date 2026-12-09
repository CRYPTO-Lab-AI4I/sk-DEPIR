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

// Both modes are explicit experimental storage choices, never an automatic
// slower-memory fallback. TagBytes is a bounded record tile, BucketBytes is the
// per-partition write buffer, ChunkBytes bounds packed sink writes. HostLimit
// admits this stage's payload only; backend/runtime/queues/OS cache are extra.
type fileOutputOptions struct {
	FieldBits                                    int    `json:",omitempty"` // Optional byte field view for private coefficients, never the source artifact.
	RecordPacking                                string `json:",omitempty"` // Empty/native or explicit byte suffixes; consuming output only.
	Consume                                      bool   `json:",omitempty"` // Private source/log shrink as output is produced.
	Mode                                         string
	BucketBits                                   int
	TagBytes, BucketBytes, ChunkBytes, HostLimit uint64
}
type fileOutputPlan struct {
	Header                                                                                       ScalingCodeHeader
	Options                                                                                      fileOutputOptions
	Buckets, RecordsPerBucket, RecordBytes, PackedBytes, HostPayloadBytes, ReadBytes, WriteBytes uint64
	Passes                                                                                       int
}

func newFileOutputPlan(h ScalingCodeHeader, o fileOutputOptions) (fileOutputPlan, error) {
	var p fileOutputPlan
	if !scalingCodeShape(h.Spec.FieldDegree, h.Spec.CurveDegree, h.K, h.N) {
		return p, fmt.Errorf("canonical output code shape")
	}
	width := uint64(4)
	if h.Spec.FieldDegree > 16 {
		width = 8
	}
	if uint64(h.ExtensionBytes) != width || o.BucketBits < 1 || o.BucketBits > 12 || o.BucketBits > 2*h.Spec.FieldDegree || o.TagBytes < 8 || o.TagBytes%8 != 0 || o.BucketBytes < 8 || o.BucketBytes%8 != 0 || o.ChunkBytes == 0 || o.HostLimit == 0 {
		return p, fmt.Errorf("canonical output widths/buffers/digits")
	}
	if _, err := newOutputRecordLayout(h.Spec.FieldDegree, o.BucketBits, o.RecordPacking); err != nil {
		return p, err
	}
	if !o.Consume && o.RecordPacking != "" && o.RecordPacking != "native" {
		return p, fmt.Errorf("byte records require consuming output")
	}
	if o.FieldBits != 0 && (!o.Consume || o.FieldBits != 2*h.Spec.FieldDegree) {
		return p, fmt.Errorf("field output storage requires matching consuming view")
	}
	// Shape bounds N to2^40; these byte products fit64-bit arithmetic.
	tile := min(o.TagBytes, 8*h.N)
	b := uint64(1) << uint(o.BucketBits)
	if tile > uint64(^uint(0)>>1)/4 || o.BucketBytes > uint64(^uint(0)>>1)/b || o.ChunkBytes > uint64(^uint(0)>>1) {
		return p, fmt.Errorf("canonical output host index width")
	}
	memory := max(4*tile, tile+b*o.BucketBytes+b*24)
	passes := (2*h.Spec.FieldDegree + o.BucketBits - 1) / o.BucketBits
	switch o.Mode {
	case "radix":
		memory = max(memory, tile+o.ChunkBytes)
	case "bucket":
		passes = 1
		memory = max(memory, 4*(h.N/b)+tile+o.ChunkBytes)
	default:
		return p, fmt.Errorf("explicit radix/bucket output mode required")
	}
	if o.Consume {
		chunk := min(o.BucketBytes, 8*h.N/b)
		if o.Mode != "bucket" || chunk&(chunk-1) != 0 {
			return p, fmt.Errorf("consuming output requires bucket mode and power-of-two chunks")
		}
		// 56-byte stable node (including bucket prefix) + 8-byte slot owner.
		memory = 0
		for _, bytes := range []uint64{4 * tile, b * chunk, 64 * (8 * h.N / chunk), b * 32, 4 * (h.N / b), 2 * chunk, o.ChunkBytes} {
			if bytes > o.HostLimit-memory {
				return p, fmt.Errorf("consuming output host cap")
			}
			memory += bytes
		}
	}
	if memory > o.HostLimit {
		return p, fmt.Errorf("canonical output memory cap")
	}
	recordBytes := 8 * h.N
	packed := (h.N*uint64(h.Spec.FieldDegree) + 7) / 8
	readBytes, writeBytes := width*(h.N-1)+uint64(passes+1)*recordBytes, uint64(passes+1)*recordBytes+packed
	if o.Consume {
		readBytes, writeBytes = 0, 0
	} // Relocation depends on chunk arrival order; execution counts it.
	return fileOutputPlan{h, o, b, h.N / b, recordBytes, packed, memory, readBytes, writeBytes, passes}, nil
}

// StreamingOutputStats reports canonical ordering and tightly packed output.
// NativeTags is nested in Tag; SHA256 is provisional until the enclosing client
// succeeds and commits. Calls/bytes are logical I/O, not physical disk requests.
type StreamingOutputStats struct {
	ReadBytes, WriteBytes, ReadCalls, WriteCalls, PackedBytes   uint64
	Tag, NativeTags, Partition, Pack                            time.Duration
	PeakWorkBytes, PeakWorkAndOutputBytes, ChunkRelocationBytes uint64 `json:",omitempty"`
	SHA256                                                      string
}

type fileOutputStats = StreamingOutputStats

type canonicalTagApply[Word transposeWord] func([]Word, []uint64, uint64) (uint32, error)

func outputRead(file io.ReaderAt, raw []byte, offset uint64, stats *fileOutputStats) error {
	n, err := file.ReadAt(raw, int64(offset))
	stats.ReadCalls++
	stats.ReadBytes += storedTransferBytes(file, n)
	if n != len(raw) || (err != nil && err != io.EOF) {
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		return err
	}
	return nil
}
func outputWrite(file *os.File, raw []byte, offset uint64, stats *fileOutputStats) error {
	n, err := file.WriteAt(raw, int64(offset))
	stats.WriteCalls++
	stats.WriteBytes += uint64(n)
	if n != len(raw) && err == nil {
		err = io.ErrShortWrite
	}
	return err
}

// Uniform canonical keys0..N-1 have exactly N/buckets members per selected
// digit. Known counts eliminate a histogram reread. Overflow/underfill checks
// and final exact key coverage reject malformed records; no bitmap of sizeN.
func partitionOutputRecords(source, destination *os.File, p fileOutputPlan, shift, digitBits int, stats *fileOutputStats, notice func(uint64, uint64)) error {
	n := p.Header.N
	b := uint64(1) << uint(digitBits)
	per := n / b
	s := uint(p.Header.Spec.FieldDegree)
	tile := make([]byte, min(p.Options.TagBytes, p.RecordBytes))
	buffers := make([]byte, b*p.Options.BucketBytes)
	used, written := make([]uint64, b), make([]uint64, b)
	flush := func(bucket uint64) error {
		count := used[bucket]
		if count == 0 {
			return nil
		}
		if count > per*8-written[bucket] {
			return fmt.Errorf("canonical bucket overflow")
		}
		start := bucket * p.Options.BucketBytes
		if err := outputWrite(destination, buffers[start:start+count], bucket*per*8+written[bucket], stats); err != nil {
			return err
		}
		written[bucket] += count
		used[bucket] = 0
		return nil
	}
	if notice != nil {
		notice(0, n)
	}
	for first := uint64(0); first < n; {
		count := min(uint64(len(tile))/8, n-first)
		raw := tile[:count*8]
		if err := outputRead(source, raw, first*8, stats); err != nil {
			return err
		}
		for j := uint64(0); j < count; j++ {
			tag := binary.LittleEndian.Uint64(raw[j*8:])
			key := tag >> s
			if key >= n {
				return fmt.Errorf("canonical key outside domain")
			}
			bucket := (key >> uint(shift)) & (b - 1)
			start := bucket*p.Options.BucketBytes + used[bucket]
			binary.LittleEndian.PutUint64(buffers[start:start+8], tag)
			used[bucket] += 8
			if used[bucket] == p.Options.BucketBytes {
				if err := flush(bucket); err != nil {
					return err
				}
			}
		}
		first += count
		if notice != nil && first < n {
			notice(first, n)
		}
	}
	for bucket := uint64(0); bucket < b; bucket++ {
		if err := flush(bucket); err != nil {
			return err
		}
		if written[bucket] != per*8 {
			return fmt.Errorf("canonical bucket underfill")
		}
	}
	if notice != nil {
		notice(n, n)
	}
	return nil
}

type packedFileSink struct {
	writer io.Writer
	buffer []byte
	used   int
	acc    uint64
	bits   uint
	stats  *fileOutputStats
	hash   io.Writer
	s      uint
}

func (p *packedFileSink) flush() error {
	if p.used == 0 {
		return nil
	}
	raw := p.buffer[:p.used]
	n, err := p.writer.Write(raw)
	if n < 0 || n > len(raw) {
		return fmt.Errorf("invalid packed sink write count")
	}
	p.stats.PackedBytes += uint64(n)
	p.stats.WriteBytes += uint64(n)
	p.stats.WriteCalls++
	if n > 0 {
		if _, e := p.hash.Write(raw[:n]); e != nil {
			return e
		}
	}
	if n != len(raw) && err == nil {
		err = io.ErrShortWrite
	}
	if err == nil {
		p.used = 0
	}
	return err
}
func (p *packedFileSink) value(v uint32) error {
	if uint64(v) >= uint64(1)<<p.s {
		return fmt.Errorf("canonical value outside base field")
	}
	p.acc |= uint64(v) << p.bits
	p.bits += p.s
	for p.bits >= 8 {
		p.buffer[p.used] = byte(p.acc)
		p.used++
		p.acc >>= 8
		p.bits -= 8
		if p.used == len(p.buffer) {
			if err := p.flush(); err != nil {
				return err
			}
		}
	}
	return nil
}

// fileCanonicalPacked consumes both private transform files after their last FFT.
// Tags use the existing primitive-generator mapping and coordinate-zero XOR
// parity. Sorting reuses the same two8N-byte files. Sink writes are provisional:
// failures may leave staged prefixes/private work; publish only after success.
// No full codeword/map is held in RAM. Bucket mode admits one explicit N/B
// base-value block; radix mode holds only tiles/bucket queues. Source provenance
// and exact field/generator callback agreement remain the caller's responsibility.
// Consume instead fuses tagging/partitioning and reclaims source/log chunks;
// its data-dependent relocation traffic is reported by execution, not Read/WriteBytes.
func fileCanonicalPacked[Word transposeWord](p fileOutputPlan, coefficients, scratch *os.File, sink io.Writer, tag canonicalTagApply[Word], notice func(string, uint64, uint64)) (stats fileOutputStats, err error) {
	checked, e := newFileOutputPlan(p.Header, p.Options)
	if e != nil || checked != p || coefficients == nil || scratch == nil || sink == nil || tag == nil {
		return stats, fmt.Errorf("canonical output plan/files/sink/tagger")
	}
	s := uint(p.Header.Spec.FieldDegree)
	n := p.Header.N
	width := uint64(p.Header.ExtensionBytes)
	var zero Word
	slotWidth := uint64(8)
	if _, ok := any(zero).(uint32); ok {
		slotWidth = 4
	}
	if width != slotWidth {
		return stats, fmt.Errorf("canonical coefficient slot width")
	}
	a, e := coefficients.Stat()
	if e != nil {
		return stats, e
	}
	b, e := scratch.Stat()
	if e != nil {
		return stats, e
	}
	if !a.Mode().IsRegular() || !b.Mode().IsRegular() || os.SameFile(a, b) || a.Size() != int64(n*fileFFTOptions{Width: width, FieldBits: p.Options.FieldBits}.storedWidth()) {
		return stats, fmt.Errorf("canonical private files/extent/alias")
	}
	if file, ok := sink.(*os.File); ok {
		info, e := file.Stat()
		if e != nil {
			return stats, e
		}
		if os.SameFile(a, info) || os.SameFile(b, info) {
			return stats, fmt.Errorf("canonical sink aliases workspace")
		}
	}
	if p.Options.Consume {
		return fileConsumingOutput(p, coefficients, scratch, sink, tag, notice)
	}
	notify := func(phase string, done, total uint64) {
		if notice != nil {
			notice(phase, done, total)
		}
	}
	if err = scratch.Truncate(int64(p.RecordBytes)); err != nil {
		return stats, err
	}
	tileWords := min(p.Options.TagBytes/8, n)
	// Keep this phase separate so dead tag buffers can be reclaimed before ordering.
	tagBegan := time.Now()
	err = func() error {
		values, tags := make([]Word, tileWords), make([]uint64, tileWords)
		rawInput, rawTags := make([]byte, tileWords*width), make([]byte, tileWords*8)
		var parity uint32
		notify("canonical-tags", 0, n)
		for first := uint64(0); first < n-1; {
			count := min(tileWords, n-1-first)
			input := rawInput[:count*width]
			if e := outputRead(coefficients, input, first*width, &stats); e != nil {
				return e
			}
			for j := uint64(0); j < count; j++ {
				if width == 4 {
					values[j] = Word(binary.LittleEndian.Uint32(input[j*width:]))
				} else {
					values[j] = Word(binary.LittleEndian.Uint64(input[j*width:]))
				}
			}
			nativeBegan := time.Now()
			part, e := tag(values[:count], tags[:count], first)
			stats.NativeTags += time.Since(nativeBegan)
			if e != nil {
				return e
			}
			parity ^= part
			for j, v := range tags[:count] {
				binary.LittleEndian.PutUint64(rawTags[uint64(j)*8:], v)
			}
			if e = outputWrite(scratch, rawTags[:count*8], first*8, &stats); e != nil {
				return e
			}
			first += count
			notify("canonical-tags", first, n)
		}
		binary.LittleEndian.PutUint64(rawTags[:8], uint64(parity))
		if e := outputWrite(scratch, rawTags[:8], (n-1)*8, &stats); e != nil {
			return e
		}
		notify("canonical-tags", n, n)
		return nil
	}()
	stats.Tag = time.Since(tagBegan)
	if err != nil {
		return stats, err
	}
	if err = coefficients.Truncate(int64(p.RecordBytes)); err != nil {
		return stats, err
	}
	source, destination := scratch, coefficients
	for pass := 0; pass < p.Passes; pass++ {
		shift := pass * p.Options.BucketBits
		digit := min(p.Options.BucketBits, 2*int(s)-shift)
		if p.Options.Mode == "bucket" {
			shift = 2*int(s) - p.Options.BucketBits
			digit = p.Options.BucketBits
		}
		phase := fmt.Sprintf("canonical-%s-partition-%d", p.Options.Mode, pass)
		began := time.Now()
		err = partitionOutputRecords(source, destination, p, shift, digit, &stats, func(done, total uint64) { notify(phase, done, total) })
		stats.Partition += time.Since(began)
		if err != nil {
			return stats, err
		}
		source, destination = destination, source
	}
	packBegan := time.Now()
	defer func() { stats.Pack = time.Since(packBegan) }()
	hash := sha256.New()
	packed := packedFileSink{writer: sink, buffer: make([]byte, p.Options.ChunkBytes), stats: &stats, hash: hash, s: s}
	raw := make([]byte, min(p.Options.TagBytes, p.RecordBytes))
	notify("canonical-pack", 0, n)
	if p.Options.Mode == "radix" {
		for first := uint64(0); first < n; {
			count := min(uint64(len(raw))/8, n-first)
			data := raw[:count*8]
			if err = outputRead(source, data, first*8, &stats); err != nil {
				return stats, err
			}
			for j := uint64(0); j < count; j++ {
				record := binary.LittleEndian.Uint64(data[j*8:])
				if record>>s != first+j {
					return stats, fmt.Errorf("canonical duplicate/missing/out-of-order key")
				}
				if err = packed.value(uint32(record & ((uint64(1) << s) - 1))); err != nil {
					return stats, err
				}
			}
			first += count
			notify("canonical-pack", first, n)
		}
	} else {
		values := make([]uint32, p.RecordsPerBucket)
		lowBits := uint(bits.Len64(p.RecordsPerBucket) - 1)
		for bucket := uint64(0); bucket < p.Buckets; bucket++ {
			for j := range values {
				values[j] = ^uint32(0)
			}
			for first := uint64(0); first < p.RecordsPerBucket; {
				count := min(uint64(len(raw))/8, p.RecordsPerBucket-first)
				data := raw[:count*8]
				if err = outputRead(source, data, (bucket*p.RecordsPerBucket+first)*8, &stats); err != nil {
					return stats, err
				}
				for j := uint64(0); j < count; j++ {
					record := binary.LittleEndian.Uint64(data[j*8:])
					key := record >> s
					if key >= n || key>>lowBits != bucket {
						return stats, fmt.Errorf("canonical bucket key")
					}
					index := key & (p.RecordsPerBucket - 1)
					if values[index] != ^uint32(0) {
						return stats, fmt.Errorf("canonical duplicate key")
					}
					values[index] = uint32(record & ((uint64(1) << s) - 1))
				}
				first += count
				notify("canonical-bucket-read", bucket*p.RecordsPerBucket+first, n)
			}
			for first := uint64(0); first < p.RecordsPerBucket; {
				count := min(uint64(len(raw))/8, p.RecordsPerBucket-first)
				for _, v := range values[first : first+count] {
					if v == ^uint32(0) {
						return stats, fmt.Errorf("canonical missing key")
					}
					if err = packed.value(v); err != nil {
						return stats, err
					}
				}
				first += count
				notify("canonical-pack", bucket*p.RecordsPerBucket+first, n)
			}
		}
	}
	if packed.bits != 0 {
		return stats, fmt.Errorf("unexpected canonical packed tail")
	}
	if err = packed.flush(); err != nil {
		return stats, err
	}
	if stats.PackedBytes != p.PackedBytes || stats.ReadBytes != p.ReadBytes || stats.WriteBytes != p.WriteBytes {
		return stats, fmt.Errorf("canonical packed/I/O extent mismatch")
	}
	stats.SHA256 = fmt.Sprintf("%x", hash.Sum(nil))
	return stats, nil
}

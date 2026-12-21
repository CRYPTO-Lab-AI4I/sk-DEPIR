package liftrs

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"sync"
	"time"
)

// nativeWorkspace retains actual arithmetic words. File offsets stay in the
// existing serialized representation; only cached values bypass that conversion.
// Typed copies need neither unsafe casts nor architecture-specific byte order.
// Preparation/promotion establish the same write-before-read invariant as the
// serialized workspace. Cached counters denote avoided serialized file bytes.
type nativeWorkspace struct {
	borrow                  bool
	file                    *os.File
	width, stored, elements uint64
	bits                    int
	words32                 []uint32
	words64                 []uint64
	flushWords              uint64
	mu                      sync.Mutex
	dirty                   bool
	stats                   ResidentIOStats
}

func newNativeWorkspace(file *os.File, physicalBytes, capacity, width uint64, fieldBits int, flushWords uint64) (*nativeWorkspace, error) {
	stored := width
	if fieldBits != 0 {
		p, err := newFieldByteLayout(fieldBits)
		if err != nil || p.native != width {
			return nil, fmt.Errorf("native workspace field width")
		}
		stored = p.stored
	}
	if file == nil || (width != 4 && width != 8) || physicalBytes == 0 || physicalBytes%stored != 0 || physicalBytes > math.MaxInt64 || capacity < width || capacity%width != 0 || capacity/width > physicalBytes/stored || capacity > uint64(^uint(0)>>1) || flushWords == 0 {
		return nil, fmt.Errorf("native workspace extent/capacity")
	}
	c := &nativeWorkspace{file: file, width: width, stored: stored, elements: physicalBytes / stored, bits: fieldBits, flushWords: flushWords}
	if width == 4 {
		c.words32 = make([]uint32, capacity/width)
	} else {
		c.words64 = make([]uint64, capacity/width)
	}
	c.stats.ResidentBytes = capacity
	return c, nil
}

func (c *nativeWorkspace) count() uint64 { return uint64(len(c.words32) + len(c.words64)) }

func (c *nativeWorkspace) contains(r fileRegion) bool {
	return r.resident == nil && r.native == c && c.file == r.file && r.fieldBits == c.bits && r.offset%c.stored == 0 && r.bytes%c.width == 0 && r.offset/c.stored <= c.elements && r.bytes/c.width <= c.elements-r.offset/c.stored
}

func (c *nativeWorkspace) access(r fileRegion, offset, size uint64) (uint64, uint64, error) {
	if !c.contains(r) || offset%c.width != 0 || size%c.width != 0 || offset > r.bytes || size > r.bytes-offset {
		return 0, 0, fmt.Errorf("native workspace view/alignment")
	}
	start := r.offset/c.stored + offset/c.width
	cached := uint64(0)
	if start < c.count() {
		cached = min(size/c.width, c.count()-start)
	}
	return start, cached, nil
}

func (c *nativeWorkspace) validBytes(data []byte) error {
	if c.bits == 0 || uint64(c.bits) == 8*c.width {
		return nil
	}
	limit := uint64(1) << uint(c.bits)
	for len(data) > 0 {
		var value uint64
		if c.width == 4 {
			value = uint64(binary.LittleEndian.Uint32(data))
		} else {
			value = binary.LittleEndian.Uint64(data)
		}
		if value >= limit {
			return fmt.Errorf("field value exceeds storage bits")
		}
		data = data[c.width:]
	}
	return nil
}

// Expand packed input from the end of one native-sized staging buffer. Forward
// expansion never overwrites a later unread slot: its gap closes only at the end.
// This uses the existing checked codec and needs no second conversion buffer.
func (c *nativeWorkspace) readBackingNative(native []byte, first uint64) error {
	if len(native) == 0 {
		return nil
	}
	storedBytes := uint64(len(native)) / c.width * c.stored
	raw := native[uint64(len(native))-storedBytes:]
	if err := c.readBacking(raw, first); err != nil {
		return err
	}
	if c.bits != 0 {
		return (fieldByteLayout{bits: c.bits, native: c.width, stored: c.stored}).decode(raw, native)
	}
	return nil
}

func (c *nativeWorkspace) readBacking(raw []byte, first uint64) error {
	if len(raw) == 0 {
		return nil
	}
	n, err := c.file.ReadAt(raw, int64(first*c.stored))
	c.mu.Lock()
	c.stats.ReadCalls++
	c.stats.ReadBytes += uint64(n)
	c.mu.Unlock()
	if n != len(raw) || (err != nil && err != io.EOF) {
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		return err
	}
	return nil
}

// Pack into the beginning of a native-sized staging buffer. Forward compaction
// cannot overwrite a future input word. The caller owns staging, not its source.
func (c *nativeWorkspace) packed(staging []byte) ([]byte, error) {
	if c.bits == 0 {
		return staging, nil
	}
	raw := staging[:uint64(len(staging))/c.width*c.stored]
	err := (fieldByteLayout{bits: c.bits, native: c.width, stored: c.stored}).encode(staging, raw)
	return raw, err
}

func (c *nativeWorkspace) writeBacking(raw []byte, first uint64) error {
	if len(raw) == 0 {
		return nil
	}
	n, err := c.file.WriteAt(raw, int64(first*c.stored))
	c.mu.Lock()
	c.stats.WriteCalls++
	c.stats.WriteBytes += uint64(n)
	c.mu.Unlock()
	if n != len(raw) && err == nil {
		err = io.ErrShortWrite
	}
	return err
}

func nativeWordWidth[Word transposeWord]() uint64 {
	if uint64(^Word(0)) == math.MaxUint32 {
		return 4
	}
	return 8
}

func readNativeWords[Word transposeWord](r fileRegion, offset uint64, words []Word, staging []byte, codec *fieldWordCodec) (int, error) {
	c := r.native
	if c.width != nativeWordWidth[Word]() {
		return 0, fmt.Errorf("native word width")
	}
	size := uint64(len(words)) * c.width
	start, cached, err := c.access(r, offset, size)
	if err != nil {
		return 0, err
	}
	if uint64(len(staging)) < size {
		return 0, fmt.Errorf("native workspace read staging")
	}
	// Read/validate the uncached suffix before touching cached destination words.
	// Padding/short-read errors therefore preserve the word adapter's contract.
	if wide, ok := any(words[cached:]).([]uint64); ok && c.stored == 5 && c.bits != 0 {
		raw := staging[:uint64(len(wide))*5]
		if err = c.readBacking(raw, start+cached); err != nil {
			return 0, err
		}
		decode := decodeField40Go
		if codec != nil && codec.Decode != nil {
			decode = codec.Decode
		}
		if err = decode(wide, raw, c.bits); err != nil {
			return 0, err
		}
	} else {
		raw := staging[:size-cached*c.width]
		if err = c.readBackingNative(raw, start+cached); err != nil {
			return 0, err
		}
		decodeFileWords(words[cached:], raw, streamingLittleEndian)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if cached == 0 {
		return int(size), nil
	}
	switch dst := any(words[:cached]).(type) {
	case []uint32:
		if c.width != 4 {
			return 0, fmt.Errorf("native word width")
		}
		copy(dst, c.words32[start:start+cached])
	case []uint64:
		if c.width != 8 {
			return 0, fmt.Errorf("native word width")
		}
		copy(dst, c.words64[start:start+cached])
	default:
		return 0, fmt.Errorf("native word type")
	}
	c.stats.CachedReadBytes += cached * c.stored
	return int(size), nil
}

// The ordinary endian helper can return a view of caller words. Copy into the
// admitted staging buffer before in-place packing so source values stay intact.
func stagedNativeWords[Word transposeWord](words []Word, staging []byte) []byte {
	raw := staging[:uint64(len(words))*nativeWordWidth[Word]()]
	copy(raw, encodeFileWords(words, raw, streamingLittleEndian))
	return raw
}

// Reuse the checked five-byte word codec for uncached wide values and final
// flush; narrow/native views use the same staged byte codec as ordinary storage.
func packNativeWords[Word transposeWord](c *nativeWorkspace, words []Word, staging []byte, codec *fieldWordCodec) ([]byte, error) {
	if wide, ok := any(words).([]uint64); ok && c.stored == 5 && c.bits != 0 {
		raw := staging[:uint64(len(wide))*5]
		encode := encodeField40Go
		if codec != nil && codec.Encode != nil {
			encode = codec.Encode
		}
		return raw, encode(raw, wide, c.bits)
	}
	return c.packed(stagedNativeWords(words, staging))
}

func writeNativeWords[Word transposeWord](r fileRegion, offset uint64, words []Word, staging []byte, codec *fieldWordCodec) (int, error) {
	c := r.native
	if c.width != nativeWordWidth[Word]() {
		return 0, fmt.Errorf("native word width")
	}
	size := uint64(len(words)) * c.width
	start, cached, err := c.access(r, offset, size)
	if err != nil {
		return 0, err
	}
	if uint64(len(staging)) < size {
		return 0, fmt.Errorf("native workspace write staging")
	}
	if err = validateNativeWords(c, words); err != nil {
		return 0, err
	}
	raw, err := packNativeWords(c, words[cached:], staging[:size-cached*c.width], codec)
	if err != nil {
		return 0, err
	}
	if err = c.writeBacking(raw, start+cached); err != nil {
		return 0, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if cached == 0 {
		return int(size), nil
	}
	switch src := any(words[:cached]).(type) {
	case []uint32:
		if c.width != 4 {
			return 0, fmt.Errorf("native word width")
		}
		copy(c.words32[start:start+cached], src)
	case []uint64:
		if c.width != 8 {
			return 0, fmt.Errorf("native word width")
		}
		copy(c.words64[start:start+cached], src)
	default:
		return 0, fmt.Errorf("native word type")
	}
	c.dirty = c.dirty || cached != 0
	c.stats.CachedWriteBytes += cached * c.stored
	return int(size), nil
}

// Byte-oriented transpose views use checked native little-endian values. Most
// arithmetic uses the typed word methods above and avoids these conversion loops.
func (c *nativeWorkspace) readBytes(r fileRegion, dst []byte, offset uint64) (int, error) {
	start, cached, err := c.access(r, offset, uint64(len(dst)))
	if err != nil {
		return 0, err
	}
	if err = c.readBackingNative(dst[cached*c.width:], start+cached); err != nil {
		return 0, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if cached != 0 {
		raw := dst[:cached*c.width]
		if c.width == 4 {
			copy(raw, encodeFileWords(c.words32[start:start+cached], raw, streamingLittleEndian))
		} else {
			copy(raw, encodeFileWords(c.words64[start:start+cached], raw, streamingLittleEndian))
		}
	}
	c.stats.CachedReadBytes += cached * c.stored
	return len(dst), nil
}

func (c *nativeWorkspace) writeBytes(r fileRegion, src []byte, offset uint64) (int, error) {
	start, cached, err := c.access(r, offset, uint64(len(src)))
	if err != nil {
		return 0, err
	}
	if err = c.validBytes(src); err != nil {
		return 0, err
	}
	// Byte adapters cannot borrow caller memory for compaction. One suffix tile
	// fits the existing conversion allowance; fully cached writes allocate nothing.
	raw := append([]byte(nil), src[cached*c.width:]...)
	raw, err = c.packed(raw)
	if err != nil {
		return 0, err
	}
	if err = c.writeBacking(raw, start+cached); err != nil {
		return 0, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if cached != 0 {
		raw := src[:cached*c.width]
		if c.width == 4 {
			decodeFileWords(c.words32[start:start+cached], raw, streamingLittleEndian)
		} else {
			decodeFileWords(c.words64[start:start+cached], raw, streamingLittleEndian)
		}
	}
	c.dirty = c.dirty || cached != 0
	c.stats.CachedWriteBytes += cached * c.stored
	return len(src), nil
}

// finish reuses the full executor's explicitly selected host codec. Decode-only
// policies keep Go encoding through packNativeWords; narrow/native fields keep
// their existing conversion. Callbacks and owner must remain live through flush.
func (c *nativeWorkspace) finish(codec *fieldWordCodec, notice func(string, uint64, uint64)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.dirty {
		return nil
	}
	began := time.Now()
	defer func() { c.stats.Flush += time.Since(began) }()
	n := c.count()
	staging := make([]byte, min(n, c.flushWords)*c.width)
	if notice != nil {
		notice("native-workspace-flush", 0, n)
	}
	for first := uint64(0); first < n; {
		take := min(c.flushWords, n-first)
		var raw []byte
		var err error
		if c.width == 4 {
			raw, err = packNativeWords(c, c.words32[first:first+take], staging, codec)
		} else {
			raw, err = packNativeWords(c, c.words64[first:first+take], staging, codec)
		}
		if err != nil {
			return err
		}
		written, err := c.file.WriteAt(raw, int64(first*c.stored))
		c.stats.WriteCalls++
		c.stats.WriteBytes += uint64(written)
		c.stats.FlushBytes += uint64(written)
		if written != len(raw) && err == nil {
			err = io.ErrShortWrite
		}
		if err != nil {
			return err
		}
		first += take
		if notice != nil {
			notice("native-workspace-flush", first, n)
		}
	}
	c.dirty = false
	return nil
}

func (c *nativeWorkspace) snapshot() ResidentIOStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stats
}

// Validate before file/cache mutation; also checks trusted kernel output on the
// borrowed path. On numerical failure private data is diagnostic, never published.
func validateNativeWords[Word transposeWord](c *nativeWorkspace, words []Word) error {
	if c.bits != 0 && uint64(c.bits) < 8*c.width {
		limit := uint64(1) << uint(c.bits)
		for _, value := range words {
			if uint64(value) >= limit {
				return fmt.Errorf("field value exceeds storage bits")
			}
		}
	}
	return nil
}

// update borrows only a whole cached tile for one synchronous callback. The
// callback may mutate this slice but must not retain it or reenter its store.
// Keep the owner locked until native/GPU work has completed; read-ahead cannot
// observe a half-updated cache. Fallback retains the normal checked read/write.
// Failed callbacks may leave diagnostic partial values, so mark dirty first.
func (s *fileWordStore[Word]) update(offset uint64, staging []Word, apply func([]Word) error) error {
	if apply == nil {
		return fmt.Errorf("word update callback")
	}
	region, ok := s.file.(fileRegion)
	if ok && region.native != nil && region.native.borrow {
		c := region.native
		if c.width != s.width || c.width != nativeWordWidth[Word]() || offset > math.MaxInt64/s.width || uint64(len(staging)) > uint64(len(s.raw))/s.width {
			return fmt.Errorf("borrowed word update extent/width")
		}
		size := uint64(len(staging)) * s.width
		start, cached, err := c.access(region, offset*s.width, size)
		if err != nil {
			return err
		}
		if cached != 0 && cached == uint64(len(staging)) {
			c.mu.Lock()
			defer c.mu.Unlock()
			var data []Word
			if c.width == 4 {
				data = any(c.words32[start : start+cached]).([]Word)
			} else {
				data = any(c.words64[start : start+cached]).([]Word)
			}
			c.dirty = true
			s.stats.ReadCalls++
			s.stats.ReadBytes += cached * c.stored
			c.stats.CachedReadBytes += cached * c.stored
			if err = apply(data); err != nil {
				return err
			}
			if err = validateNativeWords(c, data); err != nil {
				return err
			}
			s.stats.WriteCalls++
			s.stats.WriteBytes += cached * c.stored
			c.stats.CachedWriteBytes += cached * c.stored
			c.stats.BorrowedCalls++
			c.stats.BorrowedValues += cached
			return nil
		}
	}
	if err := s.Read(offset, staging); err != nil {
		return err
	}
	if err := apply(staging); err != nil {
		return err
	}
	return s.Write(offset, staging)
}

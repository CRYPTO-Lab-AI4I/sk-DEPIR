package liftrs

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"strings"
	"sync"
	"time"
)

// StreamingRangeManifest is trusted metadata for an immutable byte object. SHA256
// identifies the complete object; Chunks authenticates each fetched range. Both
// must come from the same trusted producer. A checksum is not code validity or
// protocol security. ObjectID should include an immutable version, not credentials.
type StreamingRangeManifest struct {
	ObjectID, SHA256  string
	Bytes, ChunkBytes uint64
	Chunks            []string
}

// StreamingRangeReader verifies a whole chunk before releasing its bytes. It
// retains one chunk plus copied digest metadata, never a complete object. The
// caller owns source/its transport buffers and must provide bounded ReaderAt I/O.
// Fetches serialize; no prefetch or network implementation is implied.
type StreamingRangeReader struct {
	mu                           sync.Mutex
	source                       io.ReaderAt
	objectID, digest, manifestID string
	size, chunkBytes, hostBytes  uint64
	hashes                       [][sha256.Size]byte
	buffer                       []byte
	cached                       uint64
	fetches, bytes               uint64
	fetchTime                    time.Duration
}

func rangeShape(size, chunk uint64, count int, hostLimit uint64) (uint64, error) {
	if size == 0 || size > math.MaxInt64 || chunk == 0 || chunk > math.MaxInt64 || uint64(count) != (size-1)/chunk+1 {
		return 0, fmt.Errorf("range object/chunk extent")
	}
	if uint64(count) > hostLimit/sha256.Size {
		return 0, fmt.Errorf("range digest metadata cap")
	}
	metadata := uint64(count) * sha256.Size
	capacity := min(size, chunk)
	if metadata > hostLimit || capacity > hostLimit-metadata || metadata+capacity > uint64(^uint(0)>>1) {
		return 0, fmt.Errorf("range reader buffer/metadata cap")
	}
	return metadata + capacity, nil
}

// NewStreamingRangeReader copies trusted digests within hostLimit; caller-owned
// manifest/transport memory and runtime overhead need separate headroom. It makes
// no requests until ReadAt. Header/field validation belongs to the code adapter.
func NewStreamingRangeReader(source io.ReaderAt, m StreamingRangeManifest, hostLimit uint64) (*StreamingRangeReader, error) {
	if source == nil || len(m.ObjectID) == 0 || len(m.ObjectID) > 4096 {
		return nil, fmt.Errorf("range source/version identity")
	}
	host, err := rangeShape(m.Bytes, m.ChunkBytes, len(m.Chunks), hostLimit)
	if err != nil {
		return nil, err
	}
	digest, err := expectedDigest(m.SHA256)
	if err != nil {
		return nil, err
	}
	r := &StreamingRangeReader{source: source, objectID: strings.Clone(m.ObjectID), digest: hex.EncodeToString(digest), size: m.Bytes, chunkBytes: m.ChunkBytes, hostBytes: host, cached: math.MaxUint64, hashes: make([][sha256.Size]byte, len(m.Chunks)), buffer: make([]byte, min(m.Bytes, m.ChunkBytes))}
	// Length-delimited identity binds the exact object, extent and ordered digests
	// without allocating a second serialized manifest proportional to its size.
	identity := sha256.New()
	identity.Write([]byte("sk-DEPIR/ranges/v1"))
	var scalar [8]byte
	for _, v := range []uint64{uint64(len(r.objectID)), r.size, r.chunkBytes} {
		binary.LittleEndian.PutUint64(scalar[:], v)
		identity.Write(scalar[:])
	}
	io.WriteString(identity, r.objectID)
	identity.Write(digest)
	for i, value := range m.Chunks {
		hash, e := expectedDigest(value)
		if e != nil {
			return nil, e
		}
		copy(r.hashes[i][:], hash)
		identity.Write(hash)
	}
	r.manifestID = hex.EncodeToString(identity.Sum(nil))
	return r, nil
}

// ReadAt follows ReaderAt partial-read semantics: bytes returned before an error
// are verified, but a later corrupt/short chunk can leave only a verified prefix.
func (r *StreamingRangeReader) ReadAt(out []byte, offset int64) (int, error) {
	if r == nil || offset < 0 {
		return 0, fmt.Errorf("range read offset")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	first := uint64(offset)
	if first > r.size {
		return 0, io.EOF
	}
	if len(out) == 0 {
		if first == r.size {
			return 0, io.EOF
		}
		return 0, nil
	}
	want := min(uint64(len(out)), r.size-first)
	done := uint64(0)
	for done < want {
		position := first + done
		index := position / r.chunkBytes
		head := position % r.chunkBytes
		size := min(r.chunkBytes, r.size-index*r.chunkBytes)
		if r.cached != index {
			if err := r.fetchChunk(index, size); err != nil {
				return int(done), err
			}
		}

		take := min(want-done, size-head)
		copy(out[done:done+take], r.buffer[head:head+take])
		done += take
	}
	if done != uint64(len(out)) {
		return int(done), io.EOF
	}
	return int(done), nil
}

// Called with the reader lock held. Failed fetch/hash work is timed too; no
// cached chunk becomes visible until its complete digest passes.
func (r *StreamingRangeReader) fetchChunk(index, size uint64) error {
	started := time.Now()
	defer func() { r.fetchTime += time.Since(started) }()
	r.cached = math.MaxUint64
	raw := r.buffer[:size]
	n, err := r.source.ReadAt(raw, int64(index*r.chunkBytes))
	r.fetches++
	if n < 0 || n > len(raw) {
		return fmt.Errorf("range read count")
	}
	r.bytes += uint64(n)
	if n != len(raw) {
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		return err
	}
	if err != nil && err != io.EOF {
		return err
	}
	if sha256.Sum256(raw) != r.hashes[index] {
		return fmt.Errorf("range chunk %d checksum", index)
	}
	r.cached = index
	return nil
}

// ResourceBytes reports retained payload+digest capacity, excluding fixed object
// headers, caller-owned manifests/transports and runtime/allocator headroom.
func (r *StreamingRangeReader) ResourceBytes() uint64 { return r.hostBytes }

// BuildStreamingRangeManifest scans an exact object once against a trusted full
// digest, suitable for delegated publication. It does not validate code arithmetic.
// Output manifest is trusted only through its producer/distribution channel.
// notice reports completed bytes; caller-owned reader/manifest memory is extra.
func BuildStreamingRangeManifest(source io.Reader, objectID string, size, chunk uint64, digest string, hostLimit uint64, notice func(uint64, uint64)) (StreamingRangeManifest, error) {
	var empty StreamingRangeManifest
	if source == nil || size == 0 || chunk == 0 || len(objectID) == 0 || len(objectID) > 4096 {
		return empty, fmt.Errorf("manifest source/shape/identity")
	}
	count := (size-1)/chunk + 1
	if count > uint64(^uint(0)>>1) || count > hostLimit/80 {
		return empty, fmt.Errorf("manifest metadata cap")
	}
	if _, err := rangeShape(size, chunk, int(count), hostLimit); err != nil {
		return empty, err
	}
	if min(size, chunk) > hostLimit-count*80 {
		return empty, fmt.Errorf("manifest buffer cap")
	}
	expected, err := expectedDigest(digest)
	if err != nil {
		return empty, err
	}
	m := StreamingRangeManifest{ObjectID: strings.Clone(objectID), SHA256: hex.EncodeToString(expected), Bytes: size, ChunkBytes: chunk, Chunks: make([]string, 0, count)}
	raw := make([]byte, min(size, chunk))
	hash := sha256.New()
	last := time.Now()
	if notice != nil {
		notice(0, size)
	}
	for done := uint64(0); done < size; {
		data := raw[:min(chunk, size-done)]
		if _, err = io.ReadFull(source, data); err != nil {
			return empty, err
		}
		hash.Write(data)
		value := sha256.Sum256(data)
		m.Chunks = append(m.Chunks, hex.EncodeToString(value[:]))
		done += uint64(len(data))
		if notice != nil && (done == size || time.Since(last) >= 30*time.Second) {
			notice(done, size)
			last = time.Now()
		}
	}
	var tail [1]byte
	if n, e := io.ReadFull(source, tail[:]); n != 0 || e != io.EOF {
		return empty, fmt.Errorf("manifest source trailing data or read failure: %v", e)
	}
	if hex.EncodeToString(hash.Sum(nil)) != m.SHA256 {
		return empty, fmt.Errorf("manifest whole-object checksum")
	}
	return m, nil
}

// StreamingRangeStats counts cumulative underlying ReaderAt payload requests,
// including retries/re-fetches and constructor header access. It excludes transport
// framing, transport-internal caching/buffers and physical network measurements.
type StreamingRangeStats struct {
	FetchCalls, FetchedBytes, ResidentBytes uint64
	FetchTime                               time.Duration // Underlying fetch plus chunk hash, including failed attempts; excludes cache copies.
}

// Stats snapshots this reader's lifetime counters; sources can be reused by callers.
func (r *StreamingRangeReader) Stats() StreamingRangeStats {
	r.mu.Lock()
	defer r.mu.Unlock()
	return StreamingRangeStats{FetchCalls: r.fetches, FetchedBytes: r.bytes, ResidentBytes: r.hostBytes, FetchTime: r.fetchTime}
}

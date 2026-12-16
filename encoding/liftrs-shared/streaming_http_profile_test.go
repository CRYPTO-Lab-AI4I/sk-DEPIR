package liftrs

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// A server fixture uses the same canonical single-range response as an immutable
// blob endpoint. It never interprets code data or performs protocol computation.
func serveTestRange(w http.ResponseWriter, req *http.Request, source io.ReaderAt, size uint64) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if req.Header.Get("If-Match") != "\"fixture-v1\"" {
		w.WriteHeader(http.StatusPreconditionFailed)
		return
	}
	first, last, total, err := parseHTTPContentRange("bytes " + strings.TrimPrefix(req.Header.Get("Range"), "bytes=") + fmt.Sprintf("/%d", size))
	if err != nil || total != size {
		w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		return
	}
	w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", first, last, size))
	w.Header().Set("Content-Length", fmt.Sprint(last-first+1))
	w.Header().Set("ETag", "\"fixture-v1\"")
	w.WriteHeader(http.StatusPartialContent)
	_, _ = io.Copy(w, io.NewSectionReader(source, int64(first), int64(last-first+1)))
}

func clientRangeFixture(t *testing.T, raw []byte, chunk uint64, viaHTTP bool) *StreamingRangeReader {
	t.Helper()
	local, manifest := rangeFixture(t, raw, chunk)
	if !viaHTTP {
		return local
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveTestRange(w, r, bytes.NewReader(raw), uint64(len(raw)))
	}))
	t.Cleanup(server.Close)
	source, err := NewHTTPRangeSource(context.Background(), server.Client(), server.URL, HTTPRangeOptions{Bytes: uint64(len(raw)), MaxRequestBytes: chunk, RequestTimeout: 10 * time.Second, ETag: "\"fixture-v1\""})
	if err != nil {
		t.Fatal(err)
	}
	checked, err := NewStreamingRangeReader(source, manifest, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	return checked
}

// Virtual data avoids retaining/downloading a large test artifact. The repeated
// slab and deterministic generator are fixture costs, not client working storage.
type repeatedHTTPData struct {
	slab []byte
	size uint64
}

func (r repeatedHTTPData) ReadAt(out []byte, offset int64) (int, error) {
	if offset < 0 || uint64(offset) >= r.size {
		return 0, io.EOF
	}
	take := min(uint64(len(out)), r.size-uint64(offset))
	done := uint64(0)
	for done < take {
		first := (uint64(offset) + done) % uint64(len(r.slab))
		n := min(take-done, uint64(len(r.slab))-first)
		copy(out[done:done+n], r.slab[first:first+n])
		done += n
	}
	if done != uint64(len(out)) {
		return int(done), io.EOF
	}
	return int(done), nil
}

func TestStreamingHTTPTransportProfile(t *testing.T) {
	out := os.Getenv("PIR_STREAM_OUTPUT_OUT")
	if out == "" || os.Getenv("PIR_HTTP_MICRO") != "1" {
		t.Skip("explicit bounded loopback HTTP measurement")
	}
	slab := make([]byte, 1<<20)
	for j := range slab {
		slab[j] = byte(j*31 + 11)
	}
	data := repeatedHTTPData{slab: slab, size: 64 << 20}
	var rows []map[string]any
	for _, chunk := range []uint64{64 << 10, 1 << 20, 4 << 20} {
		build := time.Now()
		hash := sha256.New()
		if _, err := io.Copy(hash, io.NewSectionReader(data, 0, int64(data.size))); err != nil {
			t.Fatal(err)
		}
		digest := hex.EncodeToString(hash.Sum(nil))
		manifest, err := BuildStreamingRangeManifest(io.NewSectionReader(data, 0, int64(data.size)), "synthetic-64MiB@v1", data.size, chunk, digest, 16<<20, nil)
		if err != nil {
			t.Fatal(err)
		}
		generation := time.Since(build).Seconds()
		raw, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(out, fmt.Sprintf("manifest-%d.json", chunk)), append(raw, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
		for _, delay := range []time.Duration{0, time.Millisecond} {
			row := measureHTTPTransport(t, data, manifest, delay)
			row["manifest_generation_seconds"] = generation
			rows = append(rows, row)
			raw, err = json.MarshalIndent(rows, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(out, "transport-cases.json"), append(raw, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func measureHTTPTransport(t *testing.T, data repeatedHTTPData, manifest StreamingRangeManifest, delay time.Duration) map[string]any {
	t.Helper()
	var requests atomic.Uint64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if delay != 0 {
			select {
			case <-time.After(delay):
			case <-r.Context().Done():
				return
			}
		}
		serveTestRange(w, r, data, data.size)
	}))
	defer server.Close()
	source, err := NewHTTPRangeSource(context.Background(), server.Client(), server.URL, HTTPRangeOptions{Bytes: data.size, MaxRequestBytes: manifest.ChunkBytes, RequestTimeout: 10 * time.Second, ETag: "\"fixture-v1\""})
	if err != nil {
		t.Fatal(err)
	}
	verified, err := NewStreamingRangeReader(source, manifest, 16<<20)
	if err != nil {
		t.Fatal(err)
	}
	buffer := make([]byte, 64<<10)
	hash := sha256.New()
	started, last := time.Now(), time.Now()
	phase := fmt.Sprintf("http-chunk-%d-delay-%d", manifest.ChunkBytes, delay.Microseconds())
	streamTileEvent(phase, "started", 0, data.size, "bytes", nil)
	for done := uint64(0); done < data.size; {
		take := min(uint64(len(buffer)), data.size-done)
		n, err := verified.ReadAt(buffer[:take], int64(done))
		if err != nil || uint64(n) != take {
			t.Fatal("HTTP payload read", n, err)
		}
		hash.Write(buffer[:take])
		done += take
		if done == data.size || time.Since(last) >= 30*time.Second {
			streamTileEvent(phase, "progress", done, data.size, "bytes", nil)
			last = time.Now()
		}
	}
	seconds := time.Since(started).Seconds()
	got := hex.EncodeToString(hash.Sum(nil))
	stats := verified.Stats()
	if got != manifest.SHA256 || stats.FetchCalls != data.size/manifest.ChunkBytes || stats.FetchedBytes != data.size || requests.Load() != stats.FetchCalls {
		t.Fatal("loopback digest/request extent", got, stats, requests.Load())
	}
	return map[string]any{"bytes": data.size, "chunk_bytes": manifest.ChunkBytes, "delay_per_request_microseconds": delay.Microseconds(), "seconds": seconds, "MiB_per_second": float64(data.size) / (1 << 20) / seconds, "SHA256": got, "source": stats, "HTTP_requests": requests.Load(), "scope": "common host loopback transport+chunk/whole hashing;not network bandwidth or encoding"}
}

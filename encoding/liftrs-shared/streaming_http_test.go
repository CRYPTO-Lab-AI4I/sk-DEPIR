package liftrs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type rangeRoundTrip func(*http.Request) (*http.Response, error)

func (f rangeRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func httpRangeFixture(t *testing.T, raw []byte, change func(*http.Response)) *HTTPRangeSource {
	t.Helper()
	client := &http.Client{Transport: rangeRoundTrip(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Accept-Encoding") != "identity" || req.Header.Get("If-Match") != "\"v1\"" {
			t.Error("required identity/version headers missing")
		}
		first, last, total, err := parseHTTPContentRange("bytes " + strings.TrimPrefix(req.Header.Get("Range"), "bytes=") + fmt.Sprintf("/%d", len(raw)))
		if err != nil || total != uint64(len(raw)) {
			t.Fatal("request range", err)
		}
		data := raw[first : last+1]
		response := &http.Response{StatusCode: 206, Header: http.Header{"Content-Range": {fmt.Sprintf("bytes %d-%d/%d", first, last, total)}, "Etag": {"\"v1\""}}, Body: io.NopCloser(bytes.NewReader(data)), ContentLength: int64(len(data)), Request: req}
		if change != nil {
			change(response)
		}
		return response, nil
	})}
	source, err := NewHTTPRangeSource(context.Background(), client, "https://example.invalid/immutable?signature=secret-signature", HTTPRangeOptions{Bytes: uint64(len(raw)), MaxRequestBytes: 7, RequestTimeout: time.Second, ETag: "\"v1\""})
	if err != nil {
		t.Fatal(err)
	}
	return source
}

func TestStreamingHTTPRanges(t *testing.T) {
	raw := []byte("verified remote ranges with an uneven tail")
	source := httpRangeFixture(t, raw, nil)
	for _, window := range [][2]int{{0, 3}, {4, 7}, {len(raw) - 2, 5}, {len(raw), 0}} {
		got := make([]byte, window[1])
		want := make([]byte, window[1])
		n, e := source.ReadAt(got, int64(window[0]))
		nn, ee := bytes.NewReader(raw).ReadAt(want, int64(window[0]))
		if n != nn || (e == nil) != (ee == nil) || !bytes.Equal(got, want) {
			t.Fatal("HTTP read semantics", window, n, e, got, want)
		}
	}
	if _, err := source.ReadAt(make([]byte, 8), 0); err == nil {
		t.Fatal("HTTP request cap")
	}
	_, manifest := rangeFixture(t, raw, 7)
	checked, err := NewStreamingRangeReader(source, manifest, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]byte, len(raw))
	if _, err = checked.ReadAt(out, 0); err != nil || !bytes.Equal(out, raw) {
		t.Fatal("verified HTTP composition", err)
	}
	corrupt := append([]byte(nil), raw...)
	corrupt[1] ^= 1
	checked, err = NewStreamingRangeReader(httpRangeFixture(t, corrupt, nil), manifest, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	out = bytes.Repeat([]byte{255}, 7)
	if n, e := checked.ReadAt(out, 0); e == nil || n != 0 || !bytes.Equal(out, bytes.Repeat([]byte{255}, 7)) {
		t.Fatal("corrupt HTTP chunk released", n, e)
	}
}

func TestStreamingHTTPFailures(t *testing.T) {
	raw := []byte("bounded response bytes")
	faults := map[string]func(*http.Response){
		"full-response":   func(r *http.Response) { r.StatusCode = 200 },
		"precondition":    func(r *http.Response) { r.StatusCode = 412 },
		"wrong-range":     func(r *http.Response) { r.Header.Set("Content-Range", "bytes 1-7/22") },
		"wrong-extent":    func(r *http.Response) { r.Header.Set("Content-Range", "bytes 0-6/999") },
		"missing-range":   func(r *http.Response) { r.Header.Del("Content-Range") },
		"duplicate-range": func(r *http.Response) { r.Header.Add("Content-Range", r.Header.Get("Content-Range")) },
		"length":          func(r *http.Response) { r.ContentLength = 6 },
		"etag":            func(r *http.Response) { r.Header.Set("ETag", "\"v2\"") },
		"duplicate-etag":  func(r *http.Response) { r.Header.Add("ETag", "\"v2\"") },
		"compressed":      func(r *http.Response) { r.Header.Set("Content-Encoding", "gzip") },
		"duplicate-encoding": func(r *http.Response) {
			r.Header.Add("Content-Encoding", "identity")
			r.Header.Add("Content-Encoding", "gzip")
		},
		"decoded": func(r *http.Response) { r.Uncompressed = true },
		"short":   func(r *http.Response) { r.Body = io.NopCloser(bytes.NewReader([]byte("short"))) },
		"trailing-chunked": func(r *http.Response) {
			r.ContentLength = -1
			r.Body = io.NopCloser(bytes.NewReader([]byte("too many bytes")))
		},
	}
	for name, change := range faults {
		t.Run(name, func(t *testing.T) {
			s := httpRangeFixture(t, raw, change)
			if _, err := s.ReadAt(make([]byte, 7), 0); err == nil {
				t.Fatal("invalid response accepted")
			}
		})
	}
	for _, etag := range []string{"*", "W/\"weak\"", "\"a\", \"b\"", "\"bad\r\n\""} {
		if _, err := NewHTTPRangeSource(context.Background(), &http.Client{}, "https://example.invalid/a", HTTPRangeOptions{Bytes: 10, MaxRequestBytes: 7, RequestTimeout: time.Second, ETag: etag}); err == nil {
			t.Fatal("invalid pinned ETag", etag)
		}
	}
}

func TestStreamingHTTPDeadlineAndRedirect(t *testing.T) {
	client := &http.Client{Transport: rangeRoundTrip(func(req *http.Request) (*http.Response, error) {
		<-req.Context().Done()
		return nil, req.Context().Err()
	})}
	s, err := NewHTTPRangeSource(context.Background(), client, "https://example.invalid/a?signature=secret-signature", HTTPRangeOptions{Bytes: 7, MaxRequestBytes: 7, RequestTimeout: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ReadAt(make([]byte, 7), 0); !errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "secret-signature") {
		t.Fatal("deadline or credential redaction", err)
	}
	calls := 0
	redirect := &http.Client{Transport: rangeRoundTrip(func(req *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"http://other.invalid/a"}}, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
	})}
	s, err = NewHTTPRangeSource(context.Background(), redirect, "https://example.invalid/a", HTTPRangeOptions{Bytes: 7, MaxRequestBytes: 7, RequestTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ReadAt(make([]byte, 7), 0); err == nil || calls != 1 {
		t.Fatal("HTTPS downgrade followed", calls, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s, err = NewHTTPRangeSource(ctx, client, "https://example.invalid/a", HTTPRangeOptions{Bytes: 7, MaxRequestBytes: 7, RequestTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ReadAt(make([]byte, 7), 0); !errors.Is(err, context.Canceled) {
		t.Fatal("parent cancellation", err)
	}
}

type rangeContextBody struct {
	ctx  context.Context
	sent bool
}

func (b *rangeContextBody) Read(out []byte) (int, error) {
	if !b.sent {
		b.sent = true
		return copy(out, []byte("payload")), nil
	}
	<-b.ctx.Done()
	return 0, b.ctx.Err()
}
func (*rangeContextBody) Close() error { return nil }

func TestStreamingHTTPBodyDeadline(t *testing.T) {
	client := &http.Client{Transport: rangeRoundTrip(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 206, Header: http.Header{"Content-Range": {"bytes 0-6/7"}}, ContentLength: -1, Body: &rangeContextBody{ctx: req.Context()}, Request: req}, nil
	})}
	source, err := NewHTTPRangeSource(context.Background(), client, "https://example.invalid/a", HTTPRangeOptions{Bytes: 7, MaxRequestBytes: 7, RequestTimeout: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if n, e := source.ReadAt(make([]byte, 7), 0); n != 7 || !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("body completion deadline", n, e)
	}
}

package liftrs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// HTTPRangeOptions bounds one synchronous GET. Bytes is trusted object size;
// MaxRequestBytes must cover the chunk size passed to StreamingRangeReader.
// ETag optionally pins a strong origin ETag with If-Match. Trusted chunk digests
// remain mandatory for content integrity; do not treat an ETag as a code hash.
type HTTPRangeOptions struct {
	Bytes, MaxRequestBytes uint64
	RequestTimeout         time.Duration
	ETag                   string
}

// HTTPRangeSource implements bounded ReaderAt over HTTP single byte ranges.
// It rejects full-object200 responses, changed ranges/extent/encoding and optional
// ETag mismatches. Compose it with StreamingRangeReader for trusted chunk checks.
// It owns no chunk buffer, prefetch/retry worker or network connection pool; caller
// owns client transport/authentication/proxy buffers and source cancellation.
type HTTPRangeSource struct {
	ctx     context.Context
	client  http.Client
	target  string
	options HTTPRangeOptions
}

// NewHTTPRangeSource performs no network I/O. target is a trusted application URL,
// usually an immutable version URL. client policies/transport are shallow-copied;
// do not mutate their shared transport concurrently. Redirects retain caller policy
// with a ten-hop bound and no HTTPS downgrade. URL credentials are not accepted;
// use client transport authentication. Signed query URLs remain supported.
func NewHTTPRangeSource(ctx context.Context, client *http.Client, target string, options HTTPRangeOptions) (*HTTPRangeSource, error) {
	if ctx == nil || client == nil || options.Bytes == 0 || options.Bytes > math.MaxInt64 || options.MaxRequestBytes == 0 || options.MaxRequestBytes > math.MaxInt64 || options.RequestTimeout <= 0 {
		return nil, fmt.Errorf("HTTP range client/extent/deadline")
	}
	parsed, err := url.Parse(target)
	if err != nil || parsed == nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" {
		return nil, fmt.Errorf("HTTP range URL must be an explicit http(s) object without userinfo or fragment")
	}
	if options.ETag != "" && !strongRangeETag(options.ETag) {
		return nil, fmt.Errorf("HTTP range requires one strong quoted ETag")
	}
	copyClient := *client
	redirect := client.CheckRedirect
	copyClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 || (req.URL.Scheme != "http" && req.URL.Scheme != "https") {
			return fmt.Errorf("HTTP range redirect limit/scheme")
		}
		if len(via) > 0 && via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
			return fmt.Errorf("HTTP range HTTPS downgrade")
		}
		if redirect != nil {
			return redirect(req, via)
		}
		return nil
	}
	return &HTTPRangeSource{ctx: ctx, client: copyClient, target: parsed.String(), options: options}, nil
}

func strongRangeETag(value string) bool {
	if len(value) < 2 || value[0] != '"' || value[len(value)-1] != '"' {
		return false
	}
	for i := 1; i < len(value)-1; i++ {
		if value[i] < 0x21 || value[i] == '"' || value[i] == 0x7f {
			return false
		}
	}
	return true
}

func parseHTTPContentRange(value string) (first, last, total uint64, err error) {
	fields := strings.Fields(value)
	if len(fields) != 2 || !strings.EqualFold(fields[0], "bytes") {
		return 0, 0, 0, fmt.Errorf("invalid HTTP byte Content-Range")
	}
	span, extent, ok := strings.Cut(fields[1], "/")
	if !ok {
		return 0, 0, 0, fmt.Errorf("invalid HTTP range extent")
	}
	start, end, ok := strings.Cut(span, "-")
	if !ok {
		return 0, 0, 0, fmt.Errorf("invalid HTTP range span")
	}
	first, err = strconv.ParseUint(start, 10, 64)
	if err != nil {
		return
	}
	last, err = strconv.ParseUint(end, 10, 64)
	if err != nil {
		return
	}
	total, err = strconv.ParseUint(extent, 10, 64)
	if err == nil && (first > last || last >= total) {
		err = fmt.Errorf("invalid HTTP range bounds")
	}
	return
}

// ReadAt can return a partial prefix on body errors; StreamingRangeReader never
// releases a failed chunk. Request/body framing is bounded by the requested range
// and one extra byte for detecting a trailing chunked body, with a total deadline.
func (s *HTTPRangeSource) ReadAt(out []byte, offset int64) (int, error) {
	if s == nil || offset < 0 {
		return 0, fmt.Errorf("HTTP range offset")
	}
	first := uint64(offset)
	if first >= s.options.Bytes {
		return 0, io.EOF
	}
	if len(out) == 0 {
		return 0, nil
	}
	want := min(uint64(len(out)), s.options.Bytes-first)
	if want > s.options.MaxRequestBytes {
		return 0, fmt.Errorf("HTTP range request exceeds admitted cap")
	}
	ctx, cancel := context.WithTimeout(s.ctx, s.options.RequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.target, nil)
	if err != nil {
		return 0, fmt.Errorf("HTTP range request construction")
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", first, first+want-1))
	req.Header.Set("Accept-Encoding", "identity")
	if s.options.ETag != "" {
		req.Header.Set("If-Match", s.options.ETag)
	}
	response, err := s.client.Do(req)
	if err != nil {
		// Client errors wrap URL strings, which may contain signed query credentials.
		var requestError *url.Error
		if errors.As(err, &requestError) {
			err = requestError.Err
		}
		return 0, fmt.Errorf("HTTP range request failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusPartialContent {
		return 0, fmt.Errorf("HTTP range status %d;206 required", response.StatusCode)
	}
	if encoding := strings.Join(response.Header.Values("Content-Encoding"), ","); response.Uncompressed || (encoding != "" && !strings.EqualFold(encoding, "identity")) {
		return 0, fmt.Errorf("HTTP range content encoding changed")
	}
	ranges := response.Header.Values("Content-Range")
	if len(ranges) != 1 {
		return 0, fmt.Errorf("one HTTP Content-Range required")
	}
	begin, end, total, err := parseHTTPContentRange(ranges[0])
	if err != nil || begin != first || end != first+want-1 || total != s.options.Bytes {
		return 0, fmt.Errorf("HTTP response range/object extent mismatch")
	}
	if response.ContentLength >= 0 && uint64(response.ContentLength) != want {
		return 0, fmt.Errorf("HTTP response payload extent mismatch")
	}
	if s.options.ETag != "" && (len(response.Header.Values("ETag")) != 1 || response.Header.Get("ETag") != s.options.ETag) {
		return 0, fmt.Errorf("HTTP range object ETag changed")
	}
	n, err := io.ReadFull(response.Body, out[:want])
	if err != nil {
		return n, fmt.Errorf("HTTP range body: %w", err)
	}
	var extra [1]byte
	if more, e := io.ReadFull(response.Body, extra[:]); more != 0 {
		return n, fmt.Errorf("HTTP range trailing body")
	} else if e != io.EOF {
		return n, fmt.Errorf("HTTP range completion: %w", e)
	}
	if n != len(out) {
		return n, io.EOF
	}
	return n, nil
}

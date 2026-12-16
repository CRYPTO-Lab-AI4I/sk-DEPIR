package liftrs

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// streamingCodeSections borrows verified read-only coefficients and spectrum.
// Implementations retain their own source integrity/immutability checks.
type streamingCodeSections interface {
	useSections(*os.File, *os.File, func(ScalingCodeHeader, io.ReaderAt, io.ReaderAt) error) error
}

// streamingCodeFile owns an immutable local cache file verified against a trusted
// digest and explicit limits. Payloads stay on disk; verification streams bounded
// buffers. Digest identity/ranges do not establish polynomial identities, trusted
// digest provenance, protocol security or TRL acceptance. It is not a downloader.
// Calls serialize against Close; the source must remain immutable for its lifetime.
type streamingCodeFile struct {
	mu       sync.Mutex
	file     *os.File
	identity os.FileInfo
	header   ScalingCodeHeader
	digest   string // Trusted digest verified at construction, retained for managed output binding.
}
type streamingVerifyReader struct {
	source      io.Reader
	done, total uint64
	last        time.Time
	notice      func(uint64, uint64)
}

func (r *streamingVerifyReader) Read(p []byte) (int, error) {
	n, err := r.source.Read(p)
	r.done += uint64(n)
	if r.notice != nil && (r.done == r.total || time.Since(r.last) >= 30*time.Second) {
		r.notice(r.done, r.total)
		r.last = time.Now()
	}
	return n, err
}

func openStreamingCode(path, digest string, limits ScalingCodeLimits, notice func(uint64, uint64)) (*streamingCodeFile, error) {
	expected, err := hex.DecodeString(digest)
	if err != nil || len(expected) != sha256.Size {
		return nil, fmt.Errorf("trusted streaming code SHA256 required")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			file.Close()
		}
	}()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("streaming code must be a regular immutable file")
	}
	header, err := ReadScalingCodeHeader(io.NewSectionReader(file, 0, info.Size()))
	if err != nil {
		return nil, err
	}
	if err = scalingCodeAdmission(header, limits, false); err != nil {
		return nil, err
	}
	if info.Size() != int64(header.Bytes) {
		return nil, fmt.Errorf("streaming code file extent")
	}
	if notice != nil {
		notice(0, header.Bytes)
	}
	reader := streamingVerifyReader{io.NewSectionReader(file, 0, info.Size()), 0, header.Bytes, time.Now(), notice}
	verified, err := VerifyScalingCode(&reader, digest, limits)
	if err != nil {
		return nil, err
	}
	after, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if verified != header || !sameCodeFile(info, after) {
		return nil, fmt.Errorf("streaming code changed during verification")
	}
	ok = true
	return &streamingCodeFile{file: file, identity: after, header: header, digest: fmt.Sprintf("%x", expected)}, nil
}

// useSections borrows exact read-only P/spectrum sections for one synchronous
// operation, rejecting work aliases and changed/closed sources first. Metadata
// identity is rechecked afterward, not a second full digest pass. Backing storage
// must stay immutable; these checks do not defend against an adversary preserving
// inode/size/mtime while modifying bytes. No result may be published after error.
func (c *streamingCodeFile) useSections(workA, workB *os.File, run func(ScalingCodeHeader, io.ReaderAt, io.ReaderAt) error) error {
	if c == nil || run == nil {
		return fmt.Errorf("streaming code owner/callback")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.file == nil {
		return fmt.Errorf("streaming code closed")
	}
	before, err := c.file.Stat()
	if err != nil {
		return err
	}
	if !sameCodeFile(c.identity, before) {
		return fmt.Errorf("streaming code changed before use")
	}
	for _, work := range []*os.File{workA, workB} {
		if work == nil {
			return fmt.Errorf("streaming code requires private work files")
		}
		info, e := work.Stat()
		if e != nil {
			return e
		}
		if os.SameFile(info, before) {
			return fmt.Errorf("streaming code aliases mutable workspace")
		}
	}
	h := c.header
	err = run(h, io.NewSectionReader(c.file, int64(h.POffset), int64(4*(h.K+1))), io.NewSectionReader(c.file, int64(h.SpectrumOffset), int64(h.N*uint64(h.ExtensionBytes))))
	after, check := c.file.Stat()
	if check == nil && !sameCodeFile(c.identity, after) {
		check = fmt.Errorf("streaming code changed during use")
	}
	return errors.Join(err, check)
}
func (c *streamingCodeFile) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.file == nil {
		return nil
	}
	err := c.file.Close()
	c.file = nil
	return err
}

// Shared with legacy CPU file/disk paths; identity checks supplement, rather
// than replace, the initial trusted checksum and immutable-storage contract.
func sameCodeFile(a, b os.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

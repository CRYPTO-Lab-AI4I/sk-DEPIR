package liftrs

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStreamingCodeFile(t *testing.T) {
	plan, raw := smallScalingCode(t)
	directory := t.TempDir()
	path := filepath.Join(directory, "code.bin")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	var done, total uint64
	code, err := openStreamingCode(path, codeDigest(raw), codeLimits(plan), func(d, n uint64) { done, total = d, n })
	if err != nil {
		t.Fatal(err)
	}
	defer code.Close()
	if done != uint64(len(raw)) || total != done {
		t.Fatal("verification progress", done, total)
	}
	a, err := os.Create(filepath.Join(directory, "a"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := os.Create(filepath.Join(directory, "b"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	called := false
	if err = code.useSections(a, b, func(h ScalingCodeHeader, p, s io.ReaderAt) error {
		called = true
		got := make([]byte, 4*(h.K+1))
		if _, e := p.ReadAt(got, 0); e != nil {
			return e
		}
		if !bytes.Equal(got, raw[h.POffset:h.SpectrumOffset]) {
			t.Fatal("P section")
		}
		got = make([]byte, h.N*uint64(h.ExtensionBytes))
		if _, e := s.ReadAt(got, 0); e != nil {
			return e
		}
		if !bytes.Equal(got, raw[h.SpectrumOffset:]) {
			t.Fatal("spectrum section")
		}
		return nil
	}); err != nil || !called {
		t.Fatal("sections", err)
	}
	sentinel := errors.New("kernel error")
	if err = code.useSections(a, b, func(ScalingCodeHeader, io.ReaderAt, io.ReaderAt) error { return sentinel }); !errors.Is(err, sentinel) {
		t.Fatal("callback error", err)
	}
	if err = code.useSections(code.file, b, func(ScalingCodeHeader, io.ReaderAt, io.ReaderAt) error { t.Fatal("alias reached callback"); return nil }); err == nil {
		t.Fatal("source/work alias")
	}
	if _, err = openStreamingCode(path, "bad", codeLimits(plan), nil); err == nil {
		t.Fatal("bad digest")
	}
	if _, err = openStreamingCode(path, codeDigest(raw), ScalingCodeLimits{1, 1}, nil); err == nil {
		t.Fatal("code caps")
	}
	wrong := append([]byte(nil), raw...)
	wrong[len(wrong)-1] ^= 1
	if err = os.WriteFile(path, wrong, 0600); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(time.Hour)
	if err = os.Chtimes(path, now, now); err != nil {
		t.Fatal(err)
	}
	if err = code.useSections(a, b, func(ScalingCodeHeader, io.ReaderAt, io.ReaderAt) error {
		t.Fatal("changed source callback")
		return nil
	}); err == nil {
		t.Fatal("source mutation")
	}
	if _, err = openStreamingCode(path, codeDigest(raw), codeLimits(plan), nil); err == nil {
		t.Fatal("wrong source digest")
	}
	// Reopen correct bytes and verify that a change during the callback is
	// rejected too, preserving an arithmetic error if both occur.
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	reopened, e := openStreamingCode(path, codeDigest(raw), codeLimits(plan), nil)
	if e != nil {
		t.Fatal(e)
	}
	e = reopened.useSections(a, b, func(ScalingCodeHeader, io.ReaderAt, io.ReaderAt) error {
		later := time.Now().Add(2 * time.Hour)
		if failure := os.Chtimes(path, later, later); failure != nil {
			return failure
		}
		return sentinel
	})
	if e == nil || !errors.Is(e, sentinel) || !strings.Contains(e.Error(), "changed during use") {
		t.Fatal("source change/operation errors lost", e)
	}
	reopened.Close()

	code.Close()
	code.Close()
	if err = code.useSections(a, b, func(ScalingCodeHeader, io.ReaderAt, io.ReaderAt) error { return nil }); err == nil {
		t.Fatal("closed code")
	}
}

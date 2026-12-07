//go:build liftrs_cpp && cgo

package liftrs

import (
	"os"
	"path/filepath"
	"testing"
)

func checkManagedClient(t *testing.T, p fileClientPlan, code *streamingCodeFile, message *packedMessageReader, a, b *os.File, backend fileClientBackend[uint32], directory, want string) {
	t.Helper()
	calls := 0
	encode := func(sink *os.File) (fileClientStats, error) {
		calls++
		return runFileClient(p, code, message, a, b, sink, backend, nil)
	}
	tight := p.Options
	tight.HostLimit = p.HostPayloadBytes + managedClientHostReserve - 1
	limited, e := newFileClientPlan(p.Header, tight)
	if e != nil {
		t.Fatal(e)
	}
	noRoom := filepath.Join(directory, "no-headroom")
	if _, e = manageClientOutput(limited, code, message, noRoom, "0000000000000000000000000000000000000000", false, encode, nil); e == nil {
		t.Fatal("managed metadata headroom not admitted")
	}
	if _, e = os.Lstat(noRoom); !os.IsNotExist(e) {
		t.Fatal("headroom failure created namespace")
	}
	session := filepath.Join(directory, "session")
	result, err := manageClientOutput(p, code, message, session, "0000000000000000000000000000000000000000", false, encode, nil)
	if err != nil || result.Recovered || result.Stats.SHA256 != want || calls != 1 {
		t.Fatal(result, err, calls)
	}
	// Refuse a fresh run over an existing namespace instead of overwriting output.
	if _, err = manageClientOutput(p, code, message, session, "0000000000000000000000000000000000000000", false, encode, nil); err == nil {
		t.Fatal("overwrote namespace")
	}
	resume := func() {
		t.Helper()
		r, e := manageClientOutput(p, code, message, session, "0000000000000000000000000000000000000000", true, nil, nil)
		if e != nil || !r.Recovered || r.Stats.SHA256 != want || calls != 1 {
			t.Fatal(r, e, calls)
		}
	}
	resume()
	// Two publication-boundary interruptions: fsynced staged file, then renamed
	// payload without final metadata. Both recover without another encoding.
	if err = os.Remove(filepath.Join(session, "commit.json")); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(filepath.Join(session, "encoded.bin"), filepath.Join(session, "encoded.partial")); err != nil {
		t.Fatal(err)
	}
	resume()
	if err = os.Remove(filepath.Join(session, "commit.json")); err != nil {
		t.Fatal(err)
	}
	resume()
	// A complete ready temporary is recoverable; a torn final-commit temporary
	// can be rebuilt after checksum validation, without touching payload bytes.
	if err = os.Remove(filepath.Join(session, "commit.json")); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(filepath.Join(session, "output-ready.json"), filepath.Join(session, "output-ready.json.partial")); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(session, "commit.json.partial"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	repaired, e := manageClientOutput(p, code, message, session, "0000000000000000000000000000000000000000", true, nil, nil)
	if e != nil || !repaired.RepairedCommitMetadata || calls != 1 {
		t.Fatal("metadata recovery", repaired, e)
	}
	if _, err = manageClientOutput(p, code, message, session, "1111111111111111111111111111111111111111", true, nil, nil); err == nil {
		t.Fatal("revision mismatch")
	}
	altered := p.Options
	altered.BackendHostReserve++
	changed, err := newFileClientPlan(p.Header, altered)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = manageClientOutput(changed, code, message, session, "0000000000000000000000000000000000000000", true, nil, nil); err == nil {
		t.Fatal("options mismatch accepted")
	}
	unlock, err := lockClientDirectory(session)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = manageClientOutput(p, code, message, session, "0000000000000000000000000000000000000000", true, nil, nil); err == nil {
		t.Fatal("concurrent owner accepted")
	}
	unlock()
	// A final filename and valid commit cannot hide corrupted output.
	output := filepath.Join(session, "encoded.bin")
	raw, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	corrupt := append([]byte(nil), raw...)
	corrupt[0] ^= 1
	if err = os.WriteFile(output, corrupt, 0600); err != nil {
		t.Fatal(err)
	}
	if r, e := manageClientOutput(p, code, message, session, "0000000000000000000000000000000000000000", true, nil, nil); e == nil || r.Path != "" {
		t.Fatal("corruption trusted", r, e)
	}
	if err = os.WriteFile(output, raw, 0600); err != nil {
		t.Fatal(err)
	}
	resume()
	// Unfinished numerical work has no checkpoint: retain it and fail clearly.
	partial := filepath.Join(directory, "unfinished")
	if err = os.Mkdir(partial, 0700); err != nil {
		t.Fatal(err)
	}
	binding, err := readClientRecord[clientSourceBinding](session, "source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = writeClientRecord(partial, "source.json", binding); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(partial, "encoded.partial"), []byte{7}, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = manageClientOutput(p, code, message, partial, "0000000000000000000000000000000000000000", true, nil, nil); err == nil {
		t.Fatal("unfinished work resumed")
	}
	retained, err := os.ReadFile(filepath.Join(partial, "encoded.partial"))
	if err != nil || len(retained) != 1 || retained[0] != 7 {
		t.Fatal("unfinished evidence lost")
	}
	// Strict metadata parsing rejects unknown fields rather than defaulting options.
	malformed := filepath.Join(directory, "malformed")
	if err = os.Mkdir(malformed, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(malformed, "source.json"), []byte(`{"Unknown":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = manageClientOutput(p, code, message, malformed, "0000000000000000000000000000000000000000", true, nil, nil); err == nil {
		t.Fatal("unknown metadata")
	}
}

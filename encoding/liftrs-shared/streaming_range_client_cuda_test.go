//go:build liftrs_cpp && liftrs_cuda && cgo

package liftrs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStreamingRangeClientIntegration(t *testing.T) { checkRangeClientIntegration(t, false) }
func TestStreamingHTTPClientIntegration(t *testing.T)  { checkRangeClientIntegration(t, true) }

func checkRangeClientIntegration(t *testing.T, httpInputs bool) {
	out, cache := os.Getenv("PIR_STREAM_OUTPUT_OUT"), os.Getenv("PIR_STREAM_OUTPUT_CACHE")
	if out == "" || cache == "" {
		t.Skip("explicit range CPU/GPU integration")
	}
	_, raw, message, want := coefficientFileFixture(t, 6)
	prefix := "ranges"
	if httpInputs {
		prefix = "http-ranges"
	}
	packedPath := filepath.Join(cache, prefix+"-message-packed.bin")
	writePackedMessageFixture(t, packedPath, message, 6)
	packed, err := os.ReadFile(packedPath)
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	for _, backend := range []string{"cpu", "cuda"} {
		for _, mode := range []string{"serialized", "native", "code-corrupt", "input-corrupt", "write-failure", "commit-failure"} {
			codeBytes := append([]byte(nil), raw...)
			inputBytes := append([]byte(nil), packed...)
			reader := clientRangeFixture(t, codeBytes, 37, httpInputs)
			input := clientRangeFixture(t, inputBytes, 17, httpInputs)
			code, err := OpenStreamingCodeRanges(reader, ScalingCodeLimits{4096, 1 << 20})
			if err != nil {
				t.Fatal(err)
			}
			expected := packedCoefficientOracle(t, code.header, want)
			dir := filepath.Join(cache, prefix+"-"+backend+"-"+mode)
			if err = os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			var work [2]*os.File
			for i := range work {
				work[i], err = os.Create(filepath.Join(dir, fmt.Sprintf("work-%d.bin", i)))
				if err != nil {
					t.Fatal(err)
				}
			}
			options := smallPublicClientOptions(backend, os.Getenv("PIR_GPU_PREPARATION_LIBRARY"))
			options.DiskMode = "reuse"
			options.FieldPacking = "byte"
			options.Output.RecordPacking = "byte"
			options.ResidentScope = "pipeline"
			options.ResidentFormat = "serialized"
			options.Prefix.ResidentBytes, options.Full.ResidentBytes = 4096, 4096
			if mode != "serialized" {
				options.ResidentFormat = "native"
				options.ResidentBorrow = true
				options.Full.ResidentBytes = code.header.N * 4
			}
			if backend == "cuda" {
				options.GPUBlocks = true
			}
			if mode == "code-corrupt" {
				codeBytes[code.header.SpectrumOffset+3] ^= 1
			}
			if mode == "input-corrupt" {
				inputBytes[0] ^= 1
			}
			upload := &rangeTestUpload{failWrite: mode == "write-failure", failCommit: mode == "commit-failure"}
			last := time.Now()
			notice := func(phase string, done, total uint64) {
				if done == 0 || done == total || time.Since(last) >= 30*time.Second {
					streamTileEvent("ranges-"+backend+"-"+mode+"-"+phase, "progress", done, total, "phase-work", nil)
					last = time.Now()
				}
			}
			result, err := EncodeStreamingRanges(code, input, work, upload, os.Getenv("PIR_STREAM_CLIENT_REVISION"), options, notice)
			for _, file := range work {
				if e := file.Close(); e != nil {
					t.Fatal(e)
				}
			}
			success := mode == "serialized" || mode == "native"
			if success {
				if err != nil || !result.Committed || upload.commits != 1 || upload.aborts != 0 || !bytes.Equal(upload.Bytes(), expected) || result.Commit.ID == "" {
					t.Fatalf("range output/commit backend=%s mode=%s err=%v committed=%t commits=%d aborts=%d bytes=%d expected=%d", backend, mode, err, result.Committed, upload.commits, upload.aborts, upload.Len(), len(expected))
				}
			} else if err == nil || result.Committed {
				t.Fatal("fault accepted", backend, mode)
			} else if mode == "commit-failure" {
				if upload.commits != 1 || upload.aborts != 0 || !bytes.Equal(upload.Bytes(), expected) {
					t.Fatal("ambiguous commit discarded", backend)
				}
			} else if upload.commits != 0 || upload.aborts != 1 {
				t.Fatal("failed attempt published/not aborted", backend, mode)
			}
			if success {
				streamTileEvent("ranges-"+backend+"-"+mode, "completed", uint64(upload.Len()), uint64(len(expected)), "packed-bytes", nil)
			} else {
				streamTileEvent("ranges-"+backend+"-"+mode, "expected-error", 0, uint64(len(expected)), "packed-bytes", map[string]any{"error": fmt.Sprint(err)})
			}

			rows = append(rows, map[string]any{"http_inputs": httpInputs, "backend": backend, "mode": mode, "result": result, "expected_success": success, "error": fmt.Sprint(err), "commits": upload.commits, "aborts": upload.aborts, "upload_bytes": upload.Len(), "code_range_fetches": reader.fetches, "code_range_bytes": reader.bytes, "message_range_fetches": input.fetches, "message_range_bytes": input.bytes})
			data, e := json.MarshalIndent(rows, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			name := "range-cases.json"
			if httpInputs {
				name = "http-cases.json"
			}
			if e = os.WriteFile(filepath.Join(out, name), append(data, '\n'), 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
}

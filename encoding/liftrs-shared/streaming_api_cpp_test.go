//go:build liftrs_cpp && cgo

package liftrs

import (
	"os"
	"path/filepath"
	"testing"
)

func checkStreamingPublicCPU(t *testing.T, reuse bool, packing ...string) {
	if !nativeStreamingAvailable() {
		t.Fatal("native build not admitted")
	}
	_, raw, message, want := coefficientFileFixture(t, 4)
	root := t.TempDir()
	codePath, inputPath := filepath.Join(root, "code"), filepath.Join(root, "message")
	if err := os.WriteFile(codePath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	writePackedMessageFixture(t, inputPath, message, 4)
	files := StreamingClientFiles{CodePath: codePath, CodeSHA256: codeDigest(raw), MessagePath: inputPath, Directory: filepath.Join(root, "session"), Revision: "0000000000000000000000000000000000000000", CodeLimits: ScalingCodeLimits{256, 1 << 20}}
	options := smallPublicClientOptions("cpu", "")
	if reuse {
		options.DiskMode = "reuse"
		if len(packing) > 0 {
			options.Output.RecordPacking = packing[0]
			if len(packing) > 1 {
				options.FieldPacking = packing[1]
			}
		}
	}
	result, err := EncodeStreamingClient(files, options, nil)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := checkFileFFTSaved(result.OutputPath, packedCoefficientOracle(t, result.Plan.Header, want))
	if err != nil || hash != result.SHA256 {
		t.Fatal(result, err)
	}
	if result.Recovered || result.BackendOwnedHostBytes == 0 || result.BackendOwnedHostBytes > options.BackendHostReserve || result.Encoding.TotalSeconds <= 0 || result.TotalSeconds < result.Encoding.TotalSeconds+result.CodeVerificationSeconds+result.BackendSetupSeconds {
		t.Fatal(result)
	}
	for _, path := range result.WorkspacePaths {
		info, e := os.Stat(path)
		expected := result.Plan.WorkspaceBytes / 2
		if reuse {
			expected = 0
		}
		if e != nil || uint64(info.Size()) != expected {
			t.Fatal("retained workspace", e)
		}
	}
	files.Resume = true
	recovered, err := EncodeStreamingClient(files, options, nil)
	if err != nil || !recovered.Recovered || recovered.SHA256 != hash || recovered.BackendSetupSeconds != 0 {
		t.Fatal(recovered, err)
	}
	// Actual metadata accounting must reject an underestimate before workfiles.
	files.Resume = false
	files.Directory = filepath.Join(root, "small-reserve")
	options.BackendHostReserve = 1
	if _, err = EncodeStreamingClient(files, options, nil); err == nil {
		t.Fatal("metadata reserve ignored")
	}
	if _, err = os.Stat(filepath.Join(files.Directory, "work-first.bin")); !os.IsNotExist(err) {
		t.Fatal("work allocated before metadata admission")
	}
}

func TestStreamingPublicCPU(t *testing.T)          { checkStreamingPublicCPU(t, false) }
func TestStreamingDiskReusePublicCPU(t *testing.T) { checkStreamingPublicCPU(t, true) }

func TestStreamingByteRecordsPublicCPU(t *testing.T) { checkStreamingPublicCPU(t, true, "byte") }

func TestStreamingByteFieldsPublicCPU(t *testing.T) { checkStreamingPublicCPU(t, true, "byte", "byte") }

//go:build liftrs_cpp && cgo

package liftrs

import (
	"bytes"
	"os"
	"testing"
)

// One tiny streamed CPU integration covers new select/report/workspace/upload
// orchestration. Kernels and GPU schedule remain the already validated path.
func TestStreamingEncodingCPU(t *testing.T) {
	for _, commitFails := range []bool{false, true} {
		r := encodingRequestFixture(t)
		r.Preview = false
		_, _, _, oracle := coefficientFileFixture(t, 4)
		want := packedCoefficientOracle(t, r.Code.header, oracle)
		upload := &rangeTestUpload{failCommit: commitFails}
		r.Upload = upload
		var reported StreamingEncodingSelection
		r.OnSelected = func(s StreamingEncodingSelection) error {
			if _, e := os.Stat(r.Directory); !os.IsNotExist(e) {
				t.Fatal("workspace before report")
			}
			reported = s
			return nil
		}
		result, e := RunStreamingEncoding(r)
		if (e != nil) != commitFails || !result.Selected || result.Encoding.Result.Committed == commitFails {
			t.Fatal("publication", commitFails, e)
		}
		if upload.commits != 1 || upload.aborts != 0 || !bytes.Equal(upload.Bytes(), want) {
			t.Fatal("output/ambiguous commit ownership")
		}
		if reported.Choice.Plan != result.Encoding.Result.Plan || reported.Choice.Estimate != result.Encoding.Selection.Estimate {
			t.Fatal("execution changed selection")
		}
		for _, path := range result.WorkPaths {
			info, e := os.Stat(path)
			if e != nil || info.Mode().Perm() != 0600 {
				t.Fatal("private retained file", path, e)
			}
		}
	}
}

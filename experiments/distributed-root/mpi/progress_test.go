//go:build liftrs_mpi && cgo

package mpi

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Compile the actual header used by MPI, not a Go copy of its predicate.
// This native policy regression needs neither MPI initialization nor a GPU.
func TestChunkProgressLogging(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "progress")
	command := exec.Command("cc", "-std=c11", "-Wall", "-Wextra", "-Werror", "-I../../../encoding/liftrs-mpi", "../../../encoding/liftrs-mpi/testdata/progress.c", "-o", binary)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("compile logging policy: %v\n%s", err, output)
	}
	if output, err := exec.Command(binary).CombinedOutput(); err != nil {
		t.Fatalf("native logging policy: %v\n%s", err, output)
	}
}

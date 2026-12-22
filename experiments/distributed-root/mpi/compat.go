//go:build liftrs_mpi && cgo

// Package mpi preserves the historical experiment import path.
// Deprecated: use encoding/liftrs-mpi. Implementation and tests live there.
package mpi

import transport "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-mpi"

// World keeps communicator identity and ownership shared with the maintained transport.
type World = transport.World

// Open retains the maintained transport's calling-thread/MPI lifetime contract.
func Open() (*World, error) { return transport.Open() }

// TransportSettings retains the diagnostic allowlist without exposing other environment values.
func TransportSettings() map[string]string { return transport.TransportSettings() }

// ProofMismatch is diagnostic equality checking,not message authentication.
func ProofMismatch(own, remote [64]byte) bool { return transport.ProofMismatch(own, remote) }

// PayloadFingerprint uses the same canonical-width diagnostic hash as the maintained API.
func PayloadFingerprint[Word uint32 | uint64](values []Word) [32]byte {
	return transport.PayloadFingerprint(values)
}

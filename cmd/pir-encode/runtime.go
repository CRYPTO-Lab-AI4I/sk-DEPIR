package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	lrs "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/encoding/liftrs-shared"
)

// Model input is bounded configuration, never executable code or a backend.
func readRuntimeModel(path string) (m lrs.StreamingRuntimeModel, err error) {
	const limit = 4 << 20
	info, err := os.Stat(path)
	if err != nil {
		return m, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return m, fmt.Errorf("runtime model must be a regular file <=4 MiB")
	}
	file, err := os.Open(path)
	if err != nil {
		return m, err
	}
	defer file.Close()
	decoder := json.NewDecoder(io.LimitReader(file, limit+1))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&m); err != nil {
		return m, err
	}
	var extra any
	if err = decoder.Decode(&extra); err != io.EOF {
		return m, fmt.Errorf("runtime model must contain exactly one JSON value")
	}
	parent, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return m, err
	}
	for j := range m.Cases {
		p := &m.Cases[j].Options.CUDAPath
		if *p != "" && !filepath.IsAbs(*p) {
			*p = filepath.Join(parent, *p)
		}
	}
	return m, nil
}

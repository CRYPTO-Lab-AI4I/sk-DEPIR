//go:build linux

package liftrs

import (
	"golang.org/x/sys/unix"
	"os"
)

func adviseHardwareFile(f *os.File) error { return unix.Fadvise(int(f.Fd()), 0, 0, unix.FADV_DONTNEED) }

//go:build linux || darwin

package liftrs

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// Kernel ownership survives as a file, but the lock itself is released on process
// exit. Unlike an exclusive-create lock, a crash cannot leave a stale owner flag.
func lockClientDirectory(directory string) (func(), error) {
	file, err := os.OpenFile(filepath.Join(directory, "owner.lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	info, e := file.Stat()
	if e != nil || !info.Mode().IsRegular() {
		file.Close()
		return nil, fmt.Errorf("client lock must be regular")
	}
	if err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, err
	}
	return func() { file.Close() }, nil
}

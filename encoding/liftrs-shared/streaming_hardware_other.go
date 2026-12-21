//go:build !linux

package liftrs

import (
	"fmt"
	"os"
)

func adviseHardwareFile(*os.File) error {
	return fmt.Errorf("cache advice is not implemented on this platform")
}

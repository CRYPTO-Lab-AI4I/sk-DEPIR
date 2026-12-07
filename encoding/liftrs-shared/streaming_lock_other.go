//go:build !linux && !darwin

package liftrs

import "fmt"

func lockClientDirectory(string) (func(), error) {
	return nil, fmt.Errorf("managed client directory locking requires Linux or macOS")
}

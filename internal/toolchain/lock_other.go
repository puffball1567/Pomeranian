//go:build !linux

package toolchain

import (
	"fmt"
	"os"
)

func lockInstall(string) (*os.File, error) {
	return nil, fmt.Errorf("compiler installation currently supports Linux x86-64")
}

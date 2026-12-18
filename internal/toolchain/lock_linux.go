package toolchain

import (
	"fmt"
	"os"
	"syscall"
)

// Lock the persistent parent directory so removing the last release does not
// change the lock identity. No lock file remains after uninstallation.
func lockInstall(bin string) (*os.File, error) {
	f, err := os.Open(bin)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("cannot lock pomec installation in %s: %w", bin, err)
	}
	return f, nil
}

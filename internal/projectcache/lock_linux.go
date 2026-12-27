package projectcache

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
	"time"
)

// Lock coordinates independent pomec processes. A crashed writer loses the
// kernel lock automatically. A waiter must reopen a retired lock file.
func (s Store) Lock(ctx context.Context, id, key string) (func(), error) {
	if s == "" || key == "" {
		return nil, fmt.Errorf("missing checked object cache or key")
	}
	path := s.objectPath(id, key) + ".lock"
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
		if err != nil {
			return nil, err
		}
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
			f.Close()
			return nil, fmt.Errorf("expected private regular object lock: %s", path)
		}
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			current, statErr := os.Lstat(path)
			if statErr == nil && os.SameFile(info, current) {
				return sync.OnceFunc(func() {
					os.Remove(path)
					f.Close()
				}), nil
			}
			f.Close()
			if statErr != nil && !os.IsNotExist(statErr) {
				return nil, statErr
			}
			continue
		}
		f.Close()
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(25 * time.Millisecond):
		}
	}
}

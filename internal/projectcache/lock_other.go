//go:build !linux

package projectcache

import (
	"context"
	"fmt"
)

func (s Store) Lock(context.Context, string, string) (func(), error) {
	return nil, fmt.Errorf("checked object locking currently requires Linux")
}

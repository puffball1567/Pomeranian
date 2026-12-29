package projectcache

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestObjectLockScopeAndCancellation(t *testing.T) {
	s := Store(t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// A previous writer can leave an unlocked file behind.
	path := s.objectPath("bridge", "O2") + ".lock"
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	release, err := s.Lock(ctx, "bridge", "O2")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	for _, pair := range [][2]string{{"bridge", "O0"}, {"main", "O2"}} {
		unlock, err := s.Lock(ctx, pair[0], pair[1])
		if err != nil {
			t.Fatal(err)
		}
		unlock()
	}
	waiting, stop := context.WithTimeout(ctx, 40*time.Millisecond)
	defer stop()
	if unlock, err := s.Lock(waiting, "bridge", "O2"); !errors.Is(err, context.DeadlineExceeded) {
		if unlock != nil {
			unlock()
		}
		t.Fatalf("expected same-key waiter to time out, got %v", err)
	}
	release()
	next, err := s.Lock(ctx, "bridge", "O2")
	if err != nil {
		t.Fatal(err)
	}
	release()
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	next()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("lock file was not retired")
	}
}

func TestConcurrentObjectPublication(t *testing.T) {
	s := Store(t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var writers atomic.Int32
	var group sync.WaitGroup
	for _, key := range []string{"O0", "O2"} {
		input := filepath.Join(t.TempDir(), "object")
		if err := os.WriteFile(input, []byte(key), 0600); err != nil {
			t.Fatal(err)
		}
		for range 8 {
			group.Add(1)
			go func() {
				defer group.Done()
				unlock, err := s.Lock(ctx, "source", key)
				if err != nil {
					t.Error(err)
					return
				}
				defer unlock()
				if _, ok := s.Load("source", key); !ok {
					writers.Add(1)
					if err := s.Save("source", key, input); err != nil {
						t.Error(err)
					}
				}
			}()
		}
	}
	group.Wait()
	if writers.Load() != 2 {
		t.Fatalf("published %d times", writers.Load())
	}
	for _, key := range []string{"O0", "O2"} {
		if b, ok := s.Load("source", key); !ok || string(b) != key {
			t.Fatalf("missing variant %s", key)
		}
	}
	if n, err := s.Clean("", true); err != nil || n != 2 {
		t.Fatal(n, err)
	}
}

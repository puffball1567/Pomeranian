package bootstrap

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"sync"
)

// compileObjects receives only sources that passed the complete frontend gate.
// Workers write separate scratch objects. Link order follows source order.
func compileObjects(ctx context.Context, o Options, root, scratch string, sources, flags []string, log io.Writer) ([]string, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	objects := make([]string, len(sources))
	queue := make(chan int, len(sources))
	for i := range sources {
		objects[i] = filepath.Join(scratch, fmt.Sprintf("unit-%d.o", i))
		queue <- i
	}
	close(queue)

	var workers sync.WaitGroup
	var output sync.Mutex
	compiled := 0
	for range min(o.Jobs, len(sources)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := range queue {
				if ctx.Err() != nil {
					return
				}
				args := append(flags[:len(flags):len(flags)], "-c", sources[i], "-o", objects[i])
				cmd := exec.CommandContext(ctx, o.CXX, args...)
				cmd.Dir = root
				data, err := cmd.CombinedOutput()
				output.Lock()
				if len(data) > 0 {
					_, _ = log.Write(data)
				}
				if err == nil {
					compiled++
					if compiled%25 == 0 || compiled == len(sources) {
						fmt.Fprintf(log, "Compiled C++ frontend: %d/%d translation units\n", compiled, len(sources))
					}
				}
				output.Unlock()
				if err != nil {
					cancel(fmt.Errorf("compile %s: %w", filepath.Base(sources[i]), err))
					return
				}
			}
		}()
	}
	workers.Wait()
	return objects, context.Cause(ctx)
}

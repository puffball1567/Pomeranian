package nativebuild

import (
	"context"
	"fmt"
	"io"
	"runtime"
	"sync"
)

type buildLog struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *buildLog) Write(data []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(data)
}

// Only verified units enter this phase. Completion order must not change
// linker inputs, and staging must outlive every compiler process.
func buildObjects(parent context.Context, o Options, units []checkedUnit, log io.Writer) ([]string, error) {
	outputs := make([]string, len(units))
	err := RunJobs(parent, o.Jobs, len(units), log, func(ctx context.Context, i, _ int, diagnostics io.Writer) error {
		path, err := o.buildObject(ctx, units[i], diagnostics)
		outputs[i] = path
		return err
	})
	return outputs, err
}

// RunJobs divides the requested concurrency between active workers. Each
// callback receives its index and its share of the budget for nested builds.
func RunJobs(parent context.Context, jobs, count int, log io.Writer, run func(context.Context, int, int, io.Writer) error) error {
	if jobs < 0 || count < 0 {
		return fmt.Errorf("negative job limit or task count")
	}
	if jobs == 0 {
		jobs = min(runtime.GOMAXPROCS(0), 4)
	}
	width := min(jobs, count)
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	indices := make(chan int)
	diagnostics := &buildLog{w: log}
	var workers sync.WaitGroup
	for worker := range width {
		budget := jobs / width
		if worker < jobs%width {
			budget++
		}
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := range indices {
				if ctx.Err() != nil {
					return
				}
				if err := run(ctx, i, budget, diagnostics); err != nil {
					cancel(err)
					return
				}
			}
		}()
	}
dispatch:
	for i := range count {
		select {
		case indices <- i:
		case <-ctx.Done():
			break dispatch
		}
	}
	close(indices)
	workers.Wait()
	return context.Cause(ctx)
}

package nativebuild

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParallelObjectGate(t *testing.T) {
	for _, mode := range []string{"parallel", "bridge-red", "compile-fails"} {
		t.Run(mode, func(t *testing.T) {
			o, calls := fixture(t)
			o.Jobs = 2
			t.Setenv("POMEC_NATIVE_CASE", mode)
			for _, name := range []string{"z.cpp", "a.cpp"} {
				file := filepath.Join(filepath.Dir(o.Output), name)
				if err := os.WriteFile(file, []byte("int example();"), 0600); err != nil {
					t.Fatal(err)
				}
				o.CPPSources = append(o.CPPSources, file)
			}
			var log bytes.Buffer
			err := Build(context.Background(), o, &log)
			got := phases(t, calls)
			noStage(t, o.Output)
			gate := []string{"frontend", "control", "check", "control", "check"}
			if mode == "bridge-red" {
				if err == nil || !slices.Equal(got, gate) {
					t.Fatal(err, got)
				}
				return
			}
			gate = append(gate, "control", "check")
			if len(got) < len(gate) || !slices.Equal(got[:len(gate)], gate) {
				t.Fatal(err, got)
			}
			if mode == "compile-fails" {
				if err == nil || !strings.Contains(err.Error(), "native compilation") || len(got) > len(gate)+o.Jobs {
					t.Fatal(err, got)
				}
			} else if err != nil || !slices.Equal(got, append(gate, "cxx", "cxx", "cxx", "cxx")) || strings.Count(log.String(), "compiling ") != 3 {
				t.Fatal(err, got, log.String())
			}
		})
	}
}

func TestNestedJobBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := make(chan struct{}, 6)
	release := make(chan struct{})
	done := make(chan error, 1)
	var log bytes.Buffer
	go func() {
		done <- RunJobs(ctx, 5, 3, &log, func(ctx context.Context, i, budget int, out io.Writer) error {
			return RunJobs(ctx, budget, 4, out, func(ctx context.Context, j, _ int, writer io.Writer) error {
				io.WriteString(writer, ".")
				select {
				case started <- struct{}{}:
				default:
				}
				select {
				case <-release:
					return nil
				case <-ctx.Done():
					return ctx.Err()
				}
			})
		})
	}()
	for range 5 {
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("workers did not overlap")
		}
	}
	close(release)
	if err := <-done; err != nil || log.Len() != 12 {
		t.Fatal(err, log.String())
	}
}

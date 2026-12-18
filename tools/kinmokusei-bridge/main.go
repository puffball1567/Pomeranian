// The development launcher binds explicit local frontend/backend checkouts.
// No dependency is downloaded and neither checkout's module files are edited.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func main() {
	frontend := flag.String("frontend-root", "", "existing Kinmokusei frontend checkout")
	root := flag.String("bridge-root", "integration/kinmokusei", "integration module directory")
	backend := flag.String("backend", "kir", "kir, go or cpp")
	entry := flag.String("entry", "result", "scalar entry function")
	executable := flag.Bool("executable", false, "emit a complete hosted Go/C++ program that prints the scalar entry result")
	library := flag.String("library", "", "public Go package/C++ namespace (no entry required)")
	header := flag.Bool("header", false, "emit the C++ library public header")
	tests := flag.Bool("test", false, "run integration tests instead of emitting source")
	run := flag.String("run", "", "integration test name filter")
	language := flag.Bool("language", false, "invoke the provisional KIR language CLI (C++ output only)")
	flag.Parse()
	if *language {
		provided := false
		flag.Visit(func(f *flag.Flag) {
			if f.Name == "backend" {
				provided = true
			}
		})
		if !provided {
			*backend = "cpp"
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := executeMode(ctx, *frontend, *root, *backend, *entry, *tests, *executable, *run, flag.Args(), *library, *header, *language); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func execute(ctx context.Context, frontend, root, backend, entry string, tests, executable bool, filter string, inputs []string) (err error) {
	return executeLibrary(ctx, frontend, root, backend, entry, tests, executable, filter, inputs, "", false)
}

func executeLibrary(ctx context.Context, frontend, root, backend, entry string, tests, executable bool, filter string, inputs []string, library string, header bool) (err error) {
	return executeMode(ctx, frontend, root, backend, entry, tests, executable, filter, inputs, library, header, false)
}

func executeMode(ctx context.Context, frontend, root, backend, entry string, tests, executable bool, filter string, inputs []string, library string, header, language bool) (err error) {
	if language && (backend == "go" || tests) {
		return fmt.Errorf("-language does not support Go output or -test; use the development bridge for legacy tests")
	}
	if library != "" && (tests || executable) || header && (library == "" || backend != "cpp") {
		return fmt.Errorf("-library cannot combine with -test/-executable; -header requires -library and -backend cpp")
	}
	if executable && (tests || backend == "kir") {
		return fmt.Errorf("-executable requires go or cpp output and cannot be combined with -test")
	}
	if frontend == "" {
		return fmt.Errorf("-frontend-root is required; no implicit checkout or network dependency")
	}
	if backend != "kir" && backend != "go" && backend != "cpp" {
		return fmt.Errorf("unsupported backend %q", backend)
	}
	if !tests && len(inputs) == 0 {
		return fmt.Errorf("at least one Kinmokusei source file is required")
	}
	frontend, err = filepath.Abs(frontend)
	if err != nil {
		return err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	project := filepath.Clean(filepath.Join(root, "../.."))
	for path, module := range map[string]string{frontend: "github.com/puffball1567/kinmokusei", root: "github.com/puffball1567/kinmokusei/kirbridge", project: "github.com/puffball1567/pomeranian"} {
		data, readErr := os.ReadFile(filepath.Join(path, "go.mod"))
		if readErr != nil {
			return readErr
		}
		if !strings.Contains("\n"+string(data), "\nmodule "+module+"\n") {
			return fmt.Errorf("unexpected module identity for %s", module)
		}
	}
	for i, path := range inputs {
		inputs[i], err = filepath.Abs(path)
		if err != nil {
			return err
		}
	}
	temp, err := os.MkdirTemp("", "kir-frontend-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	modfile := filepath.Join(temp, "bridge.mod")
	module := "module github.com/puffball1567/kinmokusei/kirbridge\n\ngo 1.23\n\nrequire (\n github.com/puffball1567/kinmokusei v0.0.0\n github.com/puffball1567/pomeranian v0.0.0\n)\n"
	module += "replace github.com/puffball1567/kinmokusei => " + strconv.Quote(filepath.ToSlash(frontend)) + "\n"
	module += "replace github.com/puffball1567/pomeranian => " + strconv.Quote(filepath.ToSlash(project)) + "\n"
	if err = os.WriteFile(modfile, []byte(module), 0600); err != nil {
		return err
	}
	env := os.Environ()
	for _, name := range []string{"GOCACHE", "GOMODCACHE", "GOWORK", "GOFLAGS", "GOPROXY", "GOSUMDB", "KIR_BRIDGE_MODFILE"} {
		var next []string
		for _, v := range env {
			if !strings.HasPrefix(v, name+"=") {
				next = append(next, v)
			}
		}
		env = next
	}
	env = append(env, "GOCACHE="+filepath.Join(temp, "cache"), "GOMODCACHE="+filepath.Join(temp, "modules"), "GOWORK=off", "GOFLAGS=", "GOPROXY=off", "GOSUMDB=off")
	env = append(env, "KIR_BRIDGE_MODFILE="+modfile)
	invoke := func(name string, args ...string) error {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = root
		cmd.Env = env
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	if tests {
		return invoke("go", "test", "-buildvcs=false", "-modfile="+modfile, "-count=1", "-v", "-run="+filter, "./...")
	}
	binary := filepath.Join(temp, "bridge")
	command := "./cmd/bridge"
	if language {
		command = "./cmd/kir"
	}
	if err = invoke("go", "build", "-buildvcs=false", "-modfile="+modfile, "-o", binary, command); err != nil {
		return err
	}
	args := []string{"-backend", backend, "-entry", entry}
	if language {
		emit := backend
		if emit == "kir" {
			emit = "ir"
		}
		if header {
			emit = "header"
		}
		args = []string{"-emit", emit, "-entry", entry}
	}
	if executable {
		args = append(args, "-executable")
	}
	if library != "" {
		args = append(args, "-library", library)
	}
	if header && !language {
		args = append(args, "-header")
	}
	args = append(args, inputs...)
	return invoke(binary, args...)
}

package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"github.com/puffball1567/pomeranian/internal/nativerun"
	"strings"
	"testing"
)

func TestCanonicalVersion(t *testing.T) {
	var out, diagnostics bytes.Buffer
	err := run([]string{"-version"}, nil, &out, &diagnostics)
	if err != nil || out.String() != "pomec "+buildinfo.Version+"\n" || diagnostics.Len() != 0 {
		t.Fatalf("version: %v, stdout=%q, stderr=%q", err, out.String(), diagnostics.String())
	}
}

func TestHelp(t *testing.T) {
	var out, diagnostics bytes.Buffer
	err := run([]string{"-h"}, strings.NewReader(""), &out, &diagnostics)
	if !errors.Is(err, flag.ErrHelp) || out.Len() != 0 || !strings.Contains(diagnostics.String(), "Usage of pomec:") {
		t.Fatalf("help: %v, stdout=%q, stderr=%q", err, out.String(), diagnostics.String())
	}
}

func TestArguments(t *testing.T) {
	for _, args := range [][]string{
		{}, {"-frontend", "missing", "-emit", "go"},
		{"-frontend", "missing", "-timeout", "0s"},
		{"-frontend", "missing", "a", "b"},
		{"-frontend", "missing", "-header"},
		{"-frontend", "missing", "-freestanding-max-call-depth", "2"},
		{"-unknown"},
	} {
		var out, diagnostics bytes.Buffer
		if err := run(args, strings.NewReader(""), &out, &diagnostics); err == nil || out.Len() != 0 {
			t.Fatalf("%v: %v %q", args, err, out.String())
		}
	}
}

func TestBuildCommandDispatch(t *testing.T) {
	var out, log bytes.Buffer
	if err := run([]string{"build", "-h"}, nil, &out, &log); !errors.Is(err, flag.ErrHelp) || out.Len() != 0 || !strings.Contains(log.String(), "Usage: pomec build") {
		t.Fatal("build help did not reach build parser", err, log.String())
	}
	if err := run([]string{"build"}, nil, &out, &log); err == nil || out.Len() != 0 {
		t.Fatal("incomplete build invocation accepted", err)
	}
}

func TestRunCommandAndExitStatus(t *testing.T) {
	var out, log bytes.Buffer
	if err := run([]string{"run", "-h"}, nil, &out, &log); !errors.Is(err, flag.ErrHelp) || out.Len() != 0 || !strings.Contains(log.String(), "Usage: pomec run") {
		t.Fatal("run dispatch", err, log.String())
	}
	for _, test := range []struct {
		err        error
		code       int
		diagnostic bool
	}{{&nativerun.ProgramExit{Code: 7}, 7, false}, {&nativerun.ProgramExit{Code: 143}, 143, false}, {fmt.Errorf("wrapped: %w", context.DeadlineExceeded), 124, true}, {context.Canceled, 130, true}, {fmt.Errorf("build failed"), 1, true}} {
		code, diagnostic := exitStatus(test.err)
		if code != test.code || diagnostic != test.diagnostic {
			t.Fatal("incorrect process status", test.err, code, diagnostic)
		}
	}
}

func TestCommandHelpAndVersionAliases(t *testing.T) {
	for _, command := range []string{"build", "run", "check", "emit", "lsp", "version"} {
		var out, log bytes.Buffer
		err := run([]string{"help", command}, nil, &out, &log)
		if err != nil && !errors.Is(err, flag.ErrHelp) || !strings.Contains(out.String(), "pomec "+command) || log.Len() != 0 {
			t.Fatal(command, err, out.String(), log.String())
		}
	}
	var out, log bytes.Buffer
	if err := run([]string{"version"}, nil, &out, &log); err != nil || out.String() != "pomec "+buildinfo.Version+"\n" || log.Len() != 0 {
		t.Fatal("version alias", err)
	}
	for _, args := range [][]string{{"help", "unknown"}, {"help", "build", "extra"}, {"version", "extra"}} {
		if err := run(args, nil, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
			t.Fatal("invalid help/version invocation accepted", args)
		}
	}
}

func TestCompilerManagementHelp(t *testing.T) {
	for _, name := range []string{"self", "versions", "use", "install", "outdated", "update", "upgrade", "uninstall"} {
		t.Run(name, func(t *testing.T) {
			var out, log bytes.Buffer
			err := run([]string{"help", name}, nil, &out, &log)
			if !errors.Is(err, flag.ErrHelp) || !strings.Contains(out.String(), "pomec "+name) || log.Len() != 0 {
				t.Fatal(err, out.String(), log.String())
			}
			if (name == "install" || name == "outdated" || name == "update" || name == "upgrade" || name == "uninstall") && strings.Contains(out.String(), "pomec self") {
				t.Fatal("package command was redirected")
			}
		})
	}
}

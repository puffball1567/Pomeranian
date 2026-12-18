package nativerun

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/kir"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Go helper processes emulate the frontend, checker, compiler and program.
// No C++ or deliberately invalid native program is compiled or executed.
func TestMain(m *testing.M) {
	if os.Getenv("POMEC_RUN_HELPER") == "1" {
		os.Exit(helper())
	}
	os.Exit(m.Run())
}

func helper() int {
	args := os.Args[1:]
	mode := os.Getenv("POMEC_RUN_CASE")
	record := func(phase string) {
		f, err := os.OpenFile(os.Getenv("POMEC_RUN_LOG"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		json.NewEncoder(f).Encode(struct {
			Phase string
			Args  []string
		}{phase, args})
	}
	if len(args) != 0 && args[0] == "background-worker" {
		record("descendant")
		time.Sleep(time.Second)
		os.WriteFile(os.Getenv("POMEC_RUN_SURVIVAL"), []byte("unexpected surviving child"), 0600)
		return 0
	}
	if len(args) != 0 && args[0] == "--source-file" {
		record("frontend")
		if mode == "frontend-fails" {
			return 1
		}
		m := kir.Module{Version: kir.Version, Name: "run", Entry: "result", Functions: []kir.Function{{Name: "result", Symbol: "result", Result: kir.TypeI64, ExportC: true, Body: []kir.Statement{{Op: "return", Value: &kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "42"}}}}}}
		json.NewEncoder(os.Stdout).Encode(m)
		return 0
	}
	if len(args) > 1 && args[0] == "--format=json" {
		control := strings.HasSuffix(args[1], "koichiro-positive.cpp")
		phase := "check"
		if control {
			phase = "control"
		}
		record(phase)
		scope := koichirogate.FileScope{File: args[1], Functions: 1, Axes: map[string]koichirogate.Axis{}}
		for _, axis := range []string{"ownership", "bounds", "initialisation"} {
			scope.Axes[axis] = koichirogate.Axis{Mode: "file", Checked: 1}
		}
		r := koichirogate.Report{Version: 1, Tool: "koichiro", Findings: []koichirogate.Finding{}, Scope: []koichirogate.FileScope{scope}, Coverage: koichirogate.Coverage{Red: new(int), UnsafeVouches: []any{}}}
		status := 0
		if control {
			for _, code := range []string{"DOUBLE_FREE", "UNVALIDATED_INDEX", "USE_OF_UNINITIALIZED", "UNUSED_MUST_USE"} {
				r.Findings = append(r.Findings, koichirogate.Finding{Code: code, Severity: "error"})
			}
			for _, symbol := range []string{"gateMinimum", "gateOrder", "gateStrictOrder", "gateMaintained", "gateRelationStart", "gateFreshMinimum", "gateNarrowMinimum", "gateWideUnsigned", "gateEqualLeft", "gateEqualRight", "gateDefaultMinimum"} {
				r.Findings = append(r.Findings, koichirogate.Finding{Code: "INVARIANT_NOT_MAINTAINED", Severity: "error", Message: "'" + symbol + "'"})
			}
			status = 1
		} else if mode == "checker-fails" {
			r.Findings = []koichirogate.Finding{{Code: "LEAK", Severity: "error"}}
		}
		json.NewEncoder(os.Stdout).Encode(r)
		return status
	}
	if len(args) != 0 && args[0] == "-std=c++20" {
		record("cxx")
		if mode == "compiler-fails" {
			return 2
		}
		for i, arg := range args {
			if arg == "-o" && i+1 < len(args) {
				self, _ := os.Executable()
				input, err := os.Open(self)
				if err != nil {
					panic(err)
				}
				defer input.Close()
				output, err := os.OpenFile(args[i+1], os.O_CREATE|os.O_WRONLY, 0700)
				if err != nil {
					panic(err)
				}
				defer output.Close()
				if _, err = io.Copy(output, input); err != nil {
					panic(err)
				}
				return 0
			}
		}
		return 3
	}
	record("program")
	if mode == "descendant" {
		self, _ := os.Executable()
		child := exec.Command(self, "background-worker")
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Run(); err != nil {
			return 1
		}
		return 0
	}
	if mode == "exit-seven" {
		return 7
	}
	if mode == "deadline" {
		time.Sleep(5 * time.Second)
	}
	input, _ := io.ReadAll(os.Stdin)
	cwd, _ := os.Getwd()
	json.NewEncoder(os.Stdout).Encode(struct {
		Args  []string
		Input string
		CWD   string
	}{args, string(input), cwd})
	os.Stderr.WriteString("program diagnostics\n")
	return 0
}

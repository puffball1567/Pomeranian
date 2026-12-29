package nativebuild

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// Tool emulation checks process ordering and publication without compiling or
// executing native code, including deliberately invalid static controls.
func TestMain(m *testing.M) {
	if os.Getenv("POMEC_NATIVE_HELPER") == "1" {
		os.Exit(helper())
	}
	os.Exit(m.Run())
}

func helper() int {
	args := os.Args[1:]
	mode := os.Getenv("POMEC_NATIVE_CASE")
	record := func(phase string) {
		f, err := os.OpenFile(os.Getenv("POMEC_NATIVE_LOG"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		json.NewEncoder(f).Encode(struct {
			Phase string
			Args  []string
		}{phase, args})
	}
	if len(args) > 0 && args[0] == "--source-file" {
		record("frontend")
		if mode == "frontend-fails" {
			return 1
		}
		m := kir.Module{Version: kir.Version, Name: "build", Entry: "result", Functions: []kir.Function{{Name: "result", Symbol: "result", Result: kir.TypeI64, ExportC: true, Body: []kir.Statement{{Op: "return", Value: &kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "42"}}}}}}
		if mode == "freestanding-atomic" {
			value := m.Functions[0].Body[0].Value
			storage := kir.Expression{Op: "variable", Type: kir.TypeI64, Name: "counter"}
			load := kir.Expression{Op: "atomic-load", Type: kir.TypeI64, Operator: "acquire", Arguments: []kir.Expression{storage}}
			m.Functions[0].Body = []kir.Statement{
				{Op: "declare", Name: storage.Name, Type: storage.Type, Value: value},
				{Op: "return", Value: &load},
			}
		}
		if mode == "freestanding-native-struct" {
			typ := kir.Type(`native-struct:Sample:[{"name":"value","type":"i64"}]`)
			storage := kir.Expression{Op: "variable", Type: typ, Name: "sample"}
			init := kir.Expression{Op: "native-struct-new", Type: typ, Fields: []string{"value"}, Arguments: []kir.Expression{*m.Functions[0].Body[0].Value}}
			read := kir.Expression{Op: "native-struct-read", Type: kir.TypeI64, Name: "value", Arguments: []kir.Expression{storage}}
			m.Functions[0].Body = []kir.Statement{
				{Op: "declare", Name: storage.Name, Type: storage.Type, Value: &init},
				{Op: "return", Value: &read},
			}
		}
		if mode == "freestanding-aggregate-cast" {
			value := m.Functions[0].Body[0].Value
			words := kir.ArrayType(4, kir.TypeU16)
			cast := kir.Expression{Op: "bit-cast", Type: words, Arguments: []kir.Expression{*value}}
			m.Functions[0].Body = []kir.Statement{
				{Op: "declare", Name: "words", Type: words, Value: &cast},
				{Op: "return", Value: value},
			}
		}
		if slices.Contains(args, "--library") {
			m.Library, m.Entry = true, ""
			m.Exports = []kir.Export{{Name: "answer", Symbol: "result"}}
			m.Functions[0].ExportSymbol = "answer"
			if mode == "cpp-only" {
				m.Functions[0].ExportC = false
				m.Functions[0].ExportSymbol = ""
			}
		}
		json.NewEncoder(os.Stdout).Encode(m)
		return 0
	}
	if len(args) > 1 && args[0] == "--format=json" {
		if strings.HasPrefix(args[1], "--compile-commands=") {
			if _, err := os.Stat(strings.TrimPrefix(args[1], "--compile-commands=")); err != nil {
				return 3
			}
			args = append(args[:1], args[2:]...)
		}
		control := strings.HasSuffix(args[1], "koichiro-positive.cpp")
		phase := "check"
		if control {
			phase = "control"
		}
		record(phase)
		r := koichirogate.Report{Version: 1, Tool: "koichiro", Findings: []koichirogate.Finding{}, Coverage: koichirogate.Coverage{Red: new(int), UnsafeVouches: []any{}}}
		scope := koichirogate.FileScope{File: args[1], Functions: 1, Axes: map[string]koichirogate.Axis{}}
		for _, axis := range []string{"ownership", "bounds", "initialisation"} {
			scope.Axes[axis] = koichirogate.Axis{Mode: "file", Checked: 1, Unchecked: []string{}}
		}
		r.Scope = []koichirogate.FileScope{scope}
		status := 0
		if control {
			for _, code := range []string{"DOUBLE_FREE", "UNVALIDATED_INDEX", "USE_OF_UNINITIALIZED", "UNUSED_MUST_USE"} {
				r.Findings = append(r.Findings, koichirogate.Finding{Code: code, Severity: "error"})
			}
			for _, symbol := range []string{"gateMinimum", "gateOrder", "gateStrictOrder", "gateMaintained", "gateRelationStart", "gateFreshMinimum", "gateNarrowMinimum", "gateWideUnsigned", "gateEqualLeft", "gateEqualRight", "gateDefaultMinimum"} {
				r.Findings = append(r.Findings, koichirogate.Finding{Code: "INVARIANT_NOT_MAINTAINED", Severity: "error", Message: "'" + symbol + "'"})
			}
			if mode == "missing-control" {
				r.Findings = r.Findings[:2]
			} else if mode == "missing-must-use-control" {
				r.Findings = append(r.Findings[:3], r.Findings[4:]...)
			} else if mode == "missing-invariant-control" {
				r.Findings = append(r.Findings[:4], r.Findings[5:]...)
			} else if mode == "missing-relational-control" {
				r.Findings = append(r.Findings[:5], r.Findings[6:]...)
			} else if mode == "missing-strict-relational-control" {
				r.Findings = append(r.Findings[:6], r.Findings[7:]...)
			} else if mode == "missing-maintenance-control" {
				r.Findings = append(r.Findings[:7], r.Findings[8:]...)
			} else if mode == "missing-relational-maintenance-control" {
				r.Findings = append(r.Findings[:8], r.Findings[9:]...)
			} else if mode == "missing-snapshot-control" {
				r.Findings = append(r.Findings[:9], r.Findings[10:]...)
			} else if mode == "missing-fixed-width-control" {
				r.Findings = append(r.Findings[:11], r.Findings[12:]...)
			} else if mode == "missing-left-equality-control" {
				r.Findings = append(r.Findings[:12], r.Findings[13:]...)
			} else if mode == "missing-right-equality-control" {
				r.Findings = append(r.Findings[:13], r.Findings[14:]...)
			} else if mode == "missing-default-contract-control" {
				r.Findings = r.Findings[:14]
			}
			status = 1
		} else {
			switch mode {
			case "missing-scope":
				r.Scope = nil
			case "disabled-axis":
				r.Scope[0].Axes["bounds"] = koichirogate.Axis{Mode: "off"}
			case "finding":
				r.Findings = []koichirogate.Finding{{Code: "LEAK", Severity: "error"}}
			case "bridge-red":
				if strings.HasSuffix(args[1], "bridge.cpp") {
					*r.Coverage.Red = 1
				}
			case "red":
				*r.Coverage.Red = 1
			case "missing-red":
				r.Coverage.Red = nil
			case "vouch":
				r.Coverage.UnsafeVouches = []any{"override"}
			case "malformed":
				os.Stdout.WriteString("{}")
				return 0
			case "checker-mutates":
				os.WriteFile(args[1], []byte("changed"), 0600)
			}
			data, _ := os.ReadFile(args[1])
			if mode != "checker-mutates" && !strings.HasPrefix(string(data), koichirogate.ImplementationOptIns) {
				return 3
			}
		}
		json.NewEncoder(os.Stdout).Encode(r)
		return status
	}
	if len(args) > 3 && args[0] == "-S" && args[2] == "-B" {
		record("configure")
		build := args[3]
		if err := os.Mkdir(build, 0700); err != nil {
			panic(err)
		}
		command := []map[string]string{{"file": filepath.Join(args[1], "library.cpp"), "directory": build, "command": "clang++ -c library.cpp"}}
		f, err := os.Create(filepath.Join(build, "compile_commands.json"))
		if err != nil {
			panic(err)
		}
		defer f.Close()
		json.NewEncoder(f).Encode(command)
		return 0
	}
	if len(args) == 4 && args[0] == "--build" && args[2] == "--parallel" {
		record("parallel-" + args[3])
		return 0
	}
	if len(args) == 2 && args[0] == "--build" {
		record("build")
		return 0
	}
	if len(args) == 4 && args[0] == "--install" && args[2] == "--prefix" {
		record("install")
		for _, name := range []string{"lib/libsample.a", "include/sample.hpp", "include/sample.h", "lib/cmake/sample/sampleConfig.cmake", "lib/cmake/sample/sampleTargets.cmake"} {
			path := filepath.Join(args[3], name)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				panic(err)
			}
			data := []byte("fixture")
			if strings.HasPrefix(name, "include/") {
				if name == "include/sample.h" && mode == "missing-header" {
					continue
				}
				var err error
				data, err = os.ReadFile(filepath.Join(filepath.Dir(args[1]), filepath.Base(name)))
				if os.IsNotExist(err) {
					continue
				}
				if err != nil {
					panic(err)
				}
				if mode == "changed-header" && name == "include/sample.h" {
					data[0] ^= 1
				}
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				panic(err)
			}
		}
		return 0
	}
	record("cxx")
	if mode == "compile-fails" {
		return 2
	}
	if mode == "deadline" {
		time.Sleep(5 * time.Second)
	}
	var output, unit string
	syntaxOnly := false
	for i, arg := range args {
		if arg == "-fsyntax-only" {
			syntaxOnly = true
		}
		if arg == "-o" && i+1 < len(args) {
			output = args[i+1]
		}
		if strings.HasSuffix(arg, "program.cpp") {
			unit = arg
		}
	}
	if mode == "parallel" && strings.HasSuffix(output, ".cpp.o") {
		os.Stderr.WriteString("compiling " + output + "\n")
		mode = "object-file"
	}
	if mode == "compiler-mutates" {
		os.WriteFile(unit, []byte("changed"), 0600)
	}
	if syntaxOnly {
		return 0
	}
	if mode != "missing-binary" {
		permission := os.FileMode(0700)
		if mode == "object-file" || mode == "nonexecutable-binary" || mode == "freestanding-atomic" || mode == "freestanding-native-struct" || mode == "freestanding-aggregate-cast" {
			permission = 0600
		}
		if err := os.WriteFile(output, artifact(mode), permission); err != nil {
			panic(err)
		}
	}
	return 0
}

func fixture(t *testing.T) (Options, string) {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("initial native-build profile")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "build with spaces")
	if err = os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "main.kirsrc")
	os.WriteFile(source, []byte("function result(): int64 { return 42; }"), 0600)
	log := filepath.Join(root, "calls.jsonl")
	t.Setenv("POMEC_NATIVE_HELPER", "1")
	t.Setenv("POMEC_NATIVE_LOG", log)
	return Options{Source: sourcecompiler.Options{Frontend: exe, SourceFile: source}, Koichiro: exe, CXX: exe, Optimize: 2, Output: filepath.Join(root, "app $(literal)")}, log
}

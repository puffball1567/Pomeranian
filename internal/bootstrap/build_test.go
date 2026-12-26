package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Child invocations emulate tools without compiling or running any native code.
func TestMain(m *testing.M) {
	if os.Getenv("POMERANIAN_BOOTSTRAP_HELPER") == "1" {
		os.Exit(helper())
	}
	os.Exit(m.Run())
}
func helper() int {
	args := os.Args[1:]
	mode := os.Getenv("POMERANIAN_BOOTSTRAP_CASE")
	record := func(s string) {
		f, err := os.OpenFile(os.Getenv("POMERANIAN_BOOTSTRAP_LOG"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		f.WriteString(s + "\n")
	}
	if len(args) > 0 && args[0] == "--format=json" {
		report := koichirogate.Report{Version: 1, Tool: "koichiro", Findings: []koichirogate.Finding{}, Scope: []koichirogate.FileScope{}, Coverage: koichirogate.Coverage{Red: new(int), UnsafeVouches: []any{}}}
		control := len(args) > 1 && strings.HasSuffix(args[1], "koichiro-positive.cpp")
		for _, name := range args[1:] {
			if name == "--" {
				break
			}
			s := koichirogate.FileScope{File: name, Functions: 1, Axes: map[string]koichirogate.Axis{}}
			for _, axis := range []string{"ownership", "bounds", "initialisation"} {
				s.Axes[axis] = koichirogate.Axis{Mode: "file", Checked: 1, Unchecked: []string{}}
			}
			report.Scope = append(report.Scope, s)
		}
		status := 0
		if control {
			record("control")
			status = 1
			for _, code := range []string{"DOUBLE_FREE", "UNVALIDATED_INDEX", "USE_OF_UNINITIALIZED", "UNUSED_MUST_USE"} {
				report.Findings = append(report.Findings, koichirogate.Finding{Code: code, Severity: "error"})
			}
			for _, symbol := range []string{"gateMinimum", "gateOrder", "gateStrictOrder", "gateMaintained", "gateRelationStart", "gateFreshMinimum", "gateNarrowMinimum", "gateWideUnsigned", "gateEqualLeft", "gateEqualRight", "gateDefaultMinimum"} {
				report.Findings = append(report.Findings, koichirogate.Finding{Code: "INVARIANT_NOT_MAINTAINED", Severity: "error", Message: "'" + symbol + "'"})
			}
			if mode == "missing-control" {
				report.Findings = report.Findings[:2]
			}
		} else {
			record("check")
			switch mode {
			case "missing-scope":
				report.Scope = nil
			case "disabled-axis":
				report.Scope[0].Axes["bounds"] = koichirogate.Axis{Mode: "off"}
			case "duplicate-scope":
				report.Scope = append(report.Scope, report.Scope[0])
			case "vouch":
				report.Coverage.UnsafeVouches = []any{"override"}
			case "coded-vouch":
				report.Coverage.UnsafeVouches = []any{map[string]any{"function": "read", "line": 18, "code": "USE_AFTER_MOVE"}}
			case "finding":
				report.Findings = []koichirogate.Finding{{Code: "LEAK", Severity: "error"}}
			case "malformed":
				os.Stdout.WriteString("{}")
				return 0
			}
		}
		json.NewEncoder(os.Stdout).Encode(report)
		return status
	}
	goRoot := os.Getenv("POMERANIAN_BOOTSTRAP_GOROOT")
	if len(args) == 2 && args[0] == "env" && args[1] == "GOROOT" {
		os.Stdout.WriteString(goRoot + "\n")
		return 0
	}
	if len(args) > 0 && args[0] == "list" {
		os.Stdout.WriteString(filepath.Join(goRoot, "src/vendor/example.org/crypto/cipher") + "\n")
		return 0
	}
	if len(args) > 0 && args[0] == "build" {
		record("go")
	} else {
		if strings.HasPrefix(mode, "parallel-") {
			if i := slices.Index(args, "-c"); i >= 0 {
				record("object")
				if mode == "parallel-fail" && filepath.Base(args[i+1]) == "main.cpp" {
					os.Stderr.WriteString("object compilation failed")
					return 2
				}
			} else {
				record("link")
				var objects []string
				for _, arg := range args {
					if strings.HasSuffix(arg, ".o") {
						if _, err := os.Stat(arg); err != nil {
							return 2
						}
						objects = append(objects, filepath.Base(arg))
					}
				}
				if strings.Join(objects, " ") != "unit-0.o unit-1.o unit-2.o" {
					return 2
				}
			}
		} else {
			record("cxx")
		}
		if mode == "compile-fails" {
			return 2
		}
		if mode == "changed-source" {
			os.WriteFile(filepath.Join(os.Getenv("POMERANIAN_BOOTSTRAP_ROOT"), "frontend/cpp/main.cpp"), []byte("changed"), 0600)
		}
	}
	for i, arg := range args {
		if arg == "-o" && i+1 < len(args) {
			if err := os.WriteFile(args[i+1], []byte("fake tool artifact"), 0700); err != nil {
				panic(err)
			}
			return 0
		}
	}
	return 3
}
func fixture(t *testing.T) (Options, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "source with spaces")
	for _, name := range []string{"go.mod", "frontend/cpp/main.cpp", "internal/driver.go", "kir/ir.go", "tools/pomec/main.go", "tools/pomeranian-bindings/main.go",
		"LICENSE", "NOTICE", "docs/generated-output-permission.md"} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("fixture: "+name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "calls")
	t.Setenv("POMERANIAN_BOOTSTRAP_HELPER", "1")
	t.Setenv("POMERANIAN_BOOTSTRAP_LOG", log)
	t.Setenv("POMERANIAN_BOOTSTRAP_ROOT", root)
	goRoot := filepath.Join(t.TempDir(), "go with spaces")
	module := filepath.Join(goRoot, "src/vendor/example.org/crypto")
	if err := os.MkdirAll(filepath.Join(module, "cipher"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(goRoot, "LICENSE"), []byte("Go license"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(module, "LICENSE"), []byte("module license"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("POMERANIAN_BOOTSTRAP_GOROOT", goRoot)
	return Options{Root: root, Output: filepath.Join(t.TempDir(), "bundle"), Koichiro: executable, CXX: executable, Go: executable}, log
}
func TestBuildOrdersChecksAndStagesBundle(t *testing.T) {
	o, log := fixture(t)
	bin := t.TempDir()
	companion := filepath.Join(bin, "koichiro-c")
	if err := os.WriteFile(companion, []byte("C/C++ frontend fixture"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	var out bytes.Buffer
	if err := Build(context.Background(), o, &out); err != nil {
		t.Fatal(err, out.String())
	}
	calls, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if string(calls) != "control\ncheck\ncxx\ngo\ngo\n" {
		t.Fatal("build started before mandatory checks", string(calls))
	}
	data, err := os.ReadFile(filepath.Join(o.Output, "build-manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m bundle.Manifest
	if err = json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if m.Product != "Pomeranian" || m.Schema != 1 || len(m.Artifacts) != 3 || len(m.Tools) != 4 || len(m.SourceFiles) != 6 {
		t.Fatal("incomplete bundle provenance", m)
	}
	if expected, err := bundle.Digest(companion); err != nil || m.Tools["koichiro-c"] != expected {
		t.Fatal("missing C/C++ frontend digest", m.Tools, err)
	}
	if m.CompilerName() != "pomec" {
		t.Fatal("bootstrap did not emit canonical compiler", m.Artifacts)
	}
	for name, want := range map[string]string{
		"LICENSE": "fixture: LICENSE", "NOTICE": "fixture: NOTICE",
		"docs/generated-output-permission.md":               "fixture: docs/generated-output-permission.md",
		"licenses/go/LICENSE":                               "Go license",
		"licenses/go/src/vendor/example.org/crypto/LICENSE": "module license",
		"THIRD_PARTY_NOTICES.md":                            bundleThirdPartyNotices,
	} {
		data, err := os.ReadFile(filepath.Join(o.Output, name))
		if err != nil || string(data) != want {
			t.Fatalf("unexpected bundle notice %s: %v", name, err)
		}
	}
	if bytes.Contains(data, []byte(o.Root)) || bytes.Contains(data, []byte(o.Koichiro)) {
		t.Fatal("local paths leaked into manifest")
	}
	settings, err := projectconfig.Read(filepath.Join(o.Output, projectconfig.BundleToolsFilename))
	if err != nil {
		t.Fatal(err)
	}
	if settings.Tools.Koichiro == nil || *settings.Tools.Koichiro != o.Koichiro ||
		settings.Tools.CXX == nil || *settings.Tools.CXX != o.CXX {
		t.Fatal("tool defaults differ from the build selections", settings.Tools)
	}
	for name, expected := range m.Artifacts {
		actual, err := bundle.Digest(filepath.Join(o.Output, name))
		if err != nil || actual != expected {
			t.Fatal("artifact digest mismatch", name, err)
		}
	}
	before := string(calls)
	if err = Build(context.Background(), o, &out); err == nil {
		t.Fatal("existing bundle overwritten")
	}
	calls, _ = os.ReadFile(log)
	if string(calls) != before {
		t.Fatal("tools invoked despite existing output")
	}
}

func TestBuildDoesNotPublishWithoutGoLicense(t *testing.T) {
	o, _ := fixture(t)
	if err := os.Remove(filepath.Join(os.Getenv("POMERANIAN_BOOTSTRAP_GOROOT"), "LICENSE")); err != nil {
		t.Fatal(err)
	}
	err := Build(context.Background(), o, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "LICENSE") {
		t.Fatalf("expected missing license diagnostic, got %v", err)
	}
	if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
		t.Fatal("build published an incomplete bundle")
	}
}

func TestBuildFindsKoichiroOnPath(t *testing.T) {
	o, _ := fixture(t)
	bin := t.TempDir()
	checker := filepath.Join(bin, "koichiro")
	if err := os.Symlink(o.Koichiro, checker); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	o.Koichiro = ""
	var out bytes.Buffer
	if err := Build(context.Background(), o, &out); err != nil {
		t.Fatal(err, out.String())
	}
	settings, err := projectconfig.Read(filepath.Join(o.Output, projectconfig.BundleToolsFilename))
	if err != nil {
		t.Fatal(err)
	}
	if settings.Tools.Koichiro == nil || *settings.Tools.Koichiro != checker {
		t.Fatal("bootstrap did not record the PATH selection")
	}
}
func TestBuildRejectsUncheckedSourcesBeforeCompiler(t *testing.T) {
	for _, mode := range []string{"missing-control", "missing-scope", "disabled-axis", "duplicate-scope", "vouch", "coded-vouch", "finding", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			o, log := fixture(t)
			t.Setenv("POMERANIAN_BOOTSTRAP_CASE", mode)
			if err := Build(context.Background(), o, &bytes.Buffer{}); err == nil {
				t.Fatal("unchecked source accepted")
			} else if mode == "coded-vouch" && !strings.Contains(err.Error(), `unsafeVouches=1 [code="USE_AFTER_MOVE" function="read" line=18]`) {
				t.Fatal("lost Koichiro vouch diagnostic", err)
			}
			calls, _ := os.ReadFile(log)
			if bytes.Contains(calls, []byte("cxx")) || bytes.Contains(calls, []byte("go")) {
				t.Fatal("compiler invoked after failed gate", string(calls))
			}
			if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
				t.Fatal("failed build published output")
			}
			stage, _ := filepath.Glob(filepath.Join(filepath.Dir(o.Output), ".pomeranian-build-*"))
			if len(stage) != 0 {
				t.Fatal("staging leaked")
			}
		})
	}
}
func TestBuildFailureAndSourceChangesLeaveNoBundle(t *testing.T) {
	for _, mode := range []string{"compile-fails", "changed-source"} {
		t.Run(mode, func(t *testing.T) {
			o, _ := fixture(t)
			t.Setenv("POMERANIAN_BOOTSTRAP_CASE", mode)
			if err := Build(context.Background(), o, &bytes.Buffer{}); err == nil {
				t.Fatal("failed or stale build accepted")
			}
			if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
				t.Fatal("failed build published output")
			}
			stage, _ := filepath.Glob(filepath.Join(filepath.Dir(o.Output), ".pomeranian-build-*"))
			if len(stage) != 0 {
				t.Fatal("staging leaked")
			}
		})
	}
}

func TestParallelFrontendBuild(t *testing.T) {
	for _, tc := range []struct {
		name, mode string
		jobs       int
	}{
		{"single worker", "parallel-success", 1},
		{"multiple workers", "parallel-success", 2},
		{"compiler failure", "parallel-fail", 2},
		{"checker finding", "finding", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o, log := fixture(t)
			o.Jobs = tc.jobs
			t.Setenv("POMERANIAN_BOOTSTRAP_CASE", tc.mode)
			scratch := t.TempDir()
			t.Setenv("TMPDIR", scratch)
			for _, file := range []string{"extra.cpp", "other file.cpp"} {
				if err := os.WriteFile(filepath.Join(o.Root, "frontend", "cpp", file), []byte(file), 0600); err != nil {
					t.Fatal(err)
				}
			}
			var out bytes.Buffer
			err := Build(context.Background(), o, &out)
			calls, readErr := os.ReadFile(log)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if files, e := os.ReadDir(scratch); e != nil || len(files) != 0 {
				t.Fatal("scratch files left behind", files, e)
			}
			if tc.mode == "parallel-success" {
				if err != nil || string(calls) != "control\ncheck\nobject\nobject\nobject\nlink\ngo\ngo\n" {
					t.Fatal(err, string(calls), out.String())
				}
				position := -1
				for _, step := range []string{
					"[Koichiro] Validating static controls DONE",
					"[Koichiro] Analyzing 3 translation units DONE",
					"[Koichiro] Validating the analysis report DONE",
					"koichiro positive control passed",
					"[C++] 3/3 translation units compiled DONE",
					"[C++] Linking frontend DONE",
				} {
					next := strings.Index(out.String(), step)
					if next <= position {
						t.Fatalf("missing or out-of-order progress %q in %q", step, out.String())
					}
					position = next
				}
				return
			}
			if err == nil {
				t.Fatal("expected build failure")
			}
			if _, e := os.Stat(o.Output); !os.IsNotExist(e) {
				t.Fatal("incomplete bundle published")
			}
			if tc.mode == "finding" && string(calls) != "control\ncheck\n" {
				t.Fatal("compiler ran after failed check", string(calls))
			}
			if tc.mode == "parallel-fail" && (!strings.Contains(err.Error(), "main.cpp") ||
				!strings.Contains(out.String(), "object compilation failed") ||
				bytes.Contains(calls, []byte("link")) || bytes.Contains(calls, []byte("go"))) {
				t.Fatal(err, string(calls), out.String())
			}
		})
	}
}

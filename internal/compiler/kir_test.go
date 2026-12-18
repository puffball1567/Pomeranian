package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	kinir "github.com/puffball1567/pomeranian/kir"
)

func TestDirectCPPBuildConsumesKIR(t *testing.T) {
	cpp, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("C++ compiler is not installed")
	}
	fixture := filepath.Join("testdata", "p0_freestanding_direct_c_if")
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	outputDir := t.TempDir()
	artifacts, diagnostics := BuildDirWithOptions(context.Background(), fixture, outputDir, BuildOptions{
		Backend: BackendDirectCPP, TargetProfilePath: profilePath,
	})
	if len(diagnostics) != 0 {
		t.Fatalf("direct-C++ diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	for _, path := range []string{artifacts.KIR, artifacts.FreestandingCPPSource, artifacts.NativeObject, artifacts.ProfileReport} {
		if path == "" {
			t.Fatal("direct-C++ artifact path is empty")
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	encoded, err := os.ReadFile(artifacts.KIR)
	if err != nil {
		t.Fatal(err)
	}
	module, err := kinir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if module.Version != kinir.Version || module.Entry != artifacts.NativeEntry || len(module.Functions) != 3 {
		t.Fatalf("lowered KIR is incomplete: %#v", module)
	}
	cppSource, err := os.ReadFile(artifacts.FreestandingCPPSource)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cppSource, []byte("extern \"C\" std::int32_t "+artifacts.NativeEntry)) ||
		!bytes.Contains(cppSource, []byte(") + kir_work_t<std::int32_t>(")) {
		t.Fatalf("KIR C++ lowering is incomplete:\n%s", cppSource)
	}

	harnessPath := filepath.Join(outputDir, "harness.cpp")
	harness := "#include <cstdint>\nextern \"C\" std::int32_t " + artifacts.NativeEntry + "() noexcept;\nint main() { return " + artifacts.NativeEntry + "() == 177 ? 0 : 1; }\n"
	if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(outputDir, "direct-cpp-check")
	link := exec.Command(cpp, "-std=c++20", "-Wall", "-Wextra", "-Werror", harnessPath, artifacts.NativeObject, "-o", binary)
	if output, err := link.CombinedOutput(); err != nil {
		t.Fatalf("link direct-C++ check: %v\n%s", err, output)
	}
	if output, err := exec.Command(binary).CombinedOutput(); err != nil {
		t.Fatalf("direct-C++ result differs from handwritten Go oracle 177: %v\n%s", err, output)
	}

	reportBytes, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		NativeBackend            string                     `json:"nativeBackend"`
		KIR                      kinir.Summary              `json:"kir"`
		NativeFreestanding       NativeFreestandingEvidence `json:"nativeFreestandingEvidence"`
		KIRArtifact              string                     `json:"kirArtifact"`
		KIRArtifactDigest        string                     `json:"kirArtifactDigest"`
		FreestandingCPPArtifact  string                     `json:"freestandingCPPArtifact"`
		FreestandingCPPDigest    string                     `json:"freestandingCPPArtifactDigest"`
		TargetProfileEnforcement struct {
			Phase string `json:"phase"`
		} `json:"targetProfileEnforcement"`
	}
	if err := json.Unmarshal(reportBytes, &report); err != nil {
		t.Fatal(err)
	}
	if report.NativeBackend != string(BackendDirectCPP) || report.KIR.Digest == "" || report.KIR.Digest != artifacts.KIRDigest ||
		report.KIRArtifact != filepath.Base(artifacts.KIR) || report.KIRArtifactDigest != artifacts.KIRDigest ||
		report.FreestandingCPPArtifact != filepath.Base(artifacts.FreestandingCPPSource) || report.FreestandingCPPDigest != artifacts.FreestandingCPPDigest ||
		report.TargetProfileEnforcement.Phase != "K1-direct-cpp-scalar-conditional" ||
		!report.NativeFreestanding.RuntimeFree || len(report.NativeFreestanding.UndefinedSymbols) != 0 ||
		report.NativeFreestanding.DataBytes != 0 || report.NativeFreestanding.BSSBytes != 0 {
		t.Fatalf("direct-C++ report is incomplete:\n%s", reportBytes)
	}
}

func TestDirectCPPRejectsSourceOutsideKIRScalarProfile(t *testing.T) {
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	_, diagnostics := BuildDirWithOptions(context.Background(), filepath.Join("testdata", "p0_freestanding_core"), t.TempDir(), BuildOptions{
		Backend: BackendDirectCPP, TargetProfilePath: profilePath,
	})
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), "KIR scalar profile") {
		t.Fatalf("direct-C++ aggregate diagnostic = %q", formatDiagnostics(diagnostics))
	}
}

func TestKIRGeneratedGoMatchesHandwrittenGo(t *testing.T) {
	fixture := filepath.Join("testdata", "p0_freestanding_direct_c_if")
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	result, diagnostics := compileDir(fixture, func() *TargetProfile {
		profile, err := loadTargetProfile(profilePath)
		if err != nil {
			t.Fatal(err)
		}
		return &profile.Profile
	}())
	if len(diagnostics) != 0 {
		t.Fatalf("compile KIR diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	module, err := kinir.Decode(result.KIR)
	if err != nil {
		t.Fatal(err)
	}
	generated, err := kinir.EmitGo(module, "generated")
	if err != nil {
		t.Fatal(err)
	}
	temporary := t.TempDir()
	files := map[string][]byte{
		"go.mod":            []byte("module generated\n\ngo 1.23\n"),
		"generated.go":      generated,
		"generated_test.go": []byte("package generated\n\nimport \"testing\"\n\nfunc TestResult(t *testing.T) { if got := Result(); got != 177 { t.Fatalf(\"KIR Go Result() = %d, handwritten Go = 177\", got) } }\n"),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(temporary, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command("go", "test", "./...")
	command.Dir = temporary
	command.Env = append(os.Environ(), "GOCACHE="+filepath.Join(temporary, ".gocache"))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("KIR-generated Go differs from handwritten Go: %v\n%s\n%s", err, output, generated)
	}

	handwritten := exec.Command("go", "test", "./testdata/p0_freestanding_direct_c_if")
	handwritten.Env = append(os.Environ(), "GOCACHE="+filepath.Join(temporary, ".handwritten-gocache"))
	if output, err := handwritten.CombinedOutput(); err != nil {
		t.Fatalf("handwritten Go oracle failed: %v\n%s", err, output)
	}
	oracle, err := os.ReadFile(filepath.Join(fixture, "oracle.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(oracle)) != "177" {
		t.Fatalf("handwritten Go oracle = %q", oracle)
	}
}

func TestDirectCPPMatchesHandwrittenGoMatrix(t *testing.T) {
	cpp, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("C++ compiler is not installed")
	}
	fixtures := []string{
		"p0_freestanding_direct_c",
		"p0_freestanding_direct_c_bool",
		"p0_freestanding_direct_c_signed",
		"p0_freestanding_direct_c_locals",
		"p0_freestanding_direct_c_if",
	}
	for _, name := range fixtures {
		t.Run(name, func(t *testing.T) {
			fixture := filepath.Join("testdata", name)
			temporary := t.TempDir()
			baseline := exec.Command("go", "test", "./"+filepath.ToSlash(fixture))
			baseline.Env = append(os.Environ(), "GOCACHE="+filepath.Join(temporary, ".go-cache"))
			if output, err := baseline.CombinedOutput(); err != nil {
				t.Fatalf("handwritten Go baseline failed: %v\n%s", err, output)
			}
			profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
			artifacts, diagnostics := BuildDirWithOptions(context.Background(), fixture, temporary, BuildOptions{
				Backend: BackendDirectCPP, TargetProfilePath: profilePath,
			})
			if len(diagnostics) != 0 {
				t.Fatalf("direct-C++ diagnostics:\n%s", formatDiagnostics(diagnostics))
			}
			oracle, err := os.ReadFile(filepath.Join(fixture, "oracle.txt"))
			if err != nil {
				t.Fatal(err)
			}
			harnessPath := filepath.Join(temporary, "matrix.cpp")
			harness := fmt.Sprintf("#include <cstdio>\n#include \"freestanding-abi.h\"\nint main() { std::printf(\"%%llu\\n\", static_cast<unsigned long long>(%s())); return 0; }\n", artifacts.NativeEntry)
			if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
				t.Fatal(err)
			}
			binary := filepath.Join(temporary, "matrix-check")
			link := exec.Command(cpp, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-I", temporary, harnessPath, artifacts.NativeObject, "-o", binary)
			if output, err := link.CombinedOutput(); err != nil {
				t.Fatalf("link direct-C++ matrix check: %v\n%s", err, output)
			}
			got, err := exec.Command(binary).CombinedOutput()
			if err != nil {
				t.Fatalf("run direct-C++ matrix check: %v\n%s", err, got)
			}
			if strings.TrimSpace(string(got)) != strings.TrimSpace(string(oracle)) {
				t.Fatalf("direct-C++ = %q, handwritten Go = %q", got, oracle)
			}
			t.Logf("result=%s KIR=%s C++=%s", strings.TrimSpace(string(got)), artifacts.KIRDigest, artifacts.FreestandingCPPDigest)
		})
	}
}

func TestDirectCPPNativeSafety(t *testing.T) {
	fixtures := []struct {
		name     string
		expected string
	}{
		{name: "p0_freestanding_direct_c", expected: "682"},
		{name: "p0_freestanding_direct_c_bool", expected: "1"},
		{name: "p0_freestanding_direct_c_signed", expected: "97553"},
		{name: "p0_freestanding_direct_c_locals", expected: "15"},
		{name: "p0_freestanding_direct_c_if", expected: "177"},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			runDirectCPPNativeSafety(t, filepath.Join("testdata", fixture.name), fixture.expected)
		})
	}
}

func runDirectCPPNativeSafety(t *testing.T, fixture, expected string) {
	t.Helper()
	cpp, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("C++ compiler is not installed")
	}
	temporary := t.TempDir()
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	artifacts, diagnostics := BuildDirWithOptions(context.Background(), fixture, temporary, BuildOptions{
		Backend: BackendDirectCPP, TargetProfilePath: profilePath,
	})
	if len(diagnostics) != 0 {
		t.Fatalf("direct-C++ diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	harnessPath := filepath.Join(temporary, "safety.cpp")
	harness := fmt.Sprintf("#include \"freestanding-abi.h\"\nint main() { return %s() == %s ? 0 : 1; }\n", artifacts.NativeEntry, expected)
	if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("Valgrind", func(t *testing.T) {
		if _, err := exec.LookPath("valgrind"); err != nil {
			t.Skip("Valgrind is not installed")
		}
		binary := buildDirectCPPSafetyBinary(t, artifacts, harnessPath, cpp, "")
		check := exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=definite", binary)
		if output, err := check.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind rejected direct-C++: %v\n%s", err, output)
		}
	})

	t.Run("ASan", func(t *testing.T) {
		gpp, err := exec.LookPath("g++")
		if err != nil {
			t.Skip("G++ AddressSanitizer is not available")
		}
		binary := buildDirectCPPSafetyBinary(t, artifacts, harnessPath, gpp, "address")
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("ASan rejected direct-C++: %v\n%s", err, output)
		}
	})

	t.Run("LSan", func(t *testing.T) {
		if os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
			t.Skip("LSan is separated from the instrumentation run")
		}
		clangpp, err := exec.LookPath("clang++")
		if err != nil {
			t.Skip("Clang++ LeakSanitizer is not available")
		}
		binary := buildDirectCPPSafetyBinary(t, artifacts, harnessPath, clangpp, "leak")
		if detail, err := runLeakSanitizer(binary, filepath.Join(temporary, "direct-cpp-lsan-report")); err != nil {
			if strings.Contains(string(detail), "LeakSanitizer does not work under ptrace") {
				t.Skip("LSan does not work under ptrace for direct-C++")
			}
			t.Fatalf("LSan rejected direct-C++: %v\n%s", err, detail)
		}
	})

	t.Run("UBSan", func(t *testing.T) {
		clangpp, err := exec.LookPath("clang++")
		if err != nil {
			t.Skip("Clang++ UndefinedBehaviorSanitizer is not available")
		}
		binary := buildDirectCPPSafetyBinary(t, artifacts, harnessPath, clangpp, "undefined")
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "UBSAN_OPTIONS=halt_on_error=1:print_stacktrace=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("UBSan rejected direct-C++: %v\n%s", err, output)
		}
	})
}

func buildDirectCPPSafetyBinary(t *testing.T, artifacts Artifacts, harnessPath, compilerPath, sanitizer string) string {
	t.Helper()
	suffix := sanitizer
	if suffix == "" {
		suffix = "plain"
	}
	binary := filepath.Join(t.TempDir(), "direct_cpp_"+suffix)
	arguments := []string{
		"-std=c++20", "-fno-builtin", "-fno-stack-protector", "-fno-omit-frame-pointer", "-fno-exceptions", "-fno-rtti",
		"-Wall", "-Wextra", "-Werror", "-I", filepath.Dir(artifacts.FreestandingHeader),
	}
	if sanitizer != "" {
		arguments = append(arguments, "-fsanitize="+sanitizer)
	}
	if sanitizer == "undefined" {
		arguments = append(arguments, "-fno-sanitize-recover=all")
	}
	arguments = append(arguments, harnessPath, artifacts.FreestandingCPPSource, "-o", binary)
	build := exec.Command(compilerPath, arguments...)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build direct-C++ %s target: %v\n%s", suffix, err, output)
	}
	return binary
}

package cppfrontendtest

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendCrossTargetDataModels(t *testing.T) {
	targets := []struct {
		model, triple       string
		longBytes, ptrBytes int
	}{
		{"ilp32", "i686-unknown-linux-gnu", 4, 4},
		{"lp64", "x86_64-unknown-linux-gnu", 8, 8},
		{"llp64", "x86_64-pc-windows-msvc", 4, 8},
	}
	frontend := buildFrontend(t)
	guards := make(map[string]string, len(targets))
	for _, target := range targets {
		const source = `export function Width(value:c_long):c_long{return value;}`
		data, diagnostic, err := invoke(t, frontend, source, "--library", "--data-model", target.model)
		if err != nil {
			t.Fatalf("%s frontend: %v %s", target.model, err, diagnostic)
		}
		module, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if module.DataModel != target.model || int(module.PointerBits) != target.ptrBytes*8 {
			t.Fatalf("wrong data model metadata: %s, pointer bits %d", module.DataModel, module.PointerBits)
		}
		artifact, err := kir.EmitLibrary(module, kir.BackendCPP, "width_probe")
		if err != nil {
			t.Fatal(err)
		}
		generated := crossTargetWidthAssertions(t, artifact.Source)
		if header := crossTargetWidthAssertions(t, artifact.Header); header != generated {
			t.Fatalf("%s header and implementation have different width assertions", target.model)
		}
		guards[target.model] = generated
	}
	for _, target := range targets {
		t.Run(target.model, func(t *testing.T) {
			flags := []string{"--target=" + target.triple, "-ffreestanding", "-nostdinc"}
			for _, candidate := range targets {
				t.Run(candidate.model, func(t *testing.T) {
					// Clang supplies CHAR_BIT for the selected target without a C++ SDK.
					probe := "// @koichiro file\n#define CHAR_BIT __CHAR_BIT__\n" + guards[candidate.model]
					probe += fmt.Sprintf("static_assert(sizeof(int)==4 && sizeof(long)==%d && sizeof(void*)==%d);\n",
						target.longBytes, target.ptrBytes)
					path := filepath.Join(t.TempDir(), "abi.cpp")
					if err := os.WriteFile(path, []byte(probe), 0600); err != nil {
						t.Fatal(err)
					}
					match := candidate.model == target.model
					if match {
						checkNativeOwnerKoichiroFlags(t, flags, path)
					}
					ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
					defer cancel()
					args := append([]string{"-std=c++20", "-fsyntax-only"}, flags...)
					out, err := exec.CommandContext(ctx, "clang++", append(args, path)...).CombinedOutput()
					if match && err != nil {
						t.Fatalf("accepted ABI did not compile: %v\n%s", err, out)
					}
					if !match && (err == nil || !strings.Contains(string(out), "target mismatch")) {
						t.Fatalf("wrong ABI did not fail the generated guard: %v\n%s", err, out)
					}
				})
			}
		})
	}
}

func crossTargetWidthAssertions(t *testing.T, code []byte) string {
	t.Helper()
	lines := strings.Split(string(code), "\n")
	var assertions []string
	for _, diagnostic := range []string{"KIR data-model target mismatch", "KIR pointer-width target mismatch"} {
		var assertion string
		for _, line := range lines {
			if strings.HasPrefix(line, "static_assert(") && strings.Contains(line, diagnostic) {
				assertion = line
				break
			}
		}
		if assertion == "" {
			t.Fatalf("missing generated width assertion %q", diagnostic)
		}
		assertions = append(assertions, assertion)
	}
	return strings.Join(assertions, "\n") + "\n"
}

package kir

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFixedArrayBoundsControl(t *testing.T) {
	// Only the checker receives this deliberately widened bound.
	const guard = "if (slot < length) { return buffer[slot]; }"
	source := "// @koichiro file\n// @spatial file\n" + cppPrelude + cppArrayPrelude + cppFixedArrayAccess(false)
	before, _, ok := strings.Cut(source, guard)
	if !ok {
		t.Fatal("missing full-width array guard")
	}
	control := strings.Replace(source, guard, strings.Replace(guard, "<", "<=", 1), 1)
	path := filepath.Join(t.TempDir(), "array_bound.cpp")
	if err := os.WriteFile(path, []byte(control), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, os.Getenv("KIR_KOICHIRO"), "--format=json", path, "--", "-std=c++20").Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("expected a rejected array bound: %v", err)
	}
	check := cppNativeControlRejection("fixed array", "INAPPROPRIATE_BOUND", strings.Count(before, "\n")+1, "length")
	if err := check(out, path); err != nil {
		t.Fatal(err)
	}
}

func TestCPPFixedArrayProfiles(t *testing.T) {
	for _, freestanding := range []bool{false, true} {
		code := cppFixedArrayAccess(freestanding)
		if strings.Count(code, "kir_fixed_array_element(value.data(), value.size(), slot)") != 2 ||
			strings.Count(code, "if (index < 0) kir_trap()") != 2 {
			t.Fatal("mutable and const accesses must both retain full-width checks")
		}
		if freestanding {
			if strings.Contains(code, ".at(") || strings.Contains(code, "__builtin_constant_p") {
				t.Fatal("hosted accessor emitted for a freestanding target")
			}
		} else if strings.Count(code, "__builtin_constant_p(slot < N) && slot < N") != 2 {
			t.Fatal("missing range proof for a hosted overload")
		}
		source := "// @koichiro file\n// @spatial file\n// @refcheck file\n// @initcheck file\n" +
			cppPrelude + cppArrayPrelude + code + `
int main(int argc, char**) {
  std::array<std::array<int, 3>, 2> grid{};
  const auto& view = grid;
  const auto row = static_cast<unsigned>(argc) & 1U;
  const auto col = static_cast<unsigned>(argc) % 3U;
  kir_array_at(kir_array_at(grid, row), col) = 42;
  return kir_array_at(kir_array_at(view, argc), argc) == 42 ? 0 : 1;
}
`
		checkCPPScalarSource(t, source)
		for _, compiler := range []string{"clang++", "g++"} {
			binary := buildStandaloneCPP(t, []byte(source), compiler, []string{"-O2", "-fno-exceptions", "-fsanitize=undefined", "-fno-sanitize-recover=all"})
			if out, err := exec.Command(binary).CombinedOutput(); err != nil {
				t.Fatalf("%s: %v %s", compiler, err, out)
			}
		}
	}
}

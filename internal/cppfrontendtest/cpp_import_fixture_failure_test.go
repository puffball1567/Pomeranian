package cppfrontendtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
)

func TestCPPFrontendCPPImportFixtureFailuresExitNormally(t *testing.T) {
	checkCPPImportFixture(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture_failure.cpp")
	code := `#include "cpp_import.hpp"
int main(int argc, char** argv) {
  if (argc != 2) return 90;
  const char text = 'x';
  const std::uint64_t word = 1;
  const std::uint8_t byte = 1;
  switch (argv[1][0]) {
    case '0': import_demo::string_buffer(&text, 0, 0, nullptr, 0); break;
    case '1': import_demo::string_buffer(nullptr, 0, 0, &text, 0); break;
    case '2': import_demo::buffer_mix(&word, 0, 0, nullptr, 0); break;
    case '3': import_demo::byte_buffer(&byte, 0); break;
    default: return 90;
  }
  return 91;
}`
	if err := os.WriteFile(path, []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(dir, "fixture"+opt)
		build := exec.Command("c++", "-std=c++20", opt, "-Wall", "-Wextra", "-Werror", "-Itestdata", path, "testdata/cpp_import.cpp", "-o", binary)
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("fixture build: %v %s", err, out)
		}
		for mode := 0; mode < 4; mode++ {
			out, err := exec.Command(binary, strconv.Itoa(mode)).CombinedOutput()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 87 || nativefailstoptest.Stopped(err) {
				t.Fatalf("%s case %d must reject the fixture contract without a signal or generated-stop success: %v %s", opt, mode, err, out)
			}
		}
	}
}

package kirbridge

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/kir"
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
)

func checkSourceFailures(t *testing.T, fixture, oracleFile string, expectedGo []string) {
	t.Helper()
	m, err := CheckAndLower([]string{filepath.Join("testdata", fixture)}, "result")
	if err != nil {
		t.Fatal(err)
	}
	var failSymbol string
	for _, f := range m.Functions {
		if f.Name == "Fail" {
			failSymbol = f.Symbol
		}
	}
	if failSymbol == "" {
		t.Fatal("failure entry missing")
	}
	oracle, err := os.ReadFile(filepath.Join("testdata", oracleFile))
	if err != nil {
		t.Fatal(err)
	}
	generated, err := kir.EmitGo(m, "main")
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err = nativefailstoptest.ObserveCPP(cpp)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	type binary struct {
		path    string
		goPanic bool
	}
	var binaries []binary
	build := func(name string, code []byte, compiler string, args ...string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, code, 0600); err != nil {
			t.Fatal(err)
		}
		out := path + ".bin"
		args = append(args, "-o", out, path)
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if diagnostic, err := exec.CommandContext(ctx, compiler, args...).CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v %s", name, err, diagnostic)
		}
		return out
	}
	for i, code := range [][]byte{oracle, generated} {
		code = bytes.Replace(code, []byte("package main"), []byte("package main\nimport (\"os\";\"fmt\")"), 1)
		code = append(code, []byte(fmt.Sprintf(`
func main() {
  defer func() { if p := recover(); p != nil { fmt.Fprintln(os.Stderr, p); os.Exit(%d) } }()
  Fail(uint32(os.Args[1][0]-'0'))
  fmt.Fprintln(os.Stderr, "unexpected success")
  os.Exit(90)
}
`, nativefailstoptest.ExitCode))...)
		binaries = append(binaries, binary{build(fmt.Sprintf("go%d.go", i), code, "go", "build"), true})
	}
	cpp = append(cpp, []byte("\n#include <cstdio>\nint main(int argc,char** argv){if(argc!=2)return 90;"+failSymbol+"(static_cast<std::uint32_t>(argv[1][0]-'0'));std::puts(\"unexpected success\");}\n")...)
	for _, opt := range []string{"-O0", "-O2"} {
		binaries = append(binaries, binary{build(opt+".cpp", cpp, "c++", "-std=c++20", opt, "-Wall", "-Wextra", "-Werror"), false})
	}
	for _, b := range binaries {
		for mode, diagnostic := range expectedGo {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			out, err := exec.CommandContext(ctx, b.path, fmt.Sprint(mode)).CombinedOutput()
			cancel()
			if b.goPanic {
				if !nativefailstoptest.Stopped(err) || !strings.Contains(string(out), diagnostic) {
					t.Fatalf("Go failure %d lost: %v %s", mode, err, out)
				}
			} else {
				if !nativefailstoptest.Stopped(err) {
					t.Fatalf("native failure %d was not the observed stop: %v %s", mode, err, out)
				}
			}
		}
	}
	t.Logf("%d failure paths: handwritten/generated Go panic and C++ O0/O2 observed stop", len(expectedGo))
}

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

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendClassDestructors(t *testing.T) {
	checkClassLifetime(t, "testdata/class_destructors", 3, "outer", 64)
}

func checkClassLifetime(t *testing.T, dir string, guards int, marker string, count int) {
	t.Helper()
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.pome"), Emit: "kir"}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if guards > 0 {
		if out, err := sourcecompiler.Generate(ctx, opts, nil); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "requires -koichiro") {
			t.Fatalf("missing checker did not block scoped-cleanup output: %v", err)
		}
	}
	opts.Koichiro = os.Getenv("KIR_KOICHIRO")
	data, err := sourcecompiler.Generate(ctx, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(cpp), "auto kir_cleanup_") != guards || (guards > 0 && !strings.Contains(string(cpp), "@refcheck file")) {
		t.Fatalf("expected %d scoped cleanup guards and reference checking for scoped cleanup", guards)
	}
	var target string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			target = f.Symbol
		}
	}
	if target == "" {
		t.Fatal("missing Evaluate")
	}
	driver := func(fn string) string {
		return fmt.Sprintf(`
#include <iostream>
int main() {
  std::int64_t n = 0;
  while (std::cin >> n) {
    const auto answer = %s(n);
    std::cout << answer << '\n';
  }
}
`, fn)
	}
	ref, err := os.ReadFile(filepath.Join(dir, "reference.cpp"))
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	path := filepath.Join(work, "reference.cpp")
	if err := os.WriteFile(path, append(ref, driver("evaluate")...), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, path)
	var input strings.Builder
	for n := -32; n < 32; n++ {
		fmt.Fprintln(&input, n)
	}
	var want string
	for _, compiler := range []string{"clang++", "g++"} {
		bin := filepath.Join(work, "reference")
		if out, err := exec.CommandContext(ctx, compiler, "-std=c++20", "-O2", "-Wall", "-Wextra", "-Werror", path, "-o", bin).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		cmd := exec.CommandContext(ctx, bin)
		cmd.Stdin = strings.NewReader(input.String())
		out, err := cmd.Output()
		if err != nil || strings.Count(string(out), marker+"\n") != count || (want != "" && want != string(out)) {
			t.Fatalf("reference trace mismatch: %v", err)
		}
		want = string(out)
	}
	checkMapNativeModes(t, append(cpp, driver(target)...), input.String(), want, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
	t.Logf("%d construction, mutation and lifetime traces matched handwritten C++", count)
}

func TestCPPFrontendClassDestructorRejections(t *testing.T) {
	const decl = "class Ticket { id:int64; destructor(){} } "
	const start = decl + "function result():int64{let a=new Ticket(1);"
	for name, source := range map[string]string{
		"duplicate":       "class A {destructor(){} destructor(){}} function result():int64{return 0;}",
		"static":          "class A {static destructor(){}} function result():int64{return 0;}",
		"argument":        "class A {destructor(x:int64){}} function result():int64{return 0;}",
		"throw":           "class A {destructor(){throw 1;}} function result():int64{return 0;}",
		"non-scalar":      "class A {text:string; destructor(){}} function result():int64{return 0;}",
		"copy":            start + "const b=a;return b.id;}",
		"replace":         start + "a=new Ticket(2);return a.id;}",
		"manual":          start + "a.destructor();return a.id;}",
		"temporary":       decl + "function result():int64{return new Ticket(1).id;}",
		"argument escape": decl + "function take(a:Ticket):int64{return a.id;}function result():int64{return take(new Ticket(1));}",
		"return escape":   decl + "function make():Ticket{return new Ticket(1);} function result():int64{return 0;}",
		"container":       start + "const items=[a];return items[0].id;}",
	} {
		t.Run(name, func(t *testing.T) {
			out, diag, err := invoke(t, buildFrontend(t), source)
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("expected source rejection", diag)
			}
		})
	}
}

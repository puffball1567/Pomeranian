package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/freestandingaudit"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const freestandingSource = `function Mix(x:int64):int64{
  let n=int64(0);let out=x;
  while(n<4){if(n%2==0){out=out+7;}else{out=out-3;}n=n+1;}
  return out;
}function result():int64{return Mix(42);}`

func TestCPPFrontendFreestandingSource(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function result():string{return "x";}`,
		`function result():int64{const values=[1,2];return values[0];}`,
		`function result():int64{return sizeOf<[2]int64>();}`,
	} {
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(source))
		if err == nil || len(out) != 0 {
			t.Fatalf("freestanding accepted unsupported source: %q: %v", source, err)
		}
	}
	options := sourcecompiler.Options{Frontend: frontend, Emit: "kir", Freestanding: true}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingSource))
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil || module.Memory != "" || len(module.Functions) != 2 {
		t.Fatalf("invalid scalar KIR: %v", err)
	}
	options.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		value := x
		for step := int64(0); step < 4; step++ {
			if step%2 == 0 {
				value += 7
			} else {
				value -= 3
			}
		}
		return value
	})
}

func checkFreestandingDifferential(t *testing.T, cpp []byte, function string, oracle func(int64) int64) {
	t.Helper()
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	checkFreestandingInputs(t, cpp, function, oracle, values)
}

func checkFreestandingInputs(t *testing.T, cpp []byte, function string, oracle func(int64) int64, values []int64) {
	t.Helper()
	checkedCPP := append([]byte("// @koichiro\n"), cpp...)
	dir := t.TempDir()
	path := filepath.Join(dir, "core.cpp")
	if err := os.WriteFile(path, checkedCPP, 0600); err != nil {
		t.Fatal(err)
	}
	object := filepath.Join(dir, "core.o")
	coreFlags := []string{"-std=c++20", "-ffreestanding", "-fno-builtin", "-fno-stack-protector", "-fno-exceptions", "-fno-rtti", "-Wall", "-Wextra", "-Werror"}
	checkNativeOwnerKoichiroFlags(t, coreFlags, path)
	objectArgs := append(append([]string{}, coreFlags...), "-O2", "-c", path, "-o", object)
	if output, err := exec.Command("clang++", objectArgs...).CombinedOutput(); err != nil {
		t.Fatalf("freestanding object: %v %s", err, output)
	}
	if _, err := freestandingaudit.Inspect(object, "EM_X86_64", ""); err != nil {
		t.Fatalf("freestanding object audit: %v", err)
	}
	comparison := filepath.Join(dir, "comparison.cpp")
	program := "\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x)std::cout<<" + function + "(x)<<'\\n';return 0;}\n"
	if err := os.WriteFile(comparison, append(append([]byte(nil), checkedCPP...), []byte(program)...), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-fno-builtin", "-fno-stack-protector", "-fno-exceptions", "-fno-rtti"}, comparison)
	var input, want strings.Builder
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintln(&want, oracle(x))
	}
	allPassed := true
	completedModes := 0
	for _, mode := range []string{"O0", "O2", "asan", "lsan", "valgrind"} {
		if !t.Run(mode, func(t *testing.T) {
			if mode == "lsan" {
				requireLSanRuntime(t)
			}
			binary := filepath.Join(dir, mode)
			args := []string{"-std=c++20", "-fno-builtin", "-fno-stack-protector", "-fno-exceptions", "-fno-rtti", "-Wall", "-Wextra", "-Werror", "-fno-pie", "-no-pie", "-gdwarf-4", comparison, "-o", binary}
			switch mode {
			case "O0", "O2":
				args = append(args, "-"+mode, "-fsanitize=undefined", "-fno-sanitize-recover=all")
			case "asan":
				args = append(args, "-O1", "-fsanitize=address,undefined")
			case "lsan":
				args = append(args, "-O1", "-fsanitize=leak")
			default:
				args = append(args, "-O1")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			if output, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
				t.Fatalf("native build: %v %s", err, output)
			}
			command := exec.CommandContext(ctx, binary)
			if mode == "valgrind" {
				command = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
			}
			command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23")
			command.Stdin = strings.NewReader(input.String())
			output, err := command.CombinedOutput()
			if err != nil || string(output) != want.String() {
				t.Fatalf("handwritten Go mismatch: %v %s", err, output)
			}
			completedModes++
		}) {
			allPassed = false
		}
	}
	if allPassed {
		t.Logf("%d inputs matched handwritten Go in %d completed native modes; uninstrumented core object had no undefined symbols or writable static storage", len(values), completedModes)
	}
}

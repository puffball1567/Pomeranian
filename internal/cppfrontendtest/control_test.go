package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const controlSource = `function Evaluate(x:int64):int64 {
 const negative = x < 0;
 let value = x;
 let special = false;
 if (negative && x != -7) {value = -x;} else {value = x+3;}
 {const adjustment:int64 = 2; value = value*adjustment;}
 special = x == 0 || x >= 100;
 if (!special) {if (x <= -100) {return value-5;} else {value = value+1;}}
 if (x > 100) {return value+9;} else if (x == 100) {return value+4;} else {return value-2;}
}
function result():int64{return Evaluate(0);}`

// Independent handwritten Go oracle; no emitted Go is used as the reference.
func controlOracle(x int64) int64 {
	value := x
	if x < 0 && x != -7 {
		value = -x
	} else {
		value = x + 3
	}
	value *= 2
	if !(x == 0 || x >= 100) {
		if x <= -100 {
			return value - 5
		}
		value++
	}
	if x > 100 {
		return value + 9
	}
	if x == 100 {
		return value + 4
	}
	return value - 2
}

func TestCPPFrontendControlDifferential(t *testing.T) {
	binary := buildFrontend(t)
	data, diagnostic, err := invoke(t, binary, controlSource)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var target string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			target = f.Symbol
		}
	}
	if target == "" {
		t.Fatal("Evaluate missing")
	}
	cpp = append(cpp, []byte("\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x)std::cout<<"+target+"(x)<<'\\n';}\n")...)
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807, -101, 101}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintln(&want, controlOracle(x))
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "program.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		program := filepath.Join(dir, "program"+opt)
		if out, err := exec.Command("clang++", "-std=c++20", opt, "-fsanitize=undefined", "-fno-sanitize-recover=all", path, "-o", program).CombinedOutput(); err != nil {
			t.Fatalf("build: %v %s", err, out)
		}
		cmd := exec.Command(program)
		cmd.Stdin = strings.NewReader(input.String())
		if out, err := cmd.CombinedOutput(); err != nil || string(out) != want.String() {
			t.Fatalf("%s differs from handwritten Go: %v\n%s", opt, err, out)
		}
	}
	t.Logf("%d inputs match handwritten Go at O0/O2 with UBSan", len(values))
}

func TestCPPFrontendControlRejections(t *testing.T) {
	binary := buildFrontend(t)
	for _, body := range []string{
		`let x:int64="wrong";return 0;`, `const x:int64=1;x=2;return x;`,
		`if("x"){return 2;}return 0;`, `if(true){return 2;}`,
		`return 1;let x:int64=2;`, `{let x:int64=1;}return x;`,
		`let x:int64=x;return x;`, `let x:int64=1;{let x:int64=x;}return x;`,
		`let x:boolean=false;x="wrong";return 0;`, `return !"wrong";`,
		`return true+[];`, `if(1=="wrong"){return 2;}return 0;`,
		strings.Repeat("{", 70) + `return 0;` + strings.Repeat("}", 70),
		`return 1--2;`, `return 1++2;`,
	} {
		out, diagnostic, err := invoke(t, binary, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("accepted invalid body: %s (%v)", body, err)
		}
	}
}

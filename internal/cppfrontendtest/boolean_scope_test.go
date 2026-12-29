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

const booleanScopeSource = `function Evaluate(x:int64, flag:boolean):int64 {
 let total = x;
 const original = x;
 {let x = Predicate(original,flag);if(x){total=total+2;}else{total=total-3;}}
 {const x = 4;total=total*x;}
 if(flag){return total+1;}else{return total-1;}
}
function Predicate(x:int64,flag:boolean):boolean {
 flag=!flag;
 return (x<0 && flag) || (x>=0 && !flag);
}
function result():int64{return Evaluate(1,true);}`

func booleanScopeOracle(x int64, flag bool) int64 {
	predicate := (x < 0 && !flag) || (x >= 0 && flag)
	total := x
	if predicate {
		total += 2
	} else {
		total -= 3
	}
	total *= 4
	if flag {
		return total + 1
	}
	return total - 1
}

func TestCPPFrontendBooleanScopeDifferential(t *testing.T) {
	frontend := buildFrontend(t)
	encoded, diagnostic, err := invoke(t, frontend, booleanScopeSource)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	code, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	var target string
	for _, fn := range module.Functions {
		if fn.Name == "Evaluate" {
			target = fn.Symbol
		}
	}
	if target == "" {
		t.Fatal("Evaluate missing")
	}
	code = append(code, []byte("\n#include <iostream>\nint main(){std::int64_t x;int b;while(std::cin>>x>>b)std::cout<<"+target+"(x,b!=0)<<'\\n';}\n")...)
	dir := t.TempDir()
	source := filepath.Join(dir, "program.cpp")
	if err := os.WriteFile(source, code, 0600); err != nil {
		t.Fatal(err)
	}
	values := []int64{-9223372036854775808, 9223372036854775807}
	for i := int64(-100); i <= 100; i++ {
		values = append(values, i)
	}
	var input, want strings.Builder
	for _, x := range values {
		for b := 0; b < 2; b++ {
			fmt.Fprintln(&input, x, b)
			fmt.Fprintln(&want, booleanScopeOracle(x, b != 0))
		}
	}
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(dir, "program"+opt)
		if out, err := exec.Command("clang++", "-std=c++20", opt, "-fsanitize=undefined", "-fno-sanitize-recover=all", source, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("build: %v %s", err, out)
		}
		cmd := exec.Command(binary)
		cmd.Stdin = strings.NewReader(input.String())
		if out, err := cmd.CombinedOutput(); err != nil || string(out) != want.String() {
			t.Fatalf("Go comparison: %v %s", err, out)
		}
	}
	t.Logf("%d mixed-argument inputs match handwritten Go at O0/O2 with UBSan", len(values)*2)
}

func TestCPPFrontendBooleanScopeRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function result():boolean{return "bad";}`,
		`function result():int64{return read("bad");}function read(x:int64):int64{return x;}`,
		`function result():int64{return read("bad");}function read(x:boolean):int64{return 0;}`,
		`function result():boolean{if(true){return true;}}`,
		`function result():int64{let x=1;let x=2;return x;}`,
		`function result():int64{return read(1);}function read(x:int64):int64{let x=2;return x;}`,
		`function result():int64{let x=1;{x=2;let x=3;}return x;}`,
		`function result():int64{let x=1;{const x=x+1;}return x;}`,
		`function result():int64{let x=1;{const y=x;let x=2;}return x;}`,
		`function result():int64{const f=true;return f();}function f():int64{return 1;}`,
		`function result():int64{return f();const f=true;}function f():int64{return 1;}`,
		`function result():int64{const x=1;{let x=2;x=3;}x=4;return x;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid source accepted: %s: %v", source, err)
		}
	}
}

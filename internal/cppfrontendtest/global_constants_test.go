package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const globalConstantsSource = `
function Evaluate(x:int64):int64 {
  let total=x+OFFSET;
  if(x==LOWER) { total=total+1; }
  if(uint64(x)==UPPER) { total=total+2; }
  for(let i=0;i<4;i++) {
    if(ENABLED && i<3) { total=total+i+int64(BYTE); }
  }
  { let OFFSET=5; total=total+OFFSET; }
  return total;
}
const OFFSET:int64=-17;
const ENABLED:boolean=true;
const BYTE:uint8=255;
const LOWER:int64=-9223372036854775808;
const UPPER:uint64=18446744073709551615;
function result():int64 { return Evaluate(5); }
`

func TestCPPFrontendGlobalConstantsDifferential(t *testing.T) {
	frontend := buildFrontend(t)
	options := sourcecompiler.Options{Frontend: frontend, Emit: "kir", Freestanding: true}
	encoded, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(globalConstantsSource))
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if len(module.Functions) != 2 || module.Functions[0].Name != "Evaluate" || module.Functions[1].Name != "result" {
		t.Fatalf("constants unexpectedly became runtime KIR functions: %+v", module.Functions)
	}
	options.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(globalConstantsSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		total := x - int64(17)
		if x == -9223372036854775808 {
			total++
		}
		if uint64(x) == 18446744073709551615 {
			total += 2
		}
		for i := int64(0); i < 3; i++ {
			total += i + int64(255)
		}
		return total + 5
	})
}

func TestCPPFrontendGlobalConstantsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, test := range []struct{ name, source string }{
		{"range", `const N:int8=128;function result():int64{return 0;}`},
		{"type", `const N:boolean=1;function result():int64{return 0;}`},
		{"runtime expression", `const N:int64=F();function F():int64{return 2;}function result():int64{return 0;}`},
		{"duplicate", `const N:int64=1;function N():int64{return 2;}function result():int64{return N;}`},
		{"call", `const N:int64=1;function result():int64{return N();}`},
		{"assignment", `const N:int64=1;function result():int64{N=2;return 0;}`},
		{"export", `export const N:int64=1;function result():int64{return 0;}`},
		{"callable", `const N:(x:int64)=>int64=F;function F(x:int64):int64{return x;}function result():int64{return 0;}`},
		{"entry", `const result:int64=1;`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp"}, strings.NewReader(test.source)); err == nil {
				t.Fatal("invalid module constant was accepted")
			}
		})
	}
}

func TestCPPFrontendGlobalConstantsLibrary(t *testing.T) {
	frontend := buildFrontend(t)
	source := `export function Shift(x:int64):int64{return Local()+x;}
function Local(x:int64=BIAS):int64{return x+BIAS;}
const BIAS:int64=BASE+1;const BASE:int64=6;`
	encoded, diagnostic, err := invokeLibrary(t, frontend, source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !module.Library || len(module.Exports) != 1 || len(module.Functions) != 3 {
		t.Fatalf("unexpected library KIR: %+v", module)
	}
	for _, function := range module.Functions {
		if function.Name == "BIAS" {
			t.Fatal("module constant became a runtime function")
		}
	}
	artifact, err := kir.EmitLibrary(module, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	library := filepath.Join(dir, "library.cpp")
	header := filepath.Join(dir, "library.hpp")
	client := filepath.Join(dir, "client.cpp")
	for path, data := range map[string][]byte{
		library: artifact.Source,
		header:  artifact.Header,
		client: []byte(`#include "library.hpp"
#include <iostream>
int main(){std::int64_t x;while(std::cin>>x)std::cout<<sample::Shift(x)<<'\n';}`),
	} {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintln(&want, x+14)
	}
	for _, optimization := range []string{"-O0", "-O2"} {
		binary := filepath.Join(dir, optimization[1:])
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		build := exec.CommandContext(ctx, "clang++", "-std=c++20", optimization, "-fsanitize=undefined", "-fno-sanitize-recover=all", library, client, "-o", binary)
		output, buildErr := build.CombinedOutput()
		if buildErr != nil {
			cancel()
			t.Fatalf("library build: %v %s", buildErr, output)
		}
		run := exec.CommandContext(ctx, binary)
		run.Stdin = strings.NewReader(input.String())
		output, runErr := run.CombinedOutput()
		cancel()
		if runErr != nil || string(output) != want.String() {
			t.Fatalf("library comparison %s: %v %s", optimization, runErr, output)
		}
	}
}

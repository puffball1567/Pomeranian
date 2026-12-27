package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const loopSource = `function Evaluate(x:int64):int64 {
 let n=x;if(n<0){n=0;}else if(n>12){n=12;}
 let i=0;let total=x;
 while(Below(i,n)) {
  i=i+1;
  if(i==3){continue;}
  if(i>=8){break;}
  let j=0;
  while(j<5) {
   j=j+1;
   if(j==2){continue;}else if(j==4){break;}
   {const delta=x+i+j;total=total+delta;}
  }
  if(x==7 && i==2){return total;}
 }
 return total+i;
}
function Below(i:int64,n:int64):boolean{return i<n;}
function result():int64{return Evaluate(5);}`

func loopOracle(x int64) int64 {
	n := x
	if n < 0 {
		n = 0
	} else if n > 12 {
		n = 12
	}
	var i int64
	total := x
	for i < n {
		i++
		if i == 3 {
			continue
		}
		if i >= 8 {
			break
		}
		for j := int64(1); j <= 5; j++ {
			if j == 2 {
				continue
			}
			if j == 4 {
				break
			}
			total += x + i + j
		}
		if x == 7 && i == 2 {
			return total
		}
	}
	return total + i
}

func TestCPPFrontendLoopDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, loopSource, loopOracle)
}

func checkScalarLoopDifferential(t *testing.T, source string, oracle func(int64) int64, frontendArgs ...string) {
	t.Helper()
	checkScalarLoopDifferentialRange(t, source, math.MinInt64, math.MaxInt64, oracle, frontendArgs...)
}

// checkScalarLoopDifferentialRange compares Evaluate(x) with oracle(x) for
// x in [low, high]: both bounds, their neighbours and -100..100. Signed
// overflow is undefined in C++, so the range must keep every signed
// operation of the program defined; the bounds should be the largest such
// values.
func checkScalarLoopDifferentialRange(t *testing.T, source string, low, high int64, oracle func(int64) int64, frontendArgs ...string) {
	t.Helper()
	frontend := buildFrontend(t)
	data, diagnostic, err := invoke(t, frontend, source, frontendArgs...)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(data)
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
	code = append(code, []byte("\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x)std::cout<<"+target+"(x)<<'\\n';}\n")...)
	checkNativeOwnerProgram(t, code)
	if low > -100 || high < 100 {
		t.Fatalf("input range [%d, %d] must contain -100..100", low, high)
	}
	values := []int64{low, low + 1, high - 1, high}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	var input, want strings.Builder
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintln(&want, oracle(x))
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "program.cpp")
	if err := os.WriteFile(path, code, 0600); err != nil {
		t.Fatal(err)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(dir, "program"+opt)
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", opt, "-fsanitize=undefined", "-fno-sanitize-recover=all", path, "-o", binary).CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("build: %v %s", err, out)
		}
		ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		cmd := exec.CommandContext(ctx, binary)
		cmd.Stdin = strings.NewReader(input.String())
		out, err = cmd.CombinedOutput()
		cancel()
		if err != nil || string(out) != want.String() {
			t.Fatalf("loop comparison: %v %s", err, out)
		}
	}
	t.Logf("%d loop inputs match handwritten Go at O0/O2 with UBSan", len(values))
}

func TestCPPFrontendLoopRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`break;return 0;`, `continue;return 0;`,
		`if(true){break;}return 0;`, `while(box(1)){break;}return 0;`,
		`while(false){return 1;}`, `while(true){break;return 1;}return 0;`,
		`while(true){continue;return 1;}return 0;`,
		`while(false){let x=1;}return x;`,
		`while(false){while(false){break;}continue;let x=1;}return 0;`,
		`while(false){if(true){break;}else{continue;}return 1;}return 0;`,
		`while(false){break;}break;return 0;`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid loop accepted: %s: %v", body, err)
		}
	}
}

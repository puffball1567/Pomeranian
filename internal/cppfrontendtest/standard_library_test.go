package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"
)

func standardNumericInputs() [][3]int64 {
	values := []int64{math.MinInt64, -10, -1, 0, 1, 10, math.MaxInt64}
	bounds := [][2]int64{{math.MinInt64, math.MaxInt64}, {10, -10}, {0, 0}, {-5, 5}}
	out := make([][3]int64, 0, len(values)*len(bounds)+256)
	for _, pair := range bounds {
		for _, value := range values {
			out = append(out, [3]int64{value, pair[0], pair[1]})
		}
	}
	rng := rand.New(rand.NewSource(70119))
	for i := 0; i < 256; i++ {
		out = append(out, [3]int64{int64(rng.Uint64()), int64(rng.Uint64()), int64(rng.Uint64())})
	}
	return out
}

func checkStandardNumeric(t *testing.T, modes []string) {
	t.Helper()
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `import { clamp as limit } from "std/numeric"
import { inRange } from "std/numeric"
function ClampResult(value:int64,lower:int64,upper:int64):int64{return limit(value,lower,upper);}
function RangeResult(value:int64,lower:int64,upper:int64):boolean{return inRange(value,lower,upper);}
function result():int64{return ClampResult(13,0,10);}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	symbols := make(map[string]string)
	stdlibClamp := 0
	stdlibRange := 0
	for _, fn := range m.Functions {
		symbols[fn.Name] = fn.Symbol
		if strings.HasSuffix(fn.Name, "_clamp") {
			stdlibClamp++
		}
		if strings.HasSuffix(fn.Name, "_inRange") {
			stdlibRange++
		}
	}
	if stdlibClamp != 1 || stdlibRange != 1 {
		t.Fatalf("repeated standard module import did not reuse one module: clamp=%d inRange=%d", stdlibClamp, stdlibRange)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	harness := fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t value,lower,upper;while(std::cin>>value>>lower>>upper){const auto bounded=%s(value,lower,upper);const auto inside=%s(value,lower,upper);std::cout<<bounded<<' '<<(inside?1:0)<<'\n';}}
`, symbols["ClampResult"], symbols["RangeResult"])
	var input, want strings.Builder
	for _, row := range standardNumericInputs() {
		fmt.Fprintln(&input, row[0], row[1], row[2])
		minimum, maximum := row[1], row[2]
		if minimum > maximum {
			minimum, maximum = maximum, minimum
		}
		bounded := row[0]
		if bounded < minimum {
			bounded = minimum
		} else if bounded > maximum {
			bounded = maximum
		}
		inside := row[0] >= minimum && row[0] <= maximum
		flag := 0
		if inside {
			flag = 1
		}
		fmt.Fprintf(&want, "%d %d\n", bounded, flag)
	}
	checkMapNativeModes(t, append(cpp, []byte(harness)...), input.String(), want.String(), modes)
	t.Logf("%d cases x two results x %d compiler modes compared with handwritten Go", len(standardNumericInputs()), len(modes))
}

func TestCPPFrontendStandardNumericDifferential(t *testing.T) {
	checkStandardNumeric(t, []string{"O0", "O2", "gcc"})
}

func TestCPPFrontendStandardNumericNativeMemory(t *testing.T) {
	checkStandardNumeric(t, []string{"asan", "lsan", "valgrind"})
}

func TestCPPFrontendStandardLibraryRejectsUnknownModule(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `import { value } from "std/unknown";function result():int64{return value();}`,
	})
	_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "supported standard module") {
		t.Fatalf("unknown standard module was not rejected clearly: %v", err)
	}
}

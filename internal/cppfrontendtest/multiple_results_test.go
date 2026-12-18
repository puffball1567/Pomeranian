package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendMultipleResultsDifferential(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `function Pair(value:int64):[int64,boolean]{return [value+1,value<0];}
function Evaluate(value:int64):int64{const [number,negative]=Pair(value);return number+(negative?10:0);}
function Direct(value:int64):int64{return Pair(value)[0];}
function result():int64{return Evaluate(4);}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	var evaluate, direct, pair string
	for _, fn := range module.Functions {
		if fn.Name == "Evaluate" {
			evaluate = fn.Symbol
		}
		if fn.Name == "Direct" {
			direct = fn.Symbol
		}
		if fn.Name == "Pair" {
			pair = fn.Symbol
		}
	}
	if evaluate == "" || direct == "" || pair == "" {
		t.Fatal("tuple test functions missing from checked KIR")
	}
	if strings.Count(string(data), `"target": "`+pair+`"`) != 2 {
		t.Fatal("destructuring or direct tuple access changed the number of call evaluations")
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	var input, want strings.Builder
	for value := int64(-8); value <= 8; value++ {
		fmt.Fprintln(&input, value)
		result := value + 1
		if value < 0 {
			result += 10
		}
		fmt.Fprintln(&want, result, value+1)
	}
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t value;while(std::cin>>value)std::cout<<%s(value)<<' '<<%s(value)<<'\\n';}\n", evaluate, direct)
	checkMapNativeModes(t, append(cpp, []byte(harness)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("17 inputs match the equivalent handwritten Go tuple-return implementation across Clang/GCC and memory-check modes")
}

func TestCPPFrontendMultipleResultsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function Pair():[int64,boolean]{return [1];}function result():int64{return 0;}`,
		`function Pair():[int64,boolean]{return [1,true,false];}function result():int64{return 0;}`,
		`function Pair():[int64,boolean]{return [true,1];}function result():int64{return 0;}`,
		`function Pair():[int64,boolean]{return [1,true];}function result():int64{return Pair()[2]?1:0;}`,
		`function Pair():[int64,boolean]{return [1,true];}function result():int64{let position=1;return Pair()[position]?1:0;}`,
		`function Pair():[int64,boolean]{return [1,true];}function result():int64{const [a,b,c]=Pair();return a;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Errorf("invalid tuple result accepted: %s: %v", source, err)
		}
	}
}

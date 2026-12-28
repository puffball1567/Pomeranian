package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"
)

const restWeightedSource = `export function weighted(seed:int64,...values:Array<int64>):int64{let total=seed;for(let i:int64=0;i<len(values);i++){total+=arrayRead(values,i).value*(i+1);}return total;}`

const variadicsSource = `import {weighted as weight} from "./weighted.kirsrc";
function collect(...values:Array<int64>):Array<int64>{return values;}
function forward(seed:int64,...values:Array<int64>):int64{return weight(seed,...values);}
function recurse(n:int64,...values:Array<int64>):int64{if(n==0){return weight(0,...values);}return recurse(n-1,...values);}
function words(...values:Array<string>):string{let text="";for(let i:int64=0;i<len(values);i++){text+=arrayRead(values,i).value;}return text;}
function any(...values:Array<boolean>):boolean{for(let i:int64=0;i<len(values);i++){if(arrayRead(values,i).value){return true;}}return false;}
function realSum(...values:Array<float64>):float64{let total:float64=0.0;for(let i:int64=0;i<len(values);i++){total+=arrayRead(values,i).value;}return total;}
function count(...values:Array<int64>):int64{return len(values);}
function mutate(...values:Array<int64>):int64{values=append(values,9);return len(values);}
function discard(...values:Array<string>):void{words(...values);}
function Evaluate(seed:int64):int64{
 const items:Array<int64> = [seed,seed+1,seed+2];const empty:Array<int64> = [];
 const picked=collect(seed,...items,seed+4);
 const texts:Array<string> = ["a\0b","0123456789abcdef0123456789abcdef0123456789abcdef"];
 const flags:Array<boolean> = [false,seed%2==0];
 const text=words("prefix",...texts,"suffix");discard(...texts);discard();
 return weight(seed)+weight(seed,1,2)+forward(seed,...empty,3,...items,4)+recurse(2,...items)
 +len(picked)*7+arrayRead(picked,4).value*2+mutate(...items)*11+len(items)*13+len(text)*17
 +(any(false,...flags)?19:0)+(any()?0:29)+(realSum(1.25,2.5)==3.75?23:0)+count(...[]);
}
function result():int64{return Evaluate(7);}`

func handwrittenRestWeighted(seed int64, values ...int64) int64 {
	for i, value := range values {
		seed += value * int64(i+1)
	}
	return seed
}

func handwrittenRestEvaluation(seed int64) int64 {
	items := []int64{seed, seed + 1, seed + 2}
	picked := append([]int64{seed}, items...)
	picked = append(picked, seed+4)
	forwarded := append([]int64{3}, items...)
	forwarded = append(forwarded, 4)
	mutated := append(append([]int64(nil), items...), 9)
	text := strings.Join([]string{"prefix", "a\x00b", strings.Repeat("0123456789abcdef", 3), "suffix"}, "")
	var flag int64
	if seed%2 == 0 {
		flag = 19
	}
	return handwrittenRestWeighted(seed) + handwrittenRestWeighted(seed, 1, 2) + handwrittenRestWeighted(seed, forwarded...) + handwrittenRestWeighted(0, items...) +
		int64(len(picked))*7 + picked[4]*2 + int64(len(mutated))*11 + int64(len(items))*13 + int64(len(text))*17 + flag + 29 + 23
}

func TestCPPFrontendVariadicsDifferential(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": variadicsSource, "weighted.kirsrc": restWeightedSource})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	var evaluate string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	if evaluate == "" || strings.Contains(string(data), "argument-spread") {
		t.Fatal("rest/spread normalization did not produce ordinary checked KIR")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t seed;while(std::cin>>seed){std::cout<<%s(seed)<<'\\n';}}\n", evaluate))...)
	seeds := []int64{-999, -1, 0, 1, 7, 42, 999}
	rng := rand.New(rand.NewSource(78641))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(2001)-1000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, handwrittenRestEvaluation(seed))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	if _, err := kir.EmitGo(m, "generated"); err == nil {
		t.Fatal("owning rest-array KIR unexpectedly accepted Go output")
	}
}

func TestCPPFrontendVariadicsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	cases := []struct{ source, diagnostic string }{
		{`function bad(...xs:Array<int64>,n:int64):int64{return n;}`, "rest parameter must be last"},
		{`function bad(...xs:int64):int64{return xs;}`, "named Array<T>"},
		{`function bad(...xs:Array<int64> = []):int64{return len(xs);}`, "cannot have a default"},
		{`function bad(n:int64=1,m:int64,...xs:Array<int64>):int64{return n;}`, "required parameter cannot follow a default"},
		{`function result():int64{let bad=(...xs:Array<int64>):int64=>len(xs);return 0;}`, "rest function values"},
		{`function bad(...this:Array<int64>):int64{return len(this);}`, "rest parameter cannot be a receiver"},
		{`function bad(...xs:Array<int64>):int64{return len(xs);}function bad(n:int64):int64{return n;}function result():int64{return bad(1);}`, "ambiguous function overload"},
		{`function count(...xs:Array<int64>):int64{return len(xs);}function result():int64{const f:(xs:Array<int64>)=>int64=count;return 0;}`, "rest function values"},
		{`function count(n:int64,...xs:Array<int64>):int64{return n;}function result():int64{return count();}`, "missing fixed argument"},
		{`function count(n:int64,...xs:Array<int64>):int64{return n;}function result():int64{const xs:Array<int64> = [1];return count(...xs);}`, "spread may only supply rest"},
		{`function fixed(n:int64):int64{return n;}function result():int64{const xs:Array<int64> = [1];return fixed(...xs);}`, "direct rest-parameter function"},
		{`function count(...xs:Array<int64>):int64{return len(xs);}function result():int64{return count("invalid");}`, "dynamic array element type mismatch"},
		{`function count(...xs:Array<int64>):int64{return len(xs);}function result():int64{const flags:Array<boolean> = [true];return count(...flags);}`, "array element type mismatch"},
		{`function count(...xs:Array<int64>):int64{return len(xs);}function result():int64{const xs:Array<int64> = [1];return count(xs);}`, "dynamic array element type mismatch"},
		{`function count(...xs:Array<uint8>):int64{return len(xs);}function result():int64{return count(256);}`, "out of range"},
	}
	for _, c := range cases {
		source := c.source
		if !strings.Contains(source, "function result") {
			source += `function result():int64{return 0;}`
		}
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, c.diagnostic) {
			t.Errorf("rejection = %v %q, want %q for %s", err, diagnostic, c.diagnostic, source)
		}
	}
}

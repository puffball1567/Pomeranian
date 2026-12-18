package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendFreestandingSwitch(t *testing.T) {
	frontend := buildFrontend(t)
	options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true, FreestandingMaxCallDepth: 2}
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(switchSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", switchOracle)
}

const freestandingSelectSource = `function Evaluate(x:int64):int64{
 let safe=x<0 ? x+1 : 9/(x+1);
 let chosen=x<0 ? max(x,min(-7,4,12)) : min(max(x,3,9),100);
 return safe+chosen;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendFreestandingSelectMinMax(t *testing.T) {
	frontend := buildFrontend(t)
	options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingSelectSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		var safe, chosen int64
		if x < 0 {
			safe = x + 1
			chosen = max(x, min(int64(-7), 4, 12))
		} else {
			safe = 9 / (x + 1)
			chosen = min(max(x, int64(3), 9), 100)
		}
		return safe + chosen
	})
}

const freestandingSelectArraySource = `function Evaluate(x:int64):int64{
 let left:[2]int64=[x,x+1];let right:[2]int64=[x+2,x+3];
 let chosen=x<0 ? left : right;chosen[0]+=2;
 return left[0]+right[0]+chosen[0]+chosen[1];
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendFreestandingSelectArray(t *testing.T) {
	frontend := buildFrontend(t)
	options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 2}
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingSelectArraySource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		left := [2]int64{x, x + 1}
		right := [2]int64{x + 2, x + 3}
		chosen := right
		if x < 0 {
			chosen = left
		}
		chosen[0] += 2
		return left[0] + right[0] + chosen[0] + chosen[1]
	})
}

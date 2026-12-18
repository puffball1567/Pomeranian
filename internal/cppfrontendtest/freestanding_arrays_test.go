package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendFreestandingArrays(t *testing.T) {
	frontend := buildFrontend(t)
	for _, test := range []struct {
		name, source string
		limit        uint64
	}{
		{"disabled", arraysSource, 0},
		{"over limit", arraysSource, 2},
		{"owning element", `function result():int64{let a:[2]string=["a","b"];return len(a);}`, 2},
		{"record element", `function result():int64{let a=[{x:1},{x:2}];return len(a);}`, 2},
		{"nested over limit", `function result():int64{let a:[2][3]int64=[[1,2,3],[4,5,6]];return a[1][2];}`, 5},
	} {
		t.Run(test.name, func(t *testing.T) {
			options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: test.limit}
			out, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(test.source))
			if err == nil || len(out) != 0 {
				t.Fatalf("unsupported freestanding source accepted: %v", err)
			}
		})
	}
	options := sourcecompiler.Options{Frontend: frontend, Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 3}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(arraysSource))
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil || module.Memory != "" || len(module.Functions) != 3 {
		t.Fatalf("invalid bounded array KIR: %v", err)
	}
	options.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(arraysSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_1", func(x int64) int64 {
		a := [3]int64{x, x + 1, x + 2}
		b := a
		b[1] = x * 2
		c := b
		c[0] += 7
		var total int64
		for i := range a {
			total += a[i] + b[i] + c[i]
		}
		return total
	})
}

func TestCPPFrontendFreestandingNestedArrays(t *testing.T) {
	const source = `function Evaluate(x:int64):int64{
 let a:[2][3]int64=[[x,x+1,x+2],[x+3,x+4,x+5]];
 let b=a;b[1]=[x+6,x+7,x+8];b[1][0]+=2;b[0][2]=x-3;
 return a[1][2]+b[1][0]+b[0][2]+len(a);
}function result():int64{return Evaluate(5);}`
	frontend := buildFrontend(t)
	options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 6}
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		a := [2][3]int64{{x, x + 1, x + 2}, {x + 3, x + 4, x + 5}}
		b := a
		b[1] = [3]int64{x + 6, x + 7, x + 8}
		b[1][0] += 2
		b[0][2] = x - 3
		return a[1][2] + b[1][0] + b[0][2] + int64(len(a))
	})
}

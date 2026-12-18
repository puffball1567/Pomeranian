package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const classConstantsFreestandingSource = `type Alias=Limits;
class Limits{static readonly count:uint8=3;static readonly values:[Alias.count]int64=[3,-7,9];}
type Row=[Limits.count]int64;
function Evaluate(x:int64):int64{let values:Row=Alias.values;values[1]+=x;return values[0]+values[1]+values[2]+Limits.values[1];}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendClassConstantsFreestanding(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 3, FreestandingMaxRecordFields: 1}
	data, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(classConstantsFreestandingSource))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil || m.Memory == kir.MemoryHosted {
		t.Fatalf("bounded constants require a nonallocating core: %v", err)
	}
	var target string
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			target = fn.Symbol
		}
		if strings.HasPrefix(fn.Name, "$class_static_") {
			t.Fatal("class constants introduced a runtime callable")
		}
	}
	if target == "" {
		t.Fatal("Evaluate missing")
	}
	opts.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(classConstantsFreestandingSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, target, func(x int64) int64 {
		original := [3]int64{3, -7, 9}
		values := original
		values[1] += x
		return values[0] + values[1] + values[2] + original[1]
	})
	opts.FreestandingMaxArrayElements = 2
	if out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(classConstantsFreestandingSource)); err == nil || len(out) != 0 {
		t.Fatalf("bounded constant profile accepted an excessive array shape: %v", err)
	}
}

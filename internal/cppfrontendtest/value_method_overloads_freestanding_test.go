package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendValueMethodOverloadsFreestanding(t *testing.T) {
	const source = `function Project(this:int64,delta:int64=this%5):int64{return this+delta;}
function Project(this:[2]int64):int64{return this[0]-this[1];}
function Evaluate(x:int64):int64{const n=x%31;const pair:[2]int64=[n,3];return n.Project()+pair.Project();}
function result():int64{return Evaluate(5);}`
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 2}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil || m.Memory != "" {
		t.Fatalf("unexpected hosted method lowering: %v", err)
	}
	var symbol string
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			symbol = fn.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("Evaluate missing")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, symbol, func(x int64) int64 {
		n := x % 31
		pair := methodOverloadPair{n, 3}
		return methodOverloadInt64(n).Project(n%5) + pair.Project(0)
	})
}

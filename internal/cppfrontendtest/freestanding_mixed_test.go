package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const freestandingMixedSource = `type Point={x:int64,y:int64};
type Bag={rows:[2]Point,bias:int64};
function Change(b:Bag):Bag{
 b.rows[1].x+=b.bias;
 b.rows[0]={x:b.rows[0].x+7,y:b.rows[0].y};
 return b;
}
function Evaluate(x:int64):int64{
 let initial:Bag={rows:[{x:x,y:x+1},{x:x+2,y:x+3}],bias:x};
 let b=initial;b.rows[0].y+=3;
 let c=Change(b);let copies:[2]Bag=[initial,c];
 copies[1].rows[1].y+=5;
 return initial.rows[0].x+b.rows[0].y+copies[0].rows[1].x+
   copies[1].rows[0].x+copies[1].rows[1].x+copies[1].rows[1].y;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendFreestandingMixedAggregates(t *testing.T) {
	frontend := buildFrontend(t)
	for _, test := range []struct {
		name    string
		arrays  uint64
		records uint64
	}{
		{"array cap disabled", 0, 5},
		{"record cap disabled", 2, 0},
		{"array cap too small", 1, 5},
		{"record cap too small", 2, 4},
	} {
		t.Run(test.name, func(t *testing.T) {
			options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true,
				FreestandingMaxArrayElements: test.arrays, FreestandingMaxRecordFields: test.records}
			out, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingMixedSource))
			if err == nil || len(out) != 0 {
				t.Fatalf("mixed aggregate accepted without both caps: %v", err)
			}
		})
	}
	options := sourcecompiler.Options{Frontend: frontend, Emit: "kir", Freestanding: true,
		FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: 5}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingMixedSource))
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil || module.Memory != "" || len(module.Functions) != 3 {
		t.Fatalf("invalid mixed aggregate KIR: %v", err)
	}
	options.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingMixedSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_1", func(x int64) int64 {
		type point struct{ x, y int64 }
		type bag struct {
			rows [2]point
			bias int64
		}
		initial := bag{rows: [2]point{{x, x + 1}, {x + 2, x + 3}}, bias: x}
		b := initial
		b.rows[0].y += 3
		c := b
		c.rows[1].x += c.bias
		c.rows[0] = point{x: c.rows[0].x + 7, y: c.rows[0].y}
		copies := [2]bag{initial, c}
		copies[1].rows[1].y += 5
		return initial.rows[0].x + b.rows[0].y + copies[0].rows[1].x +
			copies[1].rows[0].x + copies[1].rows[1].x + copies[1].rows[1].y
	})
}

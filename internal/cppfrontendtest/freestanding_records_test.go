package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const freestandingRecordSource = `type Point={x:int64,y:int64};
type Packet={point:Point,flag:boolean};
function Change(p:Point):Point{p.x+=3;return p;}
function Evaluate(x:int64):int64{
 let p:Point={x:x,y:x+1};let copy=p;copy.y+=2;
 let moved=Change(copy);let box:Packet={point:moved,flag:x<0};
 const before=box;
 box.point.x+=4;
 let total=p.x+copy.y+box.point.x;
 if(box.flag){total=total+1;}
 if(box==before){total=total+10;}
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendFreestandingRecords(t *testing.T) {
	frontend := buildFrontend(t)
	for _, test := range []struct {
		name, source string
		limit        uint64
	}{
		{"disabled", freestandingRecordSource, 0},
		{"over limit", freestandingRecordSource, 2},
		{"owned field", `function result():int64{let value={text:"x"};return 0;}`, 2},
		{"callback field", `function F():int64{return 1;}function result():int64{let value={callback:F};return 0;}`, 2},
		{"array field over record cap", `function result():int64{let value={items:[1,2]};return 0;}`, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			baseline := sourcecompiler.Options{Frontend: frontend, Emit: "kir"}
			if _, err := sourcecompiler.Generate(context.Background(), baseline, strings.NewReader(test.source)); err != nil {
				t.Fatalf("source rejected before freestanding profile: %v", err)
			}
			options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true, FreestandingMaxRecordFields: test.limit, FreestandingMaxArrayElements: 2}
			out, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(test.source))
			if err == nil || len(out) != 0 {
				t.Fatalf("unsupported freestanding record accepted: %v", err)
			}
		})
	}
	options := sourcecompiler.Options{Frontend: frontend, Emit: "kir", Freestanding: true, FreestandingMaxRecordFields: 3}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingRecordSource))
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil || module.Memory != "" || len(module.Functions) != 3 {
		t.Fatalf("invalid bounded record KIR: %v", err)
	}
	options.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingRecordSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_1", func(x int64) int64 {
		type point struct{ x, y int64 }
		p := point{x: x, y: x + 1}
		copy := p
		copy.y += 2
		moved := copy
		moved.x += 3
		box := struct {
			point point
			flag  bool
		}{point: moved, flag: x < 0}
		before := box
		box.point.x += 4
		total := p.x + copy.y + box.point.x
		if box.flag {
			total++
		}
		if box == before {
			total += 10
		}
		return total
	})
}

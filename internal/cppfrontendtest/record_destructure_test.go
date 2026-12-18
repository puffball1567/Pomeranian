package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const recordDestructureSource = `type RecordBox={x:int64;row:[2]int64;f:(v:int64)=>int64};
function Inc(v:int64):int64{return v+1;}
function Make(x:int64):RecordBox{return {x,row:[x,x+2],f:Inc};}
function Evaluate(x:int64):int64{
 const original=Make(x);
 let {row:copy,x:first,f}=original, extra=first+1;copy[0]+=7;
 const {x:one,x:two}=original;
 const {n}:{n:uint8}={n:7};const {}=original;
 let sum=0;for(let {x:i}=Make(0);i<3;i++){const {x:value}=Make(i);sum+=value;}
 const captured=():int64=>one+two;
 const extract=(v:RecordBox):int64=>{const {row}=v;return row[1];};
 {const {x:first}=Make(2);sum+=first;}
 return copy[0]+original.row[0]+f(first)+extra+int64(n)+sum+captured()+extract(original);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendRecordDestructureDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, recordDestructureSource, func(x int64) int64 {
		type box struct {
			x   int64
			row [2]int64
			f   func(int64) int64
		}
		makeBox := func(x int64) box { return box{x, [2]int64{x, x + 2}, func(v int64) int64 { return v + 1 }} }
		original := makeBox(x)
		copy, first, f := original.row, original.x, original.f
		extra := first + 1
		copy[0] += 7
		one, two := original.x, original.x
		var sum int64
		for i := makeBox(0).x; i < 3; i++ {
			sum += makeBox(i).x
		}
		captured := func() int64 { return one + two }
		extract := func(v box) int64 { row := v.row; return row[1] }
		{
			first := makeBox(2).x
			sum += first
		}
		return copy[0] + original.row[0] + f(first) + extra + 7 + sum + captured() + extract(original)
	})
}

func TestCPPFrontendRecordDestructureRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`const {}=1;`, `let {x}={y:1};`, `let {x,x}={x:1};`,
		`let {x:a,y:a}={x:1,y:2};`, `let {x}={x};`,
		`let x=1;{const {x}={x};}`, `const {x}={x:1};x=2;`,
		`const {row}={row:[1]};row[0]=2;`, `const {x}:{x:uint8}={x:256};`,
		`let {x:{y}}={x:1};`, `let {x=1}={x:2};`, `let {...rest,x}={x:1};`,
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid record pattern accepted: %s", body)
		}
	}
}

func TestCPPFrontendRecordDestructureSingleEvaluation(t *testing.T) {
	frontend := buildFrontend(t)
	out, diagnostic, err := invoke(t, frontend, `function Make():{x:int64;y:int64}{return {x:1,y:2};}function result():int64{const {x,y}=Make();return x+y;}`)
	if err != nil {
		t.Fatalf("%v %s", err, diagnostic)
	}
	m, err := kir.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Make" {
			symbol = f.Symbol
		}
	}
	if symbol == "" || strings.Count(string(out), `"target":"`+symbol+`"`) != 1 || strings.Contains(string(out), "record-pattern") {
		t.Fatal("record pattern did not evaluate source exactly once")
	}
}

func TestCPPFrontendRecordDestructureTraps(t *testing.T) {
	for _, body := range []string{`const {}={x:1/0};`, `const {x}={x:1,y:1/0};`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

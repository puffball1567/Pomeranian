package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const constantBoundsSource = `
type Row=[COUNT]int64;
const SEED:Row=repeat(7,COUNT);
const COUNT:uint8=3;const START:uint16=1;const DEPTH:uint32=2;
function Evaluate(x:int64):string{
 let rows=repeat({data:[x,x+1],label:formatInteger(x)},COUNT);
 const saved=rows;rows[0].data[0]+=4;rows[0].label+="!";
 const cut=slice(rows,START,uint64(COUNT));
 const cube=repeat(repeat([x,x+2],uint8(1)),START+uint16(1));
 const flattened=flat(cube,DEPTH);
 const pure=repeat(x,len(slice("abcd",1,3))+int64({n:uint8(1)}.n));
 const lazy=repeat(x,true?2:1/0);
 const wrapped=repeat(x,uint8(uint8(255)+uint8(2)));
 const sorted=repeat(x,toSorted([3,1,2])[0]);
 const empty=slice(rows,COUNT,COUNT);
 return §${rows[0].data[0]}|${saved[0].data[0]}|${rows[0].label}|${cut[1].label}|${flattened[3]}|${len(pure)}|${len(lazy)}|${len(wrapped)}|${len(sorted)}|${len(empty)}|${SEED[2]}§;
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendConstantBoundsDifferential(t *testing.T) {
	checkTemplateOutput(t, templateSource(constantBoundsSource), func(x int64) string {
		type record struct {
			data  [2]int64
			label string
		}
		value := record{[2]int64{x, x + 1}, fmt.Sprint(x)}
		rows := [3]record{value, value, value}
		saved := rows
		rows[0].data[0] += 4
		rows[0].label += "!"
		cut := [2]record{rows[1], rows[2]}
		cube := [2][1][2]int64{{{x, x + 2}}, {{x, x + 2}}}
		var flattened [4]int64
		n := 0
		for _, plane := range cube {
			for _, row := range plane {
				for _, v := range row {
					flattened[n] = v
					n++
				}
			}
		}
		return fmt.Sprintf("%d|%d|%s|%s|%d|3|2|1|1|0|7", rows[0].data[0], saved[0].data[0], rows[0].label, cut[1].label, flattened[3])
	}, false)
}

func TestCPPFrontendConstantBoundsEvaluationOrder(t *testing.T) {
	source := templateSource(`import cpp {Reset,Calls,Add} from "demo";
const ZERO:uint8=0;const TWO:uint16=2;
function Evaluate(x:int64):string{
 Reset();const empty=repeat(Add(uint64(x),1),ZERO);
 const cut=slice([Add(2,3),Add(4,5)],ZERO,ZERO);
 const repeated=repeat(Add(uint64(x),2),TWO);
 const flattened=flat([[[Add(6,7)]]],uint8(1)+uint8(1));
 return §${Calls()}|${len(empty)}|${len(cut)}|${repeated[1]}|${flattened[0]}§;
}function result():int64{return len(Evaluate(5));}`)
	checkTemplateOutput(t, source, func(x int64) string {
		calls := 0
		add := func(a, b uint64) uint64 { calls++; return a + b }
		_ = add(uint64(x), 1)
		_ = [2]uint64{add(2, 3), add(4, 5)}
		value := add(uint64(x), 2)
		repeated := [2]uint64{value, value}
		flattened := [1]uint64{add(6, 7)}
		return fmt.Sprintf("%d|0|0|%d|%d", calls, repeated[1], flattened[0])
	}, true)
}

func TestCPPFrontendConstantBoundsRejections(t *testing.T) {
	for _, body := range []string{
		`repeat(1,x);`, `const n=2;repeat(1,n);`, `repeat(1,Value());`,
		`repeat(1,true?2:Value());`, `repeat(1,true?2:x);`,
		`repeat(1,(true||Value()>0)?2:3);`, `repeat(1,len([Value()]));`,
		`repeat(1,len(repeat(Value(),0)));`, `repeat(1,1/0);`,
		`repeat(1,-(1+1));`, `repeat(1,uint64(18446744073709551615));`,
		`repeat(1,uint16(4096)+uint16(1));`, `repeat(1,"2");`,
		`repeat(1,true);`, `repeat(1,len(repeat(1,4096))+1);`,
		`slice([1,2],uint8(2),uint8(1));`, `slice([1,2],0,1+2);`,
		`slice([1,2],0,true?1:Value());`, `flat([[[1]]],uint8(0));`,
		`flat([[[1]]],uint8(8));`, `flat([[[1]]],true?2:Value());`,
		`repeat(1,true?2:"bad");`,
	} {
		out, d, err := invoke(t, buildFrontend(t), `function Value():int64{return 1;}function result(x:int64=0):int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid constant bound accepted: %s (%s)", body, d)
		}
	}
}

func TestCPPFrontendConstantBoundsWidths(t *testing.T) {
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		source := `const N:` + typ + `=2;function result():int64{
			const a=repeat(7,N);
			const sliced=slice(a,` + typ + `(1),N);
			const flattened=flat([[[1]]],N);
			return sliced[0]+flattened[0];
		}`
		out, d, err := invoke(t, buildFrontend(t), source)
		if err != nil {
			t.Fatalf("%s: %v %s", typ, err, d)
		}
		module, err := kir.Decode(out)
		if err != nil {
			t.Fatal(err)
		}
		if len(module.Functions) != 1 || len(module.Functions[0].Body) != 4 {
			t.Fatalf("%s: unexpected KIR body for the three bound checks", typ)
		}
		body := module.Functions[0].Body
		for _, check := range []struct {
			value  *kir.Expression
			op     string
			bounds []string
		}{
			{body[0].Value, "array-repeat", []string{"2"}},
			{body[1].Value, "array-slice", []string{"1", "2"}},
		} {
			if check.value == nil || check.value.Op != check.op || len(check.value.Arguments) != len(check.bounds)+1 {
				t.Fatalf("%s: missing %s in the decoded KIR", typ, check.op)
			}
			for i, want := range check.bounds {
				bound := check.value.Arguments[i+1]
				if bound.Op != "constant" || bound.Type != kir.TypeI64 || bound.Value != want {
					t.Errorf("%s %s bound %d: got %+v, want i64 constant %s", typ, check.op, i, bound, want)
				}
			}
		}
		if flat := body[2].Value; flat == nil || flat.Op != "array-flat" || flat.Type != kir.ArrayType(1, kir.TypeI32) {
			t.Errorf("%s: depth did not fold to a single int32 dimension: %+v", typ, flat)
		}
		if _, err := kir.EmitCPP(module); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCPPFrontendConstantBoundsFreestanding(t *testing.T) {
	const source = `const N:uint16=3;const D:uint8=2;
function Evaluate(x:int64):int64{
 const rows=repeat([x,x+1],N);
 const part=slice(rows,uint8(1),N);
 const values=flat([part],D);
 const capacity=repeat(x,uint16(4095)+uint16(1));
 return values[0]+values[3]+slice(capacity,uint64(4095),uint64(4096))[0];
}function result():int64{return Evaluate(5);}`
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 4096}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		rows := [3][2]int64{{x, x + 1}, {x, x + 1}, {x, x + 1}}
		part := [2][2]int64{rows[1], rows[2]}
		values := [4]int64{part[0][0], part[0][1], part[1][0], part[1][1]}
		var capacity [4096]int64
		for i := range capacity {
			capacity[i] = x
		}
		return values[0] + values[3] + capacity[4095]
	})
}

func TestCPPFrontendConstantBoundsTraps(t *testing.T) {
	for _, body := range []string{`repeat(1/0,ZERO);`, `slice([1,1/0],ZERO,ZERO);`, `flat([[[1/0]]],uint8(1)+uint8(1));`} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, `const ZERO:uint8=0;function result():int64{`+body+`return 0;}`)
		})
	}
}

func TestCPPFrontendConstantBoundsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{templateSource(constantBoundsSource), false},
		{`function F():int64{return 1;}function result():int64{repeat(1,true?2:F());return 0;}`, true},
		{`function result():int64{repeat(1,1/0);return 0;}`, true},
		{`function result():int64{flat([[[1]]],uint64(8));return 0;}`, true},
	})
}

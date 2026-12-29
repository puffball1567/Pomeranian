package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const recordSpreadSource = `function Plus(v:int64):int64{return v+1;}
function Copy(r:{value:int64}):{value:int64}{return {...r};}
function Evaluate(x:int64):int64{
 const base={value:x,rows:[x,x+1]};let updated={...base,value:x+2,tag:true};
 updated.rows[0]=99;assert(base.rows[0]==x);assert(updated.value==x+2);assert(updated.tag);
 const merged={value:7,...base,...{value:x+3},last:x+4};assert(merged.value==x+3);
 const changed={...base,value:"text"};assert(changed.value=="text");assert(changed.rows==base.rows);
 const restored={value:"discarded",...Copy({value:x})};assert(restored.value==x);
 const empty={...{}};const only={...empty,...empty,value:x};
 const flag=true;const shorthand={...only,flag};assert(shorthand.flag);
 const strings={name:"a",rows:["b","c"]};let texts={...strings,name:"z"};texts.rows[0]="new";assert(strings.rows[0]=="b");
 const nested={child:{value:x},f:Plus};let object={...nested};object.child.value=9;assert(nested.child.value==x);assert(object.f(x)==x+1);
 const narrow={byte:uint8(1)};const byte:{byte:uint8}={...narrow,byte:uint8(2)};assert(byte.byte==uint8(2));
 const add=(v:int64):{value:int64,rows:[2]int64}=>({...base,value:v});const inputs:int64[2]=[1,2];const mapped=map(inputs,add);assert(mapped[1].rows==base.rows);
 const {value,...rest}={...base,value:x+5};assert(rest.rows==base.rows);
 const arr=[{...only},{...Copy({value:x+1})}];
 return updated.value+merged.value+merged.last+restored.value+shorthand.value+value+arr[1].value;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendRecordSpreadDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, recordSpreadSource, func(x int64) int64 {
		type row struct {
			value int64
			rows  [2]int64
		}
		base := row{x, [2]int64{x, x + 1}}
		updated := base
		updated.value = x + 2
		updated.rows[0] = 99
		merged := base
		merged.value = x + 3
		return updated.value + merged.value + (x + 4) + x + x + (x + 5) + (x + 1)
	})
}

func TestCPPFrontendRecordSpreadRejections(t *testing.T) {
	for _, body := range []string{
		`const a={...1};`, `const a={...[1]};`, `const a={..."text"};`, `const a={...};`,
		`const a={value:1,value:2,...{}};`, `const a:{value:int64}={...{value:true}};`,
		`const a:{byte:uint8}={...{byte:uint8(1)},byte:2};`, `const a={...{value:1}};a.value=2;`,
		`const a={...{value:1}};a.missing=2;`, `const a={...{value:null}};`,
		`const a={...{rows:repeat(1,4096)},extra:1};`, `({...{value:1}});`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid record spread: %s", body)
		}
	}
}

func TestCPPFrontendRecordSpreadEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Value():int64{return 1;}
 function Source():{value:int64}{return {value:2};}
 function result():int64{const a={value:Value(),...Source(),value:Value()};return a.value;}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 3 || !strings.Contains(string(out), `"op":"record-merge"`) {
		t.Fatalf("spread calls lost/duplicated: %v %s", e, d)
	}
}

func TestCPPFrontendRecordSpreadTraps(t *testing.T) {
	for _, body := range []string{
		`const a={value:1/0,...{value:1}};`, `const a={...{value:1/0},value:1};`,
		`const values:[0]{value:int64}=[];let i=0;const a={...values[i],value:1};`,
		`const cb:()=>{}=null;const a={...cb(),value:1};`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

func TestCPPFrontendRecordSpreadLimits(t *testing.T) {
	for _, count := range []int{64, 65} {
		var first, second []string
		for i := 0; i < count; i++ {
			field := fmt.Sprintf("f%d:%d", i, i)
			if i < 32 {
				first = append(first, field)
			} else {
				second = append(second, field)
			}
		}
		source := `function result():int64{const a={...{` + strings.Join(first, ",") + `},...{` + strings.Join(second, ",") + `}};return a.f0;}`
		out, d, e := invoke(t, buildFrontend(t), source)
		if count == 64 && (e != nil || len(out) == 0) {
			t.Fatalf("64 fields rejected: %v %s", e, d)
		}
		if count == 65 && (e == nil || len(out) != 0 || d == "") {
			t.Fatal("65 merged fields accepted")
		}
	}
}

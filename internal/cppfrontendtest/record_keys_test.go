package cppfrontendtest

import (
	"strings"
	"testing"
)

const recordKeysSource = `function Plus(x:int64):int64{return x+1;}
function Evaluate(x:int64):int64{
 let r={value:x,child:{rows:[x,x+1]},flag:false,text:"a",cb:Plus};
 r["value"]+=2;++r['value'];r[("value")]--;
 r["child"]["rows"][1]+=3;
 r["flag"]||=true;r["flag"]&&=false;assert(!r.flag);
 r["flag"]&&=(1/0==0);assert(!r.flag);
 r["text"]+="b";assert(r.text=="ab");
 assert(r["cb"](x)==x+1);
 const copy={...r};r["child"].rows[0]=9;assert(copy.child.rows[0]==x);
 let records=[copy,r];records[0]["value"]+=4;
 assert(records[0].value==x+6);assert(copy.value==x+2);
 const key=(v:{value:int64}):int64=>v["value"];
 assert(key({value:x})==x);
 return records[0]["value"]+copy["child"]["rows"][1]+r["\x76alue"];
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendRecordKeysDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, recordKeysSource, func(x int64) int64 {
		type child struct{ rows [2]int64 }
		type record struct {
			value int64
			child child
		}
		r := record{x, child{[2]int64{x, x + 1}}}
		r.value += 2
		r.value++
		r.value--
		r.child.rows[1] += 3
		copy := r
		r.child.rows[0] = 9
		records := [2]record{copy, r}
		records[0].value += 4
		return records[0].value + copy.child.rows[1] + r.value
	})
}

func TestCPPFrontendRecordKeysRejections(t *testing.T) {
	for _, body := range []string{
		`let r={value:1};const key="value";const v=r[key];`,
		`let r={value:1};const key="value";r[key]=2;`,
		`let r={value:1};r["missing"]=2;`, `const r={value:1};r["value"]++;`,
		`let r={value:1};r["value"]="bad";`, `let r={value:1};const v=r["value"+""];`,
		`let r={value:1};const v=r["bad-key"];`, `let r={value:1};const v=r["value\0"];`,
		`let r=[1];r["value"]=2;`, `const v="text"["value"];`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid record key accepted: %s", body)
		}
	}
}

func TestCPPFrontendRecordKeysSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Index():int64{return 0;}
 function Value():int64{return 3;}
 function Source():{value:int64}{return {value:1};}
 function result():int64{let rows=[{value:2}];rows[Index()]["value"]+=Value();return rows[0]["value"]+Source()["value"];}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 3 {
		t.Fatalf("selectors/source/RHS calls lost or duplicated: %v %s", e, d)
	}
}

func TestCPPFrontendRecordKeysTraps(t *testing.T) {
	for _, body := range []string{
		`let a=[{value:1}];let i=2;a[i]["value"]+=1;`,
		`let a={rows:[1]};let i=2;a["rows"][i]=1;`,
		`const cb:()=>int64=null;const a={cb};const v=a["cb"]();`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

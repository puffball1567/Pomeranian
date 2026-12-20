package cppfrontendtest

import (
	"strings"
	"testing"
)

const stringRangeSource = `function First(text:string):int64{
 for(const value of text){return int64(value);}return -1;
}
function Evaluate(x:int64):int64{
 let text=stringFromBytes([uint8(x)])+"\0\xff日本";const original=text;let total=0;
 for(let [i,value] of text.entries()){
  text="changed";if(value==uint8(0)){continue;}if(i>6){break;}
  value+=uint8(1);i+=2;total+=int64(value)*i;
 }
 for(const part of [original,"",text]){for(const value of part){total+=int64(value);}}
 for(const [i,v] of "".entries()){trap();}
 for(const v of ""){trap();}
 const entries=original.entries();
 if(len(entries)!=len(original)){return -1;}
 return total+First(original)+First("");
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringRangeDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringRangeSource, func(x int64) int64 {
		text := string([]byte{byte(x)}) + "\x00\xff日本"
		original := text
		var total int64
		// Source strings iterate bytes, not Go's UTF-8 rune range.
		snapshot := text
		for i := 0; i < len(snapshot); i++ {
			value := snapshot[i]
			text = "changed"
			if value == 0 {
				continue
			}
			if i > 6 {
				break
			}
			value++
			total += int64(value) * int64(i+2)
		}
		for _, part := range []string{original, "", text} {
			for i := 0; i < len(part); i++ {
				total += int64(part[i])
			}
		}
		return total + int64(original[0]) - 1
	})
}

func TestCPPFrontendStringRangeRejections(t *testing.T) {
	for _, body := range []string{
		`for(const v of "a"){v++;}`, `for(const [i,v] of "a".entries()){i++;}`,
		`for(const [i,v] of "a".entries()){v++;}`, `for(const v of "a"){}return int64(v);`,
		`for(const [i,v] of "a"){}`, `for(const [i,v] of "a".entries(1)){}`,
		`for(const [i,{v}] of "a".entries()){}`, `const e="a".entries(1);`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
}

func TestCPPFrontendStringRangeSingleEvaluation(t *testing.T) {
	for _, loop := range []string{`for(const v of Text()){total+=int64(v);}`, `for(const [i,v] of Text().entries()){total+=i+int64(v);}`} {
		out, d, e := invoke(t, buildFrontend(t), `function Text():string{return "abc";}function result():int64{let total=0;`+loop+`return total;}`)
		if e != nil || strings.Count(string(out), `"op":"call"`) != 1 {
			t.Fatalf("snapshot: %v %s", e, d)
		}
	}
}

package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const patternRangeSource = `function Rows(x:int64):[2][2]int64{return [[x,x+1],[x+2,x+3]];}
function First(x:int64):int64{for(const [a,b] of Rows(x)){return a+b;}return 0;}
function Evaluate(x:int64):int64{
 let rows=Rows(x);let total:int64=0;
 for(let [a,b] of rows){rows[1][0]=77;a++;total+=a+b;}
 for(const [,last,] of rows){total+=last;}
 for(let [i,[a,b]] of Rows(x).entries()){i+=2;a++;total+=i+a+b;}
 for(const [i,{p:{x:value},row:[first]}] of [{p:{x},row:[x+1]},{p:{x:x+2},row:[x+3]}].entries()){
  if(i==0){continue;}total+=value+first;
 }
 for(const [{x:value}] of [[{x}],[{x:x+1}]]){total+=value;break;}
 for(const [] of Rows(x)){total++;}
 const empty:[0][2]int64=[];for(const [a,b] of empty){total+=a+b;}
 return total+First(x)+rows[1][0];
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendPatternRangeDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, patternRangeSource, func(x int64) int64 {
		rowsOf := func(x int64) [2][2]int64 { return [2][2]int64{{x, x + 1}, {x + 2, x + 3}} }
		rows := rowsOf(x)
		var total int64
		for _, row := range rows {
			a, b := row[0], row[1]
			rows[1][0] = 77
			a++
			total += a + b
		}
		for _, row := range rows {
			total += row[1]
		}
		for index, row := range rowsOf(x) {
			i, a, b := int64(index), row[0], row[1]
			i += 2
			a++
			total += i + a + b
		}
		type point struct{ x int64 }
		type rec struct {
			p   point
			row [1]int64
		}
		for i, r := range [2]rec{{point{x}, [1]int64{x + 1}}, {point{x + 2}, [1]int64{x + 3}}} {
			if i == 0 {
				continue
			}
			total += r.p.x + r.row[0]
		}
		for _, row := range [2][1]point{{{x}}, {{x + 1}}} {
			total += row[0].x
			break
		}
		for range rowsOf(x) {
			total++
		}
		first := func(x int64) int64 {
			for _, r := range rowsOf(x) {
				return r[0] + r[1]
			}
			return 0
		}
		return total + first(x) + rows[1][0]
	})
}

func TestCPPFrontendPatternRangeRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`for(const [] of [1]){}`, `for(const [a,b] of [[1]]){}`,
		`for(const [a,a] of [[1,2]]){}`, `for(const [a] of [[1]]){a=2;}`,
		`for(const [a] of [[1]]){}let x=a;`,
		`for(const [i,[a]] of [1].entries()){}`,
		`for(const [i,{x:i}] of [{x:1}].entries()){}`,
		`for(const [i,[]] of [1].entries()){}`, `for(const [i,[a]] of [[1]].entries()){i++;}`,
		`for(const [i,[a]] of [[1]].entries()){a++;}`,
		`const empty:[0][1]int64=[];for(const [a,b] of empty){}`,
		`for(const [[a=1]] of [[[1]]]){}`,
	} {
		out, d, e := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid pattern range accepted: %s", body)
		}
	}
}

func TestCPPFrontendPatternRangeSingleEvaluation(t *testing.T) {
	frontend := buildFrontend(t)
	for _, suffix := range []string{"", ".entries()"} {
		pattern := "[a,b]"
		if suffix != "" {
			pattern = "[i,[a,b]]"
		}
		out, d, e := invoke(t, frontend, `function Rows():[1][2]int64{return [[1,2]];}function result():int64{let sum=0;for(const `+pattern+` of Rows()`+suffix+`){sum+=a+b;}return sum;}`)
		if e != nil {
			t.Fatalf("%v %s", e, d)
		}
		m, e := kir.Decode(out)
		if e != nil {
			t.Fatal(e)
		}
		symbol := ""
		for _, f := range m.Functions {
			if f.Name == "Rows" {
				symbol = f.Symbol
			}
		}
		if symbol == "" || strings.Count(string(out), `"target":"`+symbol+`"`) != 1 {
			t.Fatal("range source must evaluate once")
		}
	}
}

func TestCPPFrontendPatternRangeTraps(t *testing.T) {
	for _, loop := range []string{`for(const [] of [[1/0]]){}`, `for(const [i,[]] of [[1/0]].entries()){}`} {
		t.Run(loop, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+loop+`return 0;}`) })
	}
}

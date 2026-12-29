package cppfrontendtest

import (
	"strings"
	"testing"
)

const nestedPatternsSource = `function Evaluate(x:int64):int64{
 const source={point:{x,y:x+1},rows:[[x,x+2],[x+3,x+4]]};
 let {point:{x:a,y:b},rows:[row,[c,,]]}=source;
 row[0]+=5;
 const [{point:{x:d}},,{point:{y:e}}]=[source,source,source];
 ({point:{x:a,y:b}}={point:{x:b,y:a}});
 [[a,b]]=[[b,a]];
 let sum=0;for(let {point:{x:value},rows:[[first]]} of [source,source]){value++;sum+=value+first;}
 const saved=c;const captured=():int64=>saved+d+e;
 const {n:[small]}:{n:[1]uint8}={n:[7]};
 const {point:{},rows:[]}=source;
 return a+b+c+d+e+row[0]+source.rows[0][0]+sum+captured()+int64(small);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendNestedPatternsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, nestedPatternsSource, func(x int64) int64 {
		type point struct{ x, y int64 }
		type value struct {
			point point
			rows  [2][2]int64
		}
		source := value{point{x, x + 1}, [2][2]int64{{x, x + 2}, {x + 3, x + 4}}}
		a, b, row, c := source.point.x, source.point.y, source.rows[0], source.rows[1][0]
		row[0] += 5
		table := [3]value{source, source, source}
		d, e := table[0].point.x, table[2].point.y
		a, b = b, a
		a, b = b, a
		var sum int64
		for _, v := range [2]value{source, source} {
			value, first := v.point.x, v.rows[0][0]
			value++
			sum += value + first
		}
		captured := func() int64 { return c + d + e }
		return a + b + c + d + e + row[0] + source.rows[0][0] + sum + captured() + 7
	})
}

func TestCPPFrontendNestedPatternsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let [[x]]=[1];`, `let {x:[y]}={x:1};`, `let [{x}]=[1];`,
		`let {x:{y}}={x:{z:1}};`, `let [[x,y]]=[[1]];`,
		`let {a:{x},b:{x}}={a:{x:1},b:{x:2}};`, `let {p:{x}}={p:{x}};`,
		`const {p:[x]}={p:[1]};x=2;`, `let x="bad";({p:[x]}={p:[1]});`,
		`for(const {p:{x}} of [{p:{x:1}}]){x=2;}`,
		`let {p:[x=1]}={p:[2]};`, `let {p:{...x}}={p:1};`,
	} {
		out, d, e := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid nested pattern: %s", body)
		}
	}
	// Excessive syntax depth must be rejected before type construction.
	source := `function result():int64{const ` + strings.Repeat("[", 34) + "x" + strings.Repeat("]", 34) + `=1;return 0;}`
	out, d, e := invoke(t, frontend, source)
	if e == nil || len(out) != 0 || !strings.Contains(d, "nesting") {
		t.Fatalf("depth guard: %v %s", e, d)
	}
}

func TestCPPFrontendNestedPatternsTraps(t *testing.T) {
	for _, body := range []string{`const {p:{}}={p:{x:1/0}};`, `const [[x]]=[[1,1/0]];`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

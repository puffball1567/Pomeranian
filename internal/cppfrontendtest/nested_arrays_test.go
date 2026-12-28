package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const nestedArraysSource = `function Change(a:[2][2]int64):[2][2]int64{a[1][0]+=7;return a;}
function Index(x:int64):int64{return x&1;}
function Evaluate(x:int64):int64{
 let a:[2][2]int64=[[x,x+1],[x+2,x+3]];let b=a;
 b[0]=[x*2,x*3];const c=Change(b);a[1]=c[0];
 for(let i=0;i<4;++i,a[Index(i)][Index(i+1)]++){
  a[Index(i)][Index(i+1)]+=3;--a[Index(i)][Index(i+1)];
 }
 const empty:[2][0]int8=[[],[]];
 const deep:[1][1][1][1][1][1][1][1]boolean=[[[[[[[[true]]]]]]]];
 let cube=[a,b,c];cube[1][0]=a[1];cube[2][1][0]=x;
 const chosen=x<0?a:b;
 return cube[0][0][0]+cube[0][1][1]+cube[1][0][1]+cube[2][1][0]+chosen[1][0]+len(empty[0])+(deep[0][0][0][0][0][0][0][0]?1:0);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendNestedArraysDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, nestedArraysSource, func(x int64) int64 {
		a := [2][2]int64{{x, x + 1}, {x + 2, x + 3}}
		b := a
		b[0] = [2]int64{x * 2, x * 3}
		change := func(a [2][2]int64) [2][2]int64 { a[1][0] += 7; return a }
		c := change(b)
		a[1] = c[0]
		for i := 0; i < 4; {
			a[i&1][(i+1)&1] += 3
			a[i&1][(i+1)&1]--
			i++
			a[i&1][(i+1)&1]++
		}
		cube := [3][2][2]int64{a, b, c}
		cube[1][0] = a[1]
		cube[2][1][0] = x
		chosen := b
		if x < 0 {
			chosen = a
		}
		return cube[0][0][0] + cube[0][1][1] + cube[1][0][1] + cube[2][1][0] + chosen[1][0] + 1
	})
}

func nestedArrayWidth[T fixedInteger](t *testing.T, name string) {
	source := fmt.Sprintf(`function Evaluate(x:int64):int64{
 let a:[1][1][1]%s=[[[%s(x)]]];
 a[0][0][0]+=3;a[0][0][0]*=5;a[0][0][0]-=7;a[0][0][0]/=3;a[0][0][0]%%=11;
 a[0][0][0]^=5;a[0][0][0]|=2;a[0][0][0]&=31;a[0][0][0]<<=uint8(2);a[0][0][0]>>=uint64(1);
 ++a[0][0][0];a[0][0][0]++;--a[0][0][0];a[0][0][0]--;
 return int64(a[0][0][0]);}function result():int64{return Evaluate(5);}`, name, name)
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		a := [1][1][1]T{{{T(x)}}}
		a[0][0][0] += 3
		a[0][0][0] *= 5
		a[0][0][0] -= 7
		a[0][0][0] /= 3
		a[0][0][0] %= 11
		a[0][0][0] ^= 5
		a[0][0][0] |= 2
		a[0][0][0] &= 31
		a[0][0][0] <<= uint8(2)
		a[0][0][0] >>= uint64(1)
		a[0][0][0]++
		a[0][0][0]++
		a[0][0][0]--
		a[0][0][0]--
		return int64(a[0][0][0])
	})
}

func TestCPPFrontendNestedArrayWidths(t *testing.T) {
	t.Run("int8", func(t *testing.T) { nestedArrayWidth[int8](t, "int8") })
	t.Run("int16", func(t *testing.T) { nestedArrayWidth[int16](t, "int16") })
	t.Run("int32", func(t *testing.T) { nestedArrayWidth[int32](t, "int32") })
	t.Run("int64", func(t *testing.T) { nestedArrayWidth[int64](t, "int64") })
	t.Run("uint8", func(t *testing.T) { nestedArrayWidth[uint8](t, "uint8") })
	t.Run("uint16", func(t *testing.T) { nestedArrayWidth[uint16](t, "uint16") })
	t.Run("uint32", func(t *testing.T) { nestedArrayWidth[uint32](t, "uint32") })
	t.Run("uint64", func(t *testing.T) { nestedArrayWidth[uint64](t, "uint64") })
}

func TestCPPFrontendNestedArrayRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let a=[[1],[true]];`, `let a:[1][1]int8=[[128]];`,
		`let a=[[1]];a[0]=[2,3];`, `let a=[[1]];a[0][0]="bad";`,
		`let a=[[1]];a[0][1]=2;`, `let a=[[1]];a[0][-1]++;`,
		`let a=[[1]];a[0][false]=2;`, `let a=[[1]];a[0][0][0]=2;`,
		`const a=[[1]];++a[0][0];`, `let a=[[1]];a[0]+=1;`,
		`let a:[1][1][1][1][1][1][1][1][1]int8=[];`,
		`let a:[4096][2]int8=[];`, `let a:[4096][2][0]int8=[];`,
		`let a=[[1]];a[0][0]<<=-1;`, `a[0][0]=2;let a=[[1]];`,
		`let a=[[1]];let b=a[0][0][0];`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"return 0;}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid nested array accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendNestedArrayTraps(t *testing.T) {
	for _, body := range []string{
		`let a=[[1]];let i=1;return a[0][i];`,
		`let a=[[1]];let i=-1;a[0][i]=2;return 0;`,
		`let a=[[1]];let i=1;++a[0][i];return 0;`,
		`let a=[[1]];a[0][0]/=0;return 0;`,
		`let a=[[1]];let i=1;a[i]=[2];return 0;`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, "function result():int64{"+body+"}") })
	}
}

func TestCPPFrontendNestedArrayShapeLimits(t *testing.T) {
	frontend := buildFrontend(t)
	for _, shape := range []string{"[64][64]int8", "[4096][0]int8", "[1][1][1][1][1][1][1][1]boolean"} {
		source := "function Probe(a:" + shape + "):int64{return len(a);}function result():int64{return 0;}"
		out, diagnostic, err := invoke(t, frontend, source)
		if err != nil {
			t.Fatalf("valid shape %s: %v %s", shape, err, diagnostic)
		}
		if _, err := kir.Decode(out); err != nil {
			t.Fatalf("shape %s emitted invalid KIR: %v", shape, err)
		}
	}
	for shape, want := range map[string]string{
		"[4096][2]int8":                   "array shape exceeds 4096 storage units",
		"[4096][2][0]int8":                "array shape exceeds 4096 storage units",
		"[1][1][1][1][1][1][1][1][1]int8": "array rank exceeds 8",
	} {
		out, diagnostic, err := invoke(t, frontend, "function Probe(a:"+shape+"):int64{return 0;}function result():int64{return 0;}")
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, want) {
			t.Fatalf("shape %s: expected %q, got %v %s", shape, want, err, diagnostic)
		}
	}
}

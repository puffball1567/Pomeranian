package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const arrayAliasesSource = `type Grid=Row[2];type Row=Scalar[2];type Scalar=int64;
type Copy=Grid;type Empty=Row[0];type Flag=boolean;
const Change=(a:Copy,row:Row=[3,4]):Grid=>{a[0]=row;++a[1][0];return a;};
function Evaluate(x:Scalar):int64{
 let a:Grid=[[x,x+1],[x+2,x+3]];const original=a;
 const b=Change(a);a=Change(b,[x*2,x*3]);
 let cube:Copy[2]=[a,original];cube[1][0][1]+=5;
 const empty:Empty=[];const flag:Flag=x<0;
 const selected:Grid=flag?cube[0]:cube[1];
 return selected[0][1]+a[1][0]+b[0][0]+original[0][1]+len(empty);
}function result():Scalar{return Evaluate(5);}`

func TestCPPFrontendArrayAliasesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayAliasesSource, func(x int64) int64 {
		type row = [2]int64
		type grid = [2]row
		change := func(a grid, r row) grid { a[0] = r; a[1][0]++; return a }
		a := grid{{x, x + 1}, {x + 2, x + 3}}
		original := a
		b := change(a, row{3, 4})
		a = change(b, row{x * 2, x * 3})
		cube := [2]grid{a, original}
		cube[1][0][1] += 5
		selected := cube[1]
		if x < 0 {
			selected = cube[0]
		}
		return selected[0][1] + a[1][0] + b[0][0] + original[0][1]
	})
}

func TestCPPFrontendArrayAliasResolution(t *testing.T) {
	frontend := buildFrontend(t)
	chain := "type End=int64[1];"
	for i := 0; i < 1024; i++ {
		target := "End"
		if i != 1023 {
			target = fmt.Sprintf("A%d", i+1)
		}
		chain += fmt.Sprintf("type A%d=%s;", i, target)
	}
	for _, source := range []string{
		chain + `function result():int64{let a:A0=[42];return a[0];}`,
		`type A=B[64];type B=int8[64];function Probe(a:A):int64{return len(a);}function result():int64{return 0;}`,
		`type A=B[2];type B=C[3];type C=uint8;function Probe(a:A):uint8[2][3]{return a;}function result():int64{return 0;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err != nil {
			t.Fatalf("alias resolution failed: %v %s", err, diagnostic)
		}
		if _, err := kir.Decode(out); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCPPFrontendArrayAliasRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`type A=A[1];`, `type A=B[1];type B=A;`, `type A=A[0];`,
		`type A=Missing[1];`, `type A=[1]void;`, `type A=[]int64;`,
		`type A=int64[-1];`, `type A=int64[true];`, `type A=int64[1]`,
		`type A=int64[1];type A=int64[1];`,
		`type A=int64[1];function A():int64{return 0;}`,
		`type A=int64[1];function Bad():int64{let A=1;return A;}`,
		`type A=int64[1];function Bad():int64{let a=A(1);return 0;}`,
		`type A=int8[1];function Bad():A{return [128];}`,
		`type A=int8[1];function Bad():A{return [1,2];}`,
		`type A=int8[1];function Bad():int64{const a:A=[1];a[0]++;return 0;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid array alias accepted: %s: %v", source, err)
		}
	}
	for source, want := range map[string]string{
		`type A=B[4096];type B=int8[2];`:                                            "array shape exceeds 4096 storage units",
		`type A=B[1];type B=int8[1][1][1][1][1][1][1][1];`:                          "array rank exceeds 8",
		`type A=int8[1][1][1][1][1][1][1][1];function Bad(a:A[1]):int64{return 0;}`: "array rank exceeds 8",
	} {
		out, diagnostic, err := invoke(t, frontend, source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, want) {
			t.Fatalf("expected %q: %v %s", want, err, diagnostic)
		}
	}
}

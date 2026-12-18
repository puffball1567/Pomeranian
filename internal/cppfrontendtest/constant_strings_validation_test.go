package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendConstantStringsRejections(t *testing.T) {
	for _, source := range []string{
		`const S:string=1;`, `const S:int64="x";`, `const S:string="x"+1;`,
		`const S:string=slice("abc",-1,2);`, `const S:string=slice("abc",2,1);`, `const S:string=slice("abc",0,4);`,
		`const S:uint8=""[0];`, `const S:uint8="a"[1];`, `const S:uint8="a"[-1];`, `const S:uint8="a"[uint64(18446744073709551615)];`,
		`const S:string=formatInteger(1,1);`, `const S:string=formatInteger(1,37);`, `const S:string=formatInteger(1,-1);`,
		`const S:string=formatInteger(1,true);`, `const S:string=formatInteger(true);`,
		`const S:string=false?formatInteger(true):"x";`, `const S:string=false?MISSING:"x";`,
		`const A:string=B;const B:string=A;`, `const A:string=false?A:"x";`,
		`const S:string=F();function F():string{return "x";}`,
		`const S:int64=len("x");function len(s:string):int64{return 1;}`,
		`const S:string=replaceAll("x","x","y");function replaceAll(a:string,b:string,c:string):string{return a;}`,
		`const S:[1]string=[1];`, `const S:string=stringFromBytes([int8(1)]);`,
		`export const S:string="x";`, `const S:string="x";function Assign():void{S="y";}`,
		`const S:string="abc";type Invalid=[S]int64;`,
	} {
		out, d, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid constant accepted: %s", source)
		}
	}
}

func TestCPPFrontendConstantStringsCapacity(t *testing.T) {
	prefix := `const HALF:string="` + strings.Repeat("a", 32768) + `";`
	for _, expression := range []string{`HALF+HALF`, `replaceAll(HALF,"a","aa")`} {
		source := prefix + `const FULL:string=` + expression + `;function Text():string{return FULL;}function result():int64{return 0;}`
		data, d, err := invoke(t, buildFrontend(t), source)
		if err != nil {
			t.Fatalf("capacity: %v %s", err, d)
		}
		m, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if got := m.Functions[0].Body[0].Value; got.Op != "string-literal" || got.Value != strings.Repeat("61", 65536) {
			t.Fatal("constant capacity or bytes differ")
		}
	}
	for _, expression := range []string{`HALF+HALF+"x"`, `replaceAll(HALF,"","x")`, `slice(HALF+HALF+"x",0,0)`} {
		out, d, err := invoke(t, buildFrontend(t), prefix+`const FULL:string=`+expression+`;function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || !strings.Contains(d, "65536") {
			t.Fatalf("constant growth limit not enforced: %v %s", err, d)
		}
	}
	// Dependency traversal remains iterative; folded values do not build a deep
	// recursive expression chain or retain references to previous declarations.
	var source strings.Builder
	source.WriteString(`const S0:string="x";`)
	for i := 1; i <= 256; i++ {
		fmt.Fprintf(&source, "const S%d:string=S%d;", i, i-1)
	}
	source.WriteString(`function result():int64{return len(S256);}`)
	if _, d, err := invoke(t, buildFrontend(t), source.String()); err != nil {
		t.Fatalf("constant chain: %v %s", err, d)
	}
}

func TestCPPFrontendConstantStringsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{templateSource(stringConstantsComposition), false},
		{`const S:string=slice("abc",2,1);function result():int64{return 0;}`, true},
		{`const A:string=B;const B:string=A;function result():int64{return 0;}`, true},
		{`const S:string=replaceAll("` + strings.Repeat("a", 32768) + `","","x");function result():int64{return 0;}`, true},
	})
}

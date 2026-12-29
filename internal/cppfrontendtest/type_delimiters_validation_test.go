package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"strings"
	"testing"
)

func typeDelimiterRejections() []string {
	var sources []string
	for _, body := range []string{
		`return n> =0?1:0;`, `return n>/*gap*/=0?1:0;`, `return n>\n=0?1:0;`,
		`return n> >1;`, `return n>/*gap*/>1;`, `return n>\n>1;`, `return n>>>1;`,
		`let value=n;value> >=1;return value;`, `let value=n;value>> =1;return value;`, `let value=n;value>/*gap*/>=1;return value;`,
		`let values=[n];values[0]>> =1;return values[0];`, `let value={n};value.n>> =1;return value.n;`,
		`const xs:Array<int64>>=[];return xs.length;`, `const xs:Array<int64>==[];return xs.length;`,
		`const xs:Array<Array<Box<int64>>>=[];return xs.length;`, `return Identity<Array<int64>>(n);`,
		`let xs:Array<int64>=[n];xs[0]>>=1;return 0;`, `return n>>"wrong";`,
	} {
		sources = append(sources, `function Identity<T>(value:T):T{return value;}function Evaluate(n:int64):int64{`+strings.ReplaceAll(body, `\n`, "\n")+`}function result():int64{return Evaluate(1);}`)
	}
	sources = append(sources, `type TooDeep=`+strings.Repeat("Array<", 40)+"int64"+strings.Repeat(">", 40)+`;function result():int64{return 0;}`)
	return sources
}

func testTypeDelimiterRejections(t *testing.T) {
	valid := `function Identity<T>(value:T):T{return value;}function Evaluate(n:int64):int64{return n;}function result():int64{return Evaluate(1);}`
	if _, err := generateCPPImport(t, valid, sourcecompiler.Options{Emit: "cpp"}); err != nil {
		t.Fatal("invalid rejection-test scaffold", err)
	}
	for i, source := range typeDelimiterRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 || strings.Contains(err.Error(), "entry must name") {
			t.Fatal("invalid token/type boundary accepted", i, err)
		}
	}
	source := `function result():int64{let xs:Array<int64>>=[];return 0;}`
	out, diag, err := invoke(t, buildFrontend(t), source)
	if err == nil || len(out) != 0 || !strings.Contains(diag, "at byte "+strconv.Itoa(strings.Index(source, ">>")+1)) {
		t.Fatal("lost original source offset", err, diag)
	}
}

func testTypeDelimiterCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{typeDelimitersSource(""), false}, {typeDelimiterOperatorsSource(), false}, {typeDelimiterFreestandingSource, false}}
	for _, source := range typeDelimiterRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d raw compiler inputs: accepted compact syntax/operator/constant programs plus normal status-1 token/type/limit rejections", len(cases))
}

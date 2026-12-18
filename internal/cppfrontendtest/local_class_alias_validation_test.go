package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strconv"
	"testing"
)

func localClassAliasCompilerInputs() []compilerMemoryCase {
	cases := []compilerMemoryCase{
		{source: localClassAliasSource()},
		{source: localClassAliasSyntax},
		{source: localClassAliasLimit(255)},
		{source: `class A{static readonly width:int64=2;}function result():int64{type Local=A;type Bytes=[Local.width]uint8;const b=stringToBytes<Local["width"]>("ok");return len(b);}`},
		{source: `class A{static readonly width:int64=2;}class B{static readonly width:int64=3;}function result():int64{type Local=A;{type Local=B;type Row=[Local.width]int64;const xs:Row=[1,2,3];}type Row=[Local.width]int64;const xs:Row=[20,22];return xs[0]+xs[1];}`},
		{source: `class A{static Read():int64{return 42;}}function result():int64{type Local=A;const callback=():int64=>Local.Read();return callback();}`},
		{source: `class A{static Read():int64{return 42;}}function get():()=>int64{type Local=A;return ():int64=>Local.Read();}function result():int64{return get()();}`},
		{source: `class A{static get result():int64{return 42;}}function result():int64{type Local=A;return Local["result"];}`},
		{source: `const Size:uint8=2;function result():int64{type Size=[Size]int64;const xs:Size=[20,22];return xs[0]+xs[1];}`},
		{source: `class A{static readonly width:int64=3;}const Local:{width:int64}={width:2};function result():int64{type Local=A;let n=0;{type Local=[Local.width]int64;const xs:Local=[20,22];n=xs[0]+xs[1];}return n;}`},
	}
	const prefix = `class A{static readonly width:int64=2;static Read(v:int64=1):int64{return v;}static get result():int64{return 42;}static get action():(v:int64)=>int64{return A.Read;}}`
	for _, body := range []string{
		`type Local=A;return Local.Missing();`,
		`type Local=A;return Local.Read(true);`,
		`type Local=A;return Local.result();`,
		`type Local=A;return new Local().Read();`,
		`type Local=A;Local.width=3;return 0;`,
		`type Local=A;Local.result=3;return 0;`,
		`type Local=A;Local.Read=3;return 0;`,
		`type Local=A;const key="Read";return Local[key](1);`,
		`type Local=A;{type Local=int64;return Local.width;}return 0;`,
		`type Local=A;{type Local=int64;type Row=[Local.width]int64;}return 0;`,
		`{type Local=A;}return Local.Read();`,
		`type Local=A;const Local=7;return Local.Read();`,
		`type Local=A;return Local.Read();const Local=7;`,
		`type Local=A;const Local=7;Local.Read?.(1);return 0;`,
		`type Local=A;const Local=7;return Local.result;`,
		`type Local=A;const Local=7;return Local.action(1);`,
		`type Local=A;const Local=7;const f=():int64=>Local.Read();return f();`,
		`type Local=A;const Local=7;const f=():int64=>Local.result;return f();`,
		`type Local=A;const f=():int64=>{const Local=7;return Local.Read();};return f();`,
		`type Local=A;type Row=[Local.result]int64;return 0;`,
		`type Local=A;type Row=[Local.Read()]int64;return 0;`,
		`type Local=A;type Row=[Local.width+4095]int64;return 0;`,
		`type Local=A;{type Local=[Local.width]int64;}return 0;`,
		`type Local=A;{type Local=[Local["width"]]int64;}return 0;`,
		`type Count=uint8;{type Count=[Count(2)]int64;}return 0;`,
	} {
		cases = append(cases, compilerMemoryCase{source: prefix + `function result():int64{` + body + `}`, reject: true})
	}
	cases = append(cases,
		compilerMemoryCase{source: prefix + `function Use(Local:int64):int64{type Local=A;return Local.Read();}function result():int64{return 0;}`, reject: true},
		compilerMemoryCase{source: prefix + `const Local:int64=1;function result():int64{type Local=A;return Local.Read();}`, reject: true},
		compilerMemoryCase{source: prefix + `function result():int64{const A=1;return A.Read();}`, reject: true},
		compilerMemoryCase{source: localClassAliasLimit(256), reject: true},
	)
	return append(cases, localAliasCompilerInputs()...)
}

func testLocalClassAliasRejections(t *testing.T) {
	for i, test := range localClassAliasCompilerInputs() {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := generateCPPImport(t, test.source, sourcecompiler.Options{Emit: "cpp"})
			if test.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid local class qualifier accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid local class qualifier rejected", err)
			}
		})
		if t.Failed() {
			return
		}
	}
}

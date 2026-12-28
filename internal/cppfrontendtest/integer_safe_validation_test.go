package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

var sourceIntegerSafeNames = []string{"tryDiv", "tryRem", "tryNeg", "tryAbs", "saturatingNeg", "saturatingAbs"}

func integerSafeCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(source string, reject bool) {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	dir := writeSourceModules(t, integerSafeFiles())
	inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	for i, name := range sourceIntegerSafeNames {
		args := `int16(-7)`
		if i < 2 {
			args += `,int16(2)`
		}
		result := name + `(` + args + `)`
		if i < 4 {
			result += `.value`
		}
		add(`function result():int64{return int64(`+result+`);}`, false)
		bad := []string{``, args + `,int16(1)`, `"x"`, `true`, `float64(1.0)`}
		if i < 2 {
			bad = append(bad, `int16(1)`, `int16(1),int32(2)`)
		}
		for _, params := range bad {
			add(`function result():int64{`+name+`(`+params+`);return 0;}`, true)
		}
		add(`function result():int64{`+name+`<int16>(`+args+`);return 0;}`, true)
	}
	for _, source := range []string{
		`function tryDiv(a:int64,b:int64):int64{return a+b;}function result():int64{return tryDiv(20,22);}`,
		`function F<T extends signedInteger>(a:T,b:T):{ok:boolean,value:T}{return tryDiv(a,b);}function result():int64{return F(int64(84),int64(2)).value;}`,
		`function F<T extends unsignedInteger>(a:T):T{return saturatingAbs(a);}function result():int64{return int64(F(uint64(42)));}`,
		`const Half=(x:int64):int64=>tryDiv(x,2).value;function result():int64{const xs:[1]int64=[84];return xs.map(Half)[0];}`,
		`class Number{value:int64;}function result():int64{const p=new Number(tryNeg(-42).value);return p.value;}`,
		`function result():int64{const xs:Array<{ok:boolean,value:int64}>=[tryAbs(int64(-42))];return xs.at(0).value.value;}`,
	} {
		add(source, false)
	}
	for _, source := range []string{
		`function F<T>(a:T):{ok:boolean,value:T}{return tryAbs(a);}function result():int64{return 0;}`,
		`function F<T extends number>(a:T):T{return saturatingNeg(a);}function result():int64{return 0;}`,
		`function result():int64{const r:{overflow:boolean,value:int64}=tryDiv(1,0);return r.value;}`,
		`function result():int64{const f=tryDiv;return 0;}`,
	} {
		add(source, true)
	}
	return inputs
}

func testIntegerSafeInputs(t *testing.T) {
	cases := integerSafeCompilerInputs(t)
	accepted := 0
	for i, c := range cases {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid safe arithmetic accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid safe arithmetic rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(cases), accepted, len(cases)-accepted)
}

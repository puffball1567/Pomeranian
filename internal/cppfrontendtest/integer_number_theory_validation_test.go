package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func integerNumberTheoryCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(source string, reject bool) {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	dir := writeSourceModules(t, integerNumberTheoryFiles())
	inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	for i, name := range []string{"midpoint", "tryGcd", "tryLcm"} {
		value := name + `(int16(-128),int16(42))`
		if i != 0 {
			value += `.value`
		}
		add(`function result():int64{return int64(`+value+`);}`, false)
		for _, args := range []string{"", "int16(1)", "int16(1),int16(2),int16(3)", "int16(1),int32(2)", "true,false", "1.0,2.0", `"a","b"`} {
			add(`function result():int64{`+name+`(`+args+`);return 0;}`, true)
		}
		add(`function result():int64{`+name+`<int16>(int16(1),int16(2));return 0;}`, true)
		add(`function result():int64{const f=`+name+`;return 0;}`, true)
	}
	for _, source := range []string{
		`function midpoint(a:int64,b:int64):int64{return a+b;}function result():int64{return midpoint(20,22);}`,
		`function F<T extends signedInteger>(a:T,b:T):T{return midpoint(a,b);}function result():int64{return F(int64(-128),int64(127));}`,
		`function F<T extends unsignedInteger>(a:T,b:T):{ok:boolean,value:T}{return tryGcd(a,b);}function result():int64{return int64(F(uint64(84),uint64(42)).value);}`,
		`const Half=(x:int64):int64=>midpoint(x,0);function result():int64{return [int64(84)].map(Half)[0];}`,
		`function result():int64{const xs:Array<{ok:boolean,value:int64}>=[tryGcd(int64(84),42)];return xs.at(0).value.value;}`,
		`class Number{value:int64;}function result():int64{return new Number(tryLcm(6,7).value).value;}`,
		`function result():int64{midpoint(1,2);tryGcd(1,2);tryLcm(1,2);return 0;}`,
	} {
		add(source, false)
	}
	for _, source := range []string{
		`function F<T>(a:T,b:T):T{return midpoint(a,b);}function result():int64{return 0;}`,
		`function F<T extends number>(a:T,b:T):T{return midpoint(a,b);}function result():int64{return 0;}`,
		`function F<T extends comparable>(a:T,b:T):{ok:boolean,value:T}{return tryLcm(a,b);}function result():int64{return 0;}`,
		`function result():int64{const r:{overflow:boolean,value:int64}=tryGcd(1,2);return r.value;}`,
		`function result():int64{const value:int64=tryLcm(1,2);return value;}`,
	} {
		add(source, true)
	}
	return inputs
}

func testIntegerNumberTheoryInputs(t *testing.T) {
	cases := integerNumberTheoryCompilerInputs(t)
	accepted := 0
	for i, c := range cases {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid midpoint/GCD/LCM accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid midpoint/GCD/LCM rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(cases), accepted, len(cases)-accepted)
}

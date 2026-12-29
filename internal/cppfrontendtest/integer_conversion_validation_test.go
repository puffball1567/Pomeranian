package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func integerConversionCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(source string, reject bool) {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	dir := writeSourceModules(t, integerConversionFiles())
	inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	for _, c := range floatingIntegerCompilerCases() {
		add(c.source, c.reject)
	}
	for _, source := range []string{
		`type Byte=uint8;function result():int64{return int64(tryInteger<Byte>(int16(256)).value)+int64(saturatingInteger<Byte>(int16(256)));}`,
		`function F<To extends signedInteger,From extends unsignedInteger>(v:From):To{return saturatingInteger<To>(v);}function result():int64{return F<int64,uint64>(uint64(42));}`,
		`const Small=(v:int64):int8=>saturatingInteger<int8>(v);function result():int64{return int64([int64(1000)].map(Small)[0]);}`,
		`function result():int64{const rows:Array<{ok:boolean,value:uint8}>=[tryInteger<uint8>(int64(-1))];return int64(rows.at(0).value.value);}`,
		`class Counter{value:uint8;}function result():int64{const value=new Counter(saturatingInteger<uint8>(int64(400)));return int64(value.value);}`,
		`function result():int64{tryInteger<int8>(int64(200));saturatingInteger<int8>(int64(200));return 0;}`,
	} {
		add(source, false)
	}
	for _, name := range []string{"tryInteger", "saturatingInteger"} {
		for _, target := range []string{"boolean", "float64", "string", "[2]int64", "{value:int64}"} {
			add(`function result():int64{`+name+`<`+target+`>(int64(1));return 0;}`, true)
		}
		for _, args := range []string{"", "true", `"1"`, `null`, `[1]`, `1,2`} {
			add(`function result():int64{`+name+`<int64>(`+args+`);return 0;}`, true)
		}
		add(`function result():int64{`+name+`<int64,uint64>(1);return 0;}`, true)
	}
	for _, source := range []string{
		`function result():int64{return saturatingInteger<int64>(1.5);}`,
		`function F<T>(v:int64):T{return saturatingInteger<T>(v);}function result():int64{return 0;}`,
		`function F<T extends number>(v:T):int64{return saturatingInteger<int64>(v);}function result():int64{return 0;}`,
		`function F<T extends comparable>(v:T):boolean{return tryInteger<int64>(v).ok;}function result():int64{return 0;}`,
		`function result():int64{const r:{overflow:boolean,value:int8}=tryInteger<int8>(1);return int64(r.value);}`,
		`function result():string{return tryInteger<int8>(1).value;}`,
	} {
		add(source, true)
	}
	return inputs
}

func testIntegerConversionInputs(t *testing.T) {
	cases := integerConversionCompilerInputs(t)
	accepted := 0
	for i, c := range cases {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid conversion accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid conversion rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(cases), accepted, len(cases)-accepted)
}

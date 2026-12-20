package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func genericConversionCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{genericConversionFiles()}
	for _, source := range []string{
		`function F<T extends integer>(a:T):boolean{return tryInteger<int64>(a).ok;}function result():int64{return F(uint8_t(42))?42:0;}`,
		`function F<I extends integer>(a:float64):I{return tryInteger<I>(a).value;}function result():int64{return F<int64>(42.75);}`,
		`function F<T extends floating>(a:T):boolean{return tryInteger<uint8>(a).ok;}function result():int64{return F(float32(255.5))?42:0;}`,
		`function F<I extends signedInteger,J extends unsignedInteger>(a:J):I{return I(a);}function result():int64{return F<int64,uint64>(uint64(42));}`,
		`function F<T extends number>(a:T):float32{return float32(a);}function result():int64{return F(uint64(42))==float32(42.0)?42:0;}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function F<T>(a:float64):boolean{return tryInteger<T>(a).ok;}`,
		`function F<T extends number>(a:float64):boolean{return tryInteger<T>(a).ok;}`,
		`function F<T extends floating>(a:float64):boolean{return tryInteger<T>(a).ok;}`,
		`function F<T extends ordered>(a:float64):boolean{return tryInteger<T>(a).ok;}`,
		`function F<T extends number>(a:T):boolean{return tryInteger<int64>(a).ok;}`,
		`function F<T extends integer>(a:T):boolean{return tryInteger<int64>(a,a).ok;}`,
		`function F<T extends floating>(a:T):int64{return int64(a);}`,
		`function F<T extends number>(a:T):uint64{return uint64(a);}`,
		`function F<T extends ordered>(a:T):float64{return float64(a);}`,
		`function F<T extends comparable>(a:T):float32{return float32(a);}`,
		`function F<T>(a:T):float64{return float64(a);}`,
		`function F<I extends integer,F extends floating>(a:F):I{return I(a);}`,
		`function F<I extends integer,F extends floating>(a:F):I{return tryInteger<I>(a,a).value;}`,
		`function F<I extends integer,F extends floating>(a:F):I{return tryInteger<I,F>(a).value;}`,
		`function F<I extends integer>(a:float64):I{return tryInteger<I>().value;}`,
		`function F<I extends integer>(a:float64):I{return tryInteger<I>(a).ok;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testGenericConversionMemory(t *testing.T) {
	cases := genericConversionCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: five accepted and %d normally rejected", len(cases), len(cases)-5)
}

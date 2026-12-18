package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendMethodOverloadInferenceConstraintKinds(t *testing.T) {
	const floats = `class H{n:int64;Copy<T extends integer>(v:T):T{return v;}Copy<T extends floating>(v:T):T{return v;}}function result():int64{const h=new H(0);const xs:[2]$T=[$T(20),$T(22)];const ys=xs.map(h.Copy);return ys[0]==$T(20)&&ys[1]==$T(22)?42:0;}`
	for _, typ := range []string{"float32", "float64"} {
		t.Run(typ, func(t *testing.T) {
			checkMethodOverloadConstraintProgram(t, strings.ReplaceAll(floats, "$T", typ))
		})
	}
	t.Run("index", func(t *testing.T) {
		checkMethodOverloadConstraintProgram(t, `class H{n:int64;Copy<T,I extends signedInteger>(v:T,i:I):T{return v;}Copy<T,I extends unsignedInteger>(v:T,i:I):T{return v;}}function result():int64{const h=new H(0);const xs:[2]int64=[20,22];const ys=xs.map(h.Copy);return ys[0]+ys[1];}`)
	})
}

func checkMethodOverloadConstraintProgram(t *testing.T, source string) {
	t.Helper()
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

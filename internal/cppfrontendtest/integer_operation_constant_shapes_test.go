package cppfrontendtest

import (
	"os"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendIntegerOperationConstantExtent(t *testing.T) {
	source, err := os.ReadFile("testdata/integer_operation_constants.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc",
		sourcecompiler.Options{Freestanding: true, FreestandingMaxArrayElements: 3})
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if module.Memory != "" || strings.Contains(string(cpp), "kir_integer_number_theory") ||
		strings.Contains(string(cpp), "kir_integer_safe") {
		t.Fatal("constant array retained runtime integer helpers or hosted storage")
	}
	checkMapNativeModes(t, append(cpp, []byte("\n#include <iostream>\nint main(){std::cout<<"+module.Entry+"()<<'\\n';}\n")...),
		"", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendIntegerOperationConstantRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`const A:int64=tryDiv(1).value;function result():int64{return A;}`,
		`const A:int64=tryGcd(int64(4),uint64(2)).value;function result():int64{return A;}`,
		`const A:int64=midpoint(true,false);function result():int64{return A;}`,
		`const A:int64=tryLcm(A,2).value;function result():int64{return A;}`,
		`function tryGcd(a:int64,b:int64):int64{return 1;}const A:int64=true?1:tryGcd(4,2);function result():int64{return A;}`,
		`function tryDiv(a:int64,b:int64):int64{return 1;}type A=[true?1:tryDiv(4,2)]int64;function result():int64{return 0;}`,
		`type A=[tryLcm(4097,1).value]int64;function result():int64{return 0;}`,
		`const A:int64=tryDiv(1/0,2).value;function result():int64{return A;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Errorf("invalid constant accepted: %s", source)
		}
	}
}

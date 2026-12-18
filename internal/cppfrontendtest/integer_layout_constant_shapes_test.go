package cppfrontendtest

import (
	"os"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendIntegerLayoutConstantExtent(t *testing.T) {
	source, err := os.ReadFile("testdata/integer_layout_constants.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc",
		sourcecompiler.Options{Freestanding: true, FreestandingMaxArrayElements: 8})
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if module.Memory != "" || strings.Contains(string(cpp), "kir_integer_alignment") ||
		strings.Contains(string(cpp), "kir_integer_conversion") || strings.Contains(string(cpp), "kir_try_integer") {
		t.Fatal("constant array retained runtime conversion helpers or hosted storage")
	}
	checkMapNativeModes(t, append(cpp, []byte("\n#include <iostream>\nint main(){std::cout<<"+module.Entry+"()<<'\\n';}\n")...),
		"", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendIntegerLayoutConstantRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`const A:int64=tryAlignUp(8,4).value;function result():int64{return A;}`,
		`const A:uint8=tryAlignDown(uint8(8),uint16(4)).value;function result():int64{return int64(A);}`,
		`const A:uint8=tryBitCeil(uint8(8),uint8(4)).value;function result():int64{return int64(A);}`,
		`const A:int64=tryInteger<int64>(true).value;function result():int64{return A;}`,
		`const A:int64=saturatingInteger<int64>(1.5);function result():int64{return A;}`,
		`const A:float64=tryInteger<float64>(1).value;function result():int64{return 0;}`,
		`const A:int64=tryInteger<int64>(A).value;function result():int64{return A;}`,
		`function next():int64{return 1;}const A:int64=true?1:tryInteger<int64>(next()).value;function result():int64{return A;}`,
		`function tryAlignUp(a:uint8,b:uint8):int64{return 1;}type A=[true?1:tryAlignUp(uint8(4),uint8(2))]int64;function result():int64{return 0;}`,
		`type A=[tryAlignUp(uint64(4097),uint64(8)).value]int64;function result():int64{return 0;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Errorf("invalid constant accepted: %s", source)
		}
	}
}

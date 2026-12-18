package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendFloatingConstants(t *testing.T) {
	source, cases := floatingConstantsProgram()
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	if len(m.Functions) != 2 {
		t.Fatal("constant evaluation introduced runtime functions", len(m.Functions))
	}
	for _, arm := range m.Functions[0].Body[0].Cases {
		if !arm.Default && (len(arm.Body) != 1 || arm.Body[0].Value.Op != "constant") {
			t.Fatal("floating constant escaped folding", arm)
		}
	}
	encoded, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatal("floating constant transport changed", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing evaluation function")
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(std::int64_t i=0;i<%d;++i)std::cout<<%s(i)<<'\\n';}\n", len(cases), symbol))...)
	var want strings.Builder
	for _, tc := range cases {
		fmt.Fprintln(&want, tc.want)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d independently checked floating constant observations; NaN arithmetic normalized, direct representation round trips exact", len(cases))
}

const floatingConstantsCore = `
const UNIT:float32=1.0;
const NEXT:float32=UNIT+float32(1.0);
const NEGATIVE:float64=-0.0;
const CHECK:boolean=isFinite(NEXT)&&signBit(NEGATIVE);
const CORRECT:boolean=bitCast<uint32>(NEXT)==uint32(1073741824);
type Row=[CHECK?2:0]int64;
function Evaluate(n:int64):int64{staticAssert(CHECK);const values:Row=[n,CORRECT?42:0];return values[0]+values[1];}
function result():int64{return Evaluate(0);}`

func TestCPPFrontendFloatingConstantsFreestanding(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": floatingConstantsCore}, "main.kirsrc", sourcecompiler.Options{Freestanding: true, FreestandingMaxArrayElements: 2})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" || m.Memory != "" {
		t.Fatal("floating constants required runtime floating/storage support")
	}
	checkFreestandingDifferential(t, cpp, symbol, func(n int64) int64 { return n + 42 })
}

package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendComplexValuesModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"numbers.kirsrc": `type Phasor=complex128;export function rotate(z:Phasor):Phasor{return z*complex128(0,1);}`,
		"main.kirsrc":    `import {rotate} from "./numbers.kirsrc";function result():float64{const z:complex128=rotate(complex128(2,3));return real(z)+imag(z);}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "-1\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendComplexValuesEvaluationOrder(t *testing.T) {
	source := `import cpp {Next,Reset,Read} from "output";
function result():boolean{
 Reset();const a=complex128(float64(Next(1)),float64(Next(2)))+complex128(float64(Next(3)),float64(Next(4)));
 const b=complex128(float64(Next(5)),float64(Next(6)));const r=real(complex128(float64(Next(7)),float64(Next(8))));
 return real(a)==4.0&&imag(a)==6.0&&real(b)==5.0&&imag(b)==6.0&&r==7.0&&Read()==uint64(12345678);
}`
	var bindings []outBinding
	for _, item := range []struct {
		name, symbol string
		result       kir.Type
		parameters   []kir.Value
	}{
		{"Next", "next", kir.TypeI64, []kir.Value{{Name: "digit", Type: kir.TypeI64}}},
		{"Reset", "reset", kir.TypeVoid, nil}, {"Read", "read", kir.TypeU64, nil},
	} {
		bindings = append(bindings, outBinding{Name: item.name, Result: item.result, Parameters: item.parameters, Contract: kir.ForeignCPP{
			Header: "complex_order.hpp", Symbol: "complex_order::" + item.symbol, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous single-threaded scalar trace fixture; no allocation or borrowed storage.",
		}})
	}
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, bindings)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/complex_order.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "complex_order.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<128;++i)std::cout<<static_cast<unsigned>(%s())<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", strings.Repeat("1\n", 128), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendComplexValuesLibrary(t *testing.T) {
	source := `function product(a:float64,b:float64):complex128{return complex128(a,b)*complex128(b,a);}
export function Calc(a:float64,b:float64):float64{return imag(product(a,b));}
export c function calcC(a:float64,b:float64):float64{return real(product(a,b));}`
	data, diag, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "kir_complex") || strings.Contains(string(cabi), "kir_complex") {
		t.Fatal("private complex pair escaped public boundary")
	}
	dir := t.TempDir()
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <bit>
#include <cmath>
#include <iostream>
static std::uint64_t bits(double v){return std::isnan(v)?UINT64_C(0x7ff8000000000000):std::bit_cast<std::uint64_t>(v);}
int main(){std::uint64_t ar,ai;while(std::cin>>ar>>ai){const double a=std::bit_cast<double>(ar),b=std::bit_cast<double>(ai);std::cout<<bits(sample::Calc(a,b))<<' '<<bits(calcC(a,b))<<'\n';}}`
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	cases := floatingInputs()
	for _, c := range cases {
		a, b := math.Float64frombits(c.a), math.Float64frombits(c.b)
		z := handwrittenComplex128(complex(a, b), complex(b, a))[2]
		fmt.Fprintln(&input, c.a, c.b)
		fmt.Fprintln(&want, float64Bits(imag(z)), float64Bits(real(z)))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs x two scalar APIs across four supported native modes; private complex operations remain behind an ordinary scalar boundary", len(cases))
}

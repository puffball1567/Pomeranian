package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func TestCPPFrontendBoundedObservations(t *testing.T) {
	inputs := t.Run("Inputs", testBoundedObservationInputs)
	matrix := t.Run("Matrix", testBoundedObservationMatrix)
	library := t.Run("Library", testBoundedObservationLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/bounded-observations.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		capacity := uint32(1)
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(data)}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	})
	previous := t.Run("PreviousBounded", TestCPPFrontendBoundedBoxesDifferential)
	rejections := t.Run("PreviousRejections", TestCPPFrontendBoundedBoxesRejections)
	temporary := t.Run("PreviousTemporaryInputs", testLazyOwnerTemporaryInputs)
	if inputs && matrix && library && example && previous && rejections && temporary {
		t.Run("CompilerMemory", func(t *testing.T) {
			cases := boundedObservationCompilerCases(t)
			raw := make([]standardTextCompilerInput, len(cases))
			for i, c := range cases {
				raw[i] = standardTextCompilerInput{c.path, c.frontendReject}
			}
			checkFrontendModuleMemoryCases(t, raw)
		})
	}
}

func testBoundedObservationMatrix(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, boundedObservationFiles(), "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
			data, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			m, err = kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := kir.Encode(m)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable bounded observation transport", err)
			}
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			symbols := map[string]string{}
			for _, f := range m.Functions {
				symbols[f.Name] = f.Symbol
			}
			var h, input, want strings.Builder
			h.WriteString(`
#include <iostream>
static std::size_t Live(){std::size_t n=0;for(const auto& slot:kir_box_slots)n+=slot.occupied.load()?1:0;return n;}
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){`)
			if symbols["Evaluate"] == "" {
				t.Fatal("missing bounded evaluation")
			}
			fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';std::cout<<Live()<<' ';`, symbols["Evaluate"])
			if symbols["TextCase"] == "" {
				t.Fatal("missing nested/string snapshot evaluation")
			}
			fmt.Fprintf(&h, `Text(%s(seed));std::cout<<' '<<Live()<<' ';`, symbols["TextCase"])
			for _, f := range collectionFixtures()[:9] {
				if symbols["Typed"+f.name] == "" {
					t.Fatal("missing bounded payload", f.name)
				}
				fmt.Fprintf(&h, `for(auto v:%s(seed))std::cout<<v<<' ';std::cout<<Live()<<' ';`, symbols["Typed"+f.name])
			}
			h.WriteString("std::cout<<'\\n';}}")
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				values := handwrittenBoundedObservation(seed, capacity)
				for _, value := range values {
					fmt.Fprint(&want, value, " ")
				}
				fmt.Fprint(&want, "0 ")
				fmt.Fprint(&want, collectionToken(handwrittenBoundedText(seed, capacity)).token, " 0 ")
				for _, f := range collectionFixtures()[:9] {
					typed := handwrittenBoundedTyped(f.name, seed, capacity)
					for _, value := range typed {
						fmt.Fprint(&want, value, " ")
					}
					fmt.Fprint(&want, "0 ")
				}
				want.WriteByte('\n')
			}
			checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: 36 complete values/traces, nine payload families × ten checked fields and zero live slots after every evaluation; direct observations, ordered calls, arrays, callbacks and inferred transfers", len(rows), capacity)
		})
	}
}

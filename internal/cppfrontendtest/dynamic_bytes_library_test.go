package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicBytesLibrary(t *testing.T) {
	const source = `function Score(x:uint64,y:uint64):uint64{const fixed:[4]uint8=[uint8(x),uint8(y),0,255];const bytes=stringToBytes(stringFromBytes(fixed));const text=stringFromBytes(bytes);const round=stringToBytes(text);let total=x+y;for(const byte of round){total=total*257+uint64(byte);}return total;}
export function Evaluate(x:uint64,y:uint64):uint64{return Score(x,y);}export c function evaluateWords(x:uint64,y:uint64):uint64{return Score(x,y);}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Library: "dynamic_bytes"}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "dynamic_bytes")
	if err != nil {
		t.Fatal(err)
	}
	c, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{a.Header, c} {
		for _, bad := range []string{"vector", "$arrow_", "capture", "template"} {
			if strings.Contains(string(h), bad) {
				t.Fatal("private byte conversion escaped public ABI", bad)
			}
		}
	}
	client := `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x=0,y=0;while(std::cin>>x>>y)std::cout<<dynamic_bytes::Evaluate(x,y)<<' '<<evaluateWords(x,y)<<'\n';}
// @koichiro
// @spatial
// @initcheck
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": c, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for _, v := range taskDataInputs() {
		fmt.Fprintln(&input, v.x, v.y)
		score := v.x + v.y
		for _, b := range []byte(string([]byte{byte(v.x), byte(v.y), 0, 255})) {
			score = score*257 + uint64(b)
		}
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String())
}

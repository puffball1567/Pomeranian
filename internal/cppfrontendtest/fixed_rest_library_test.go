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

func TestCPPFrontendFixedRestLibrary(t *testing.T) {
	const source = `function Gather<T=string>(...xs:Array<T>):Array<T>{return xs;}
function Count(...xs:Array<uint64>):uint64{return uint64(len(xs));}function Count(...xs:Array<string>):uint64{return uint64(len(xs));}
class Counter{base:uint64;Count(...xs:Array<uint64>):uint64{return this.base+uint64(len(xs));}Count(...xs:Array<string>):uint64{return this.base+uint64(len(xs));}}
function Score(x:uint64,y:uint64):uint64{const values:[2]uint64=[x,y];const empty:[0]uint64=[];const xs=Gather(...values);const counter=new Counter(0);let total:uint64=0;for(const v of xs){total+=v;}return total+Count(...empty)+counter.Count(...empty);}
export function Evaluate(x:uint64,y:uint64):uint64{return Score(x,y);}export c function evaluateWords(x:uint64,y:uint64):uint64{return Score(x,y);}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Library: "fixed_rest"}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "fixed_rest")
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
				t.Fatal("private fixed rest escaped public ABI", bad)
			}
		}
	}
	client := `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x=0,y=0;while(std::cin>>x>>y)std::cout<<fixed_rest::Evaluate(x,y)<<' '<<evaluateWords(x,y)<<'\n';}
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
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String())
}

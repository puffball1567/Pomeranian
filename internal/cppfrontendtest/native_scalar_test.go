package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func nativeScalarHarness(t *testing.T, m kir.Module) []byte {
	t.Helper()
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
		t.Fatal("native scalar KIR round trip", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var evaluate string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	if evaluate == "" {
		t.Fatal("missing scalar evaluator")
	}
	return append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::uint64_t x,y;std::uint32_t a,b;while(std::cin>>x>>y>>a>>b){for(auto v:%s(x,y,a,b)){std::cout<<v<<' ';}std::cout<<0<<'\\n';}}", evaluate))...)
}

func TestCPPFrontendNativeScalars(t *testing.T) {
	catalog := nativeScalarCatalog(t)
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "kir"}, bytes.NewBufferString(nativeScalarSource))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	cpp := nativeScalarHarness(t, m)
	input, want := nativeScalarVectors()
	checkMapNativeModes(t, cpp, input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Log("64 inputs × 27 observations: all 11 scalar reference argument types; IEEE float bit transport, caller snapshot isolation, 192 native resources created and released per mode")
}

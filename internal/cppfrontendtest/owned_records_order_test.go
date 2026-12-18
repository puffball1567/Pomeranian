package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedRecordsEvaluationOrder(t *testing.T) {
	catalog := traceFixtureCatalog(t)
	source := `import cpp {Mark,Trace,Calls} from "variadic_order";
function result():int64{const r:{z:Box<int64>,a:Box<int64>,m:int64}={z:box(Mark(1)),a:box(Mark(2)),m:Mark(3)};const value=boxRead(r.z)*100+boxRead(r.a)*10+r.m;const trace=Trace();const calls=Calls();return value+trace*1000+calls;}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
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
	header, err := os.ReadFile("testdata/variadic_order.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "variadic_order.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	var trace, calls int64
	mark := func(n int64) int64 { trace = trace*10 + n; calls++; return n }
	z, a, middle := mark(1), mark(2), mark(3)
	want := z*100 + a*10 + middle + trace*1000 + calls
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

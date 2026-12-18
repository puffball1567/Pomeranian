package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func deferredValuesRejections() []string {
	return append(deferredTypeRejections(),
		`function F(v:[1]Box<int64>):void{}function result():int64{defer F([box(1)]);return 0;}`,
		`function F(v:{fn:(r:Ref<int64>)=>void}):void{}function G(r:Ref<int64>):void{}function result():int64{defer F({fn:G});return 0;}`,
		`class Row{owner:Box<int64>;}function F(v:Row):void{}function result():int64{defer F(new Row(box(1)));return 0;}`,
		`function F(v:SharedBox<int64>):void{}function result():int64{defer F(sharedBox(1));return 0;}`,
		`function F(v:Array<string>):void{}function result():int64{defer F([1]);return 0;}`,
		`function F(v:float32):void{}function result():int64{defer F("bad");return 0;}`,
	)
}

func testDeferredValuesRejections(t *testing.T) {
	for i, source := range deferredValuesRejections() {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err == nil || len(out) != 0 {
			t.Fatal("invalid deferred capture accepted", i, err)
		}
	}
	const simple = `function F(v:string):void{}function result():int64{let s="owned-012345678901234567890";defer F(s);s="changed";return len(s);}`
	if out, err := generateCPPImport(t, simple, sourcecompiler.Options{Emit: "cpp"}); err != nil || !strings.Contains(string(out), "std::move(kir_snapshot_0)") {
		t.Fatal("invalid owning snapshot control", err)
	}
	if out, err := generateCPPImport(t, simple, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
		t.Fatal("allocating cleanup bypassed freestanding profile")
	}
}

func deferredValuesCompilerCases() []compilerMemoryCase {
	cases := []compilerMemoryCase{{`function F(v:string):void{}function result():int64{defer F("owned-012345678901234567890");return 0;}`, false},
		{`function F(v:Array<{text:string,code:int64}>):void{}function result():int64{defer F([{text:"held",code:7}]);return 0;}`, false},
		{`class Note{text:string;}function F(v:Note):void{}function result():int64{defer F(new Note("held"));return 0;}`, false}}
	for _, source := range deferredValuesRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	return cases
}

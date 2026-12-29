package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func deferredGenericRejections() []string {
	const clean = `function Clean<T>(value:T):void{}`
	var cases []string
	for _, body := range []string{`defer Clean();`, `defer Clean<int64>("bad");`, `defer Clean<int64,boolean>(1);`, `defer Clean<uint8>([256]);`, `defer Clean(box(1));`, `const owner=box(1);defer Clean(boxRef(owner));`, `defer Clean({owner:box(1)});`, `defer Clean(sharedBox(1));`, `const fn:(r:Ref<int64>)=>void=(r:Ref<int64>):void=>{};defer Clean(fn);`, `defer Clean(new Map<string,Box<int64>>());`, `defer Clean((v:Box<int64>):int64=>boxRead(v));`} {
		cases = append(cases, clean+`function result():int64{`+body+`return 0;}`)
	}
	return append(cases,
		`function Clean<T extends integer>(v:T):void{}function result():int64{defer Clean("bad");return 0;}`,
		`function Clean<T extends signedInteger>(v:T):void{}function result():int64{defer Clean(uint8(1));return 0;}`,
		`function Clean<T extends unsignedInteger>(v:T):void{}function result():int64{defer Clean(int8(1));return 0;}`,
		`function Clean<T>(v:T):void{}function Outer<U>(v:U):void{defer Clean(v);}function result():int64{Outer(1);return 0;}`,
		`function Clean<T>(v:T):void{throw 1;}function result():int64{try{defer Clean(1);}catch(e){}return 0;}`,
		`function Clean<T>(v:T):T{return v;}function result():int64{defer Clean(1);return 0;}`,
		`function Clean<T,U>(v:T):void{}function result():int64{defer Clean(1);return 0;}`,
		`function Clean<T>(v:T=0):void{}function result():int64{defer Clean<int64>();return 0;}`,
		`class Left{value:int64;}class Right{value:int64;}function Same<T>(a:T,b:T):void{}function result():int64{defer Same(new Left(1),new Right(1));return 0;}`,
	)
}

func testDeferredGenericRejections(t *testing.T) {
	for i, source := range deferredGenericRejections() {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err == nil || len(out) != 0 {
			t.Fatal("invalid generic deferred call accepted", i, err)
		}
	}
	const valid = `function Clean<T>(v:T):void{}function result():int64{defer Clean<int64>(7);return 3;}`
	if out, err := generateCPPImport(t, valid, sourcecompiler.Options{Emit: "cpp"}); err != nil || !strings.Contains(string(out), "kir_defer_guard") {
		t.Fatal("generic cleanup positive control failed", err)
	}
	if out, err := generateCPPImport(t, valid, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
		t.Fatal("generic cleanup bypassed freestanding profile")
	}
}

func deferredGenericCompilerCases() []compilerMemoryCase {
	cases := []compilerMemoryCase{
		{`function Clean<T>(v:T):void{}function result():int64{defer Clean(7);return 0;}`, false},
		{`function Clean<T>(v:T):void{}function result():int64{defer Clean<int64>(true);defer Clean<uint8>(256);defer Clean<uint8>(-1);return 0;}`, false},
		{`function Clean<T>(head:T,tail:T=head,...rest:Array<T>):void{}function result():int64{defer Clean("owned-012345678901234567890");defer Clean<int64>(1,2,3,4);return 0;}`, false},
		{`function Clean<T>(values:Array<T> = []):void{}function result():int64{defer Clean<string>();return 0;}`, false},
		{`class Note{text:string;}function Copy<T>(v:T):T{return v;}function Clean<T>(v:T):void{}function result():int64{const original=new Note("owned-012345678901234567890");const copied=Copy(original);defer Clean(copied);return len(copied.text);}`, false},
	}
	for _, source := range deferredGenericRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	return cases
}

package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var nativeFactoryRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{let p=Create(1);let q=Create(2);return Observe(p,boxReadChecked(ReadPool(true?p:q,1,0)).value);}`, "incompatible within one expression", false},
	{`function result():int64{const p=Create(1);let q=Create(2);return Observe(q,boxReadChecked(MutPool(p,1,0)).value);}`, "read-only", false},
	{`function result():int64{let p=Create(1);return Observe(p,boxReadChecked(MutPool(p,1,0)).value);}`, "incompatible within one expression", false},
	{`function result():int64{let p=Create(1);return Observe(p,boxReadChecked(TakePool(p,1,0)).value);}`, "incompatible within one expression", false},
	{`function result():int64{let p=Create(1);return Drop(p,boxReadChecked(ReadPool(p,1,0)).value);}`, "incompatible within one expression", false},
	{`function result():int64{let p=Create(1);let q=Create(2);const value=Observe(q,boxReadChecked(TakePool(p,1,0)).value);return Read(p)+value;}`, "used after consume", false},
	{`function result():int64{let p=Create(1);const value=true?TakeBox(p,1,0):ReadBox(p,2,0);return Read(p)+boxRead(value);}`, "used after consume", false},
	{`function result():int64{const p=Create(1);const value=true?ReadRecord(p,1,0):TakeRecord(p,2,0);return Read(p);}`, "used after consume", false},
	{`function Symbolic<T>(p:Counter,hint:T):int64{let q:Box<int64>=box(1);return BoxObserve(q,boxReadChecked(GenericPool<T>(p,1,hint,2)).value);}function BoxObserve(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}function result():int64{let p=Create(1);return Symbolic<int64>(p,2);}`, "scalar argument trees", false},
	{`function result():int64{let p=Create(1);return Observe(p,boxReadChecked(GenericPool<Box<int64>>(p,1,box(2),3)).value);}`, "scalar argument trees", false},
	{`function result():int64{let p=Create(1);const fn=ReadPool;return Observe(p,boxReadChecked(fn(p,1,2)).value);}`, "ownership signature", true},
}

func nativeFactoryCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, nativeFactoryFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range nativeFactoryRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": strings.ReplaceAll(nativeFactoryHelpers, "export function", "function") + c.source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testNativeFactoryInputs(t *testing.T) {
	cases := nativeFactoryCompilerCases(t)
	catalog := ownerArgumentCatalog(t)
	capacity := uint32(1)
	for i, c := range nativeFactoryRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp", CPPBindings: catalog, BoxSlots: &capacity}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

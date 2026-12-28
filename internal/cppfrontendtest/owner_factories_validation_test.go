package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var ownerFactoryRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{let p:Box<int64>=box(1);let r=Fresh(2);return Observe(p,boxReadChecked(TakeBox(r.owner,1,0)).value);}`, "partial moves", false},
	{`function result():int64{let p:Box<int64>=box(1);const q:Box<int64>=box(2);return Observe(p,boxReadChecked(MutateBox(q,1,0)).value);}`, "read-only", false},
	{`function result():int64{let p:Box<int64>=box(1);let q:Box<int64>=box(2);const ref=boxRef(q);return Observe(p,boxReadChecked(MutateBox(q,1,0)).value);}`, "live read-only reference", false},
	{`function result():int64{let p:Box<int64>=box(1);return Observe(p,boxReadChecked(MutateBox(p,1,0)).value);}`, "incompatible within one expression", false},
	{`function result():int64{let p:Box<int64>=box(1);return Drop(p,boxReadChecked(FromBox(p,1,0)).value);}`, "incompatible within one expression", false},
	{`function result():int64{let p:Box<int64>=box(1);let q:BoundedBox<int64>=tryBox(2);const n=Observe(p,boxReadChecked(Pass<int64>(q,1,0)).value);return boxHas(q)?n:0;}`, "used after consume", false},
	{`function result():int64{let p:Box<int64>=box(1);let q:Box<int64>=box(2);const n=Observe(p,boxReadChecked(TakeBox(q,1,0)).value);return boxRead(q)+n;}`, "used after consume", false},
	{`function Symbolic<T>(p:Box<int64>,hint:T):int64{return Observe(p,boxReadChecked(Make<T>(1,hint,2)).value);}function result():int64{let p:Box<int64>=box(1);return Symbolic<int64>(p,2);}`, "scalar argument trees", false},
	{`function result():int64{let p:Box<int64>=box(1);return Observe(p,boxReadChecked(Make<Box<int64>>(1,box(2),3)).value);}`, "scalar argument trees", false},
	{`function result():int64{let p:Box<int64>=box(1);const fn=FromBox;return Observe(p,boxReadChecked(fn(p,1,2)).value);}`, "ownership signature", true},
}

func ownerFactoryCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, ownerFactoryFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range ownerFactoryRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": strings.ReplaceAll(ownerFactoryHelpers, "export function", "function") + c.source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testOwnerFactoryInputs(t *testing.T) {
	cases := ownerFactoryCompilerCases(t)
	catalog := ownerArgumentCatalog(t)
	capacity := uint32(1)
	for i, c := range ownerFactoryRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp", CPPBindings: catalog, BoxSlots: &capacity}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

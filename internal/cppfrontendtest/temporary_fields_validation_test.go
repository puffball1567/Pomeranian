package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var temporaryFieldRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{const view=boxRef(Fresh(1,1).owner);return refRead(view).value;}`, "not a temporary or selected", true},
	{`function result():int64{let r=Fresh(1,1);let s=Fresh(2,2);const v=Borrow((true?r:s).owner,3,1);return v+boxRead(r.owner);}`, "used after consume", false},
	{`function result():int64{let r=Fresh(1,1);let s=Fresh(2,2);return Mutate((true?r:s).owner,3,boxRead(r.second));}`, "incompatible within one expression", false},
	{`function result():int64{let r=Fresh(1,1);let s=Fresh(2,2);const view=boxRef(r.second);return Mutate((true?r:s).owner,3,1);}`, "live read-only reference", false},
	{`function result():int64{const r=Fresh(1,1);return Mutate(r.owner,2,3);}`, "read-only local", false},
	{`function Own<T>(hint:T):R{return Fresh(1,1);}function Symbolic<T>(hint:T):int64{return Borrow(Own<T>(hint).owner,3,Step(2,1));}function result():int64{return Symbolic<int64>(1);}`, "scalar argument trees", false},
	{`function Own<T>(hint:T):R{return Fresh(1,1);}function result():int64{return Borrow(Own<Box<int64>>(box(1)).owner,3,Step(2,1));}`, "scalar argument trees", false},
	{`function result():int64{const fn=Mutate;return fn(Fresh(1,1).owner,2,3);}`, "function value", true},
	{`function FromView(view:Ref<int64>):R{return Fresh(1,1);}function result():int64{let p:Box<int64>=box(1);const view=boxRef(p);return Borrow(FromView(view).owner,2,Step(3,1));}`, "scalar argument trees", false},
}

func temporaryFieldCompilerCases(t *testing.T) []standardTextCompilerInput {
	dir := writeSourceModules(t, temporaryFieldFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, source := range temporaryFieldPromotions() {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", false})
	}
	for _, c := range temporaryFieldRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": strings.ReplaceAll(temporaryFieldHelpers, "export function", "function") + c.source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testTemporaryFieldInputs(t *testing.T) {
	cases := temporaryFieldCompilerCases(t)
	capacity := uint32(1)
	for i, c := range temporaryFieldRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[1+len(temporaryFieldPromotions())+i].path, Emit: "cpp", CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q; got %v", c.diagnostic, err)
			}
		})
	}
}

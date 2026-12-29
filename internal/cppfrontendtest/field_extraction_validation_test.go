package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var fieldExtractionRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{let r=Fresh(1,1);const p=r.owner;return boxRead(p);}`, "partial moves", false},
	{`function result():int64{let r=Fresh(1,1);return Take(r.owner,2,3);}`, "partial moves", false},
	{`function result():int64{const p=Pick(1,1);const q=TakeBox(p,2);return boxRead(p)+boxRead(q);}`, "used after consume", false},
	{`function result():int64{let a=Fresh(1,1);let b=Fresh(2,2);const p=(true?a:b).owner;return boxRead(p)+boxRead(a.second);}`, "used after consume", false},
	{`function result():int64{let a=Fresh(1,1);let b=Fresh(2,2);return Take((true?a:b).owner,3,boxRead(a.second));}`, "incompatible within one expression", false},
	{`function result():int64{let a=Fresh(1,1);const view=boxRef(a.second);const p=(true?a:Fresh(2,2)).owner;return boxRead(p);}`, "live read-only reference", false},
	{`function result():int64{const p=Pick(1,1);const view=boxRef(p);return Take(p,2,3);}`, "live read-only reference", false},
	{`function result():int64{const view=boxRef(Fresh(1,1).owner);return refRead(view).value;}`, "not a temporary or selected", true},
	{`function Own<T>(value:T):R{return Fresh(1,1);}function Bad<T>(value:T):Box<int64>{return Own<T>(value).owner;}function result():int64{const p=Bad<int64>(1);return boxRead(p);}`, "partial moves", false},
	{`function FromRef(view:Ref<int64>):R{return Fresh(1,1);}function result():int64{let p:Box<int64>=box(1);const view=boxRef(p);const q=FromRef(view).owner;return boxRead(q);}`, "partial moves", false},
	{`function result():int64{const values=[Fresh(1,1).owner];return 0;}`, "array requires", true},
}

func fieldExtractionCompilerCases(t *testing.T) []standardTextCompilerInput {
	dir := writeSourceModules(t, fieldExtractionFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, source := range fieldExtractionPromotions() {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", false})
	}
	for _, c := range fieldExtractionRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": strings.ReplaceAll(fieldExtractionHelpers, "export function", "function") + c.source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testFieldExtractionInputs(t *testing.T) {
	cases := fieldExtractionCompilerCases(t)
	capacity := uint32(1)
	for i, c := range fieldExtractionRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[1+len(fieldExtractionPromotions())+i].path, Emit: "cpp", CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q; got %v", c.diagnostic, err)
			}
		})
	}
}

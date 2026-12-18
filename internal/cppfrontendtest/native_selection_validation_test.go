package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var nativeSelectionRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{let a=Make(1,1);let b=Make(2,2);const c=true?a:b;return Read(a);}`, "used after consume", false},
	{`function result():int64{let a=Make(1,1);let b=Make(2,2);const c=true?a:b;return Read(b);}`, "used after consume", false},
	{`function result():int64{let a=Make(1,1);const c=true?a:a;return Read(a);}`, "used after consume", false},
	{`function result():int64{let a=Make(1,1);const c=true?(false?a:Make(2,2)):Make(3,3);return Read(a);}`, "used after consume", false},
	{`function Drain(c:Counter):boolean{const moved=c;return Read(moved)>0;}function result():int64{let a=Make(1,1);let b=Make(2,2);const c=Drain(a)?a:b;return Read(c);}`, "used after consume", false},
	{`function result():int64{let a=Make(1,1);let b=Make(2,2);const c=true?a:b;Add(c,1);return Read(c);}`, "read-only", false},
	{`function result():int64{let a=Make(1,1);a=true?a:Make(2,2);return Read(a);}`, "using itself", false},
	{`function result():int64{const c=true?Make(1,1):2;return Read(c);}`, "branch type mismatch", true},
	{`function result():int64{let a=Make(1,1);let b=Make(2,2);const r={owner:true?a:b};return 0;}`, "native owner aggregate storage", true},
	{`function result():int64{let a=Make(1,1);let b=Make(2,2);const callback=():int64=>{const c=true?a:b;return Read(c);};return callback();}`, "native owner captures", true},
	{`function result():int64{let a=Make(1,1);let b=Make(2,2);let hint=Make(3,3);const c=true?Generic<Counter>(true,a,b,4,hint):Make(5,5);return Read(c);}`, "generic specialization", false},
	{`function result():int64{let a=Make(1,1);let b=Make(2,2);while(false){const c=true?a:b;}return 0;}`, "ownership backedges", false},
}

func nativeSelectionCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, nativeSelectionFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range nativeSelectionRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": strings.ReplaceAll(nativeSelectionHelpers, "export function", "function") + c.source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testNativeSelectionInputs(t *testing.T) {
	cases := nativeSelectionCompilerCases(t)
	catalog := ownerArgumentCatalog(t)
	capacity := uint32(1)
	for i, c := range nativeSelectionRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp", CPPBindings: catalog, BoxSlots: &capacity}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

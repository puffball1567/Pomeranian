package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var nativeArgumentRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{const p=Make(1,1);return MutArg(p,2,3);}`, "read-only", false},
	{`function result():int64{let p=Make(1,1);return Pair(p,Pass(p),2,3);}`, "incompatible within one expression", false},
	{`function result():int64{let p=Make(1,1);return ReadArg(Pass(p),2,Read(p));}`, "incompatible within one expression", false},
	{`function result():int64{let a=Make(1,1);let b=Make(2,2);return MutArg(true?a:b,3,Read(a));}`, "incompatible within one expression", false},
	{`function result():int64{let a=Make(1,1);let b=Make(2,2);const value=ReadArg(true?a:b,3,4);return value+Read(a);}`, "used after consume", false},
	{`function Fresh<T>(hint:T):Counter{return Create(1);}function Symbolic<T>(hint:T):int64{return ReadArg(Fresh<T>(hint),2,3);}function result():int64{return Symbolic<int64>(1);}`, "scalar argument trees", false},
	{`function Borrow<T>(c:Counter):int64{return Read(c);}function Symbolic<T>():int64{return Borrow<T>(Create(1));}function result():int64{return Symbolic<int64>();}`, "concrete staged", false},
	{`function result():int64{let p=Make(1,1);const value=Generic<Counter>(Make(2,2),3,p);return Read(value);}`, "scalar argument trees", false},
	{`function result():int64{let p=Make(1,1);const callback=():int64=>ReadArg(p,2,3);return callback();}`, "native owner captures", true},
	{`function result():int64{const fn=MutArg;return fn(Make(1,1),2,3);}`, "ownership signature", true},
	{`function result():int64{let p=Make(1,1);p=true?Pass(p):Make(2,2);return Read(p);}`, "using itself", false},
	{`function result():int64{let p=Make(1,1);const value=ReadArg(Pass(p),2,3);return value+Read(p);}`, "used after consume", false},
}

func nativeArgumentCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, nativeArgumentFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range nativeArgumentRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": strings.ReplaceAll(nativeArgumentHelpers, "export function", "function") + c.source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testNativeArgumentInputs(t *testing.T) {
	cases := nativeArgumentCompilerCases(t)
	catalog := ownerArgumentCatalog(t)
	capacity := uint32(1)
	for i, c := range nativeArgumentRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp", CPPBindings: catalog, BoxSlots: &capacity}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

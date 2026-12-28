package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const ownerArgumentPrelude = `import cpp {Step} from "argument_trace";function Take(p:Box<int64>,n:int64):int64{const q=p;return boxRead(q)+n;}function View(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}function Update(p:Box<int64>,n:int64):int64{boxWrite(p,n);return n;}`

var ownerArgumentRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{let p:Box<int64>=box(1);return Take(p,View(p,Step(1,2)));}`, "incompatible within one expression", false},
	{`function result():int64{let p:Box<int64>=box(1);return Update(p,View(p,Step(1,2)));}`, "incompatible within one expression", false},
	{`function result():int64{const p:Box<int64>=box(1);return Update(p,Step(1,2));}`, "read-only", false},
	{`function result():int64{let p:Box<int64>=box(1);const view=boxRef(p);return Take(p,Step(1,2));}`, "live read-only reference", false},
	{`function result():int64{let p:Box<int64>=box(1);const view=boxRef(p);return Update(p,Step(1,2));}`, "live read-only reference", false},
	{`function result():int64{let p:Box<int64>=box(1);const value=Take(p,Step(1,2));return boxRead(p);}`, "used after consume", false},
	{`function result():int64{let r:{owner:Box<int64>,tag:int64}={owner:box(1),tag:2};return Take(r.owner,Step(1,3));}`, "scalar argument trees", false},
	{`function Value<T>(p:Box<int64>,x:T,n:int64):T{boxRead(p);return x;}function Generic<T>(p:Box<int64>,x:T):T{return Value<T>(p,x,Step(1,2));}function result():int64{let p:Box<int64>=box(1);return Generic<int64>(p,Step(1,2));}`, "scalar argument trees", false},
	{`function result():int64{let p:Box<int64>=box(1);const fn=View;return fn(p,Step(1,2));}`, "function value", true},
	{`function result():int64{let p:Box<int64>=box(1);const callback=():int64=>View(p,Step(1,2));return callback();}`, "initialized const", true},
}

func ownerArgumentCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, ownerArgumentFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range ownerArgumentRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": ownerArgumentPrelude + c.source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testOwnerArgumentInputs(t *testing.T) {
	cases := ownerArgumentCompilerCases(t)
	catalog := ownerArgumentCatalog(t)
	for i, c := range ownerArgumentRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp", CPPBindings: catalog}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || (!c.frontend && !strings.Contains(err.Error(), "KIR")) {
				t.Fatalf("want %q, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const fieldArgumentPrelude = `import cpp {Step} from "argument_trace";type R={left:Box<int64>,right:Box<int64>,tag:int64};function Fresh():R{return {left:box(1),right:box(2),tag:3};}function View(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}function Add(p:Box<int64>,n:int64):int64{boxWrite(p,boxRead(p)+n);return boxRead(p);}function Pair(a:Box<int64>,b:Box<int64>,n:int64):int64{boxWrite(a,boxRead(a)+n);return boxRead(a)+boxRead(b);}function Drop(p:Box<int64>,n:int64):int64{const q=p;return boxRead(q)+n;}`

var fieldArgumentRejections = []struct {
	body, diagnostic string
	frontend         bool
}{
	{`const r=Fresh();return Add(r.left,Step(1,2));`, "read-only local", false},
	{`let r=Fresh();const taken=r;return View(r.left,Step(1,2));`, "used after consume", false},
	{`let r=Fresh();const ref=boxRef(r.left);return Add(r.left,Step(1,2));`, "live read-only reference", false},
	{`let r=Fresh();const ref=boxRef(r.right);return Add(r.left,Step(1,2));`, "live read-only reference", false},
	{`let r=Fresh();return Pair(r.left,r.right,Step(1,2));`, "incompatible within one expression", false},
	{`let r=Fresh();return Pair(r.left,r.left,Step(1,2));`, "incompatible within one expression", false},
	{`let r=Fresh();return Add(r.left,View(r.right,Step(1,2)));`, "incompatible within one expression", false},
	{`let r=Fresh();return Add(r.left,Step(1,r.tag));`, "incompatible within one expression", false},
	{`let r=Fresh();return Drop(r.left,Step(1,2));`, "scalar argument trees", false},
	{`let r=Fresh();const partial=r.left;return boxRead(partial);`, "partial moves", false},
	{`let r=Fresh();const fn=View;return fn(r.left,Step(1,2));`, "function value", true},
}

func fieldArgumentCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, fieldArgumentFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range fieldArgumentRejections {
		source := fieldArgumentPrelude + `function Generic<T>(p:Box<int64>,n:T):T{boxRead(p);return n;}function result():int64{` + c.body + `}`
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}

func testFieldArgumentInputs(t *testing.T) {
	cases := fieldArgumentCompilerCases(t)
	catalog := ownerArgumentCatalog(t)
	for i, c := range fieldArgumentRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp", CPPBindings: catalog}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const fieldReplacementPrelude = `type R={owner:Box<int64>,other:Box<int64>,tag:int64};function Fresh():R{return {owner:box(1),other:box(2),tag:3};}function Install(r:R,p:Box<int64>):int64{r.owner=p;return boxRead(r.owner);}function Take(r:R):Box<int64>{const s=r;return box(boxRead(s.owner));}function Bump(r:R):Box<int64>{boxWrite(r.owner,4);return box(5);}function Change(p:Box<int64>):Box<int64>{boxWrite(p,4);return box(5);}`

var fieldReplacementRejections = []struct {
	body, diagnostic string
	frontend         bool
}{
	{`const r=Fresh();r.owner=box(4);`, "initialized and mutable", true},
	{`const r=Fresh();Install(r,box(4));`, "read-only local", false},
	{`let r=Fresh();const moved=r;r.owner=box(4);`, "used after consume", false},
	{`let r=Fresh();const p:Box<int64>=box(4);r.owner=p;boxRead(p);`, "used after consume", false},
	{`let r=Fresh();const p:Box<int64>=box(4);const q:Box<int64>=box(5);r.owner=true?p:q;boxRead(q);`, "used after consume", false},
	{`let r=Fresh();r.owner=r.other;`, "partial moves", false},
	{`let r=Fresh();r.owner=r.owner;`, "partial moves", false},
	{`let r=Fresh();const s=Fresh();r.owner=s.owner;`, "partial moves", false},
	{`let r=Fresh();r.owner=Take(r);`, "cannot mutate or consume", false},
	{`let r=Fresh();r.owner=Bump(r);`, "cannot mutate or consume", false},
	{`let r=Fresh();r.owner=Change(r.owner);`, "cannot mutate or consume", false},
	{`let r=Fresh();Install(r,r.owner);`, "partial moves", false},
	{`let r=Fresh();r.owner+=box(4);`, "field compound update", true},
}

func fieldReplacementCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, fieldReplacementFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range fieldReplacementRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": fieldReplacementPrelude + `function result():int64{` + c.body + `return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}

func testFieldReplacementInputs(t *testing.T) {
	cases := fieldReplacementCompilerCases(t)
	for i, c := range fieldReplacementRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || (!c.frontend && !strings.Contains(err.Error(), "KIR")) {
				t.Fatalf("expected %q at declared validation stage: %v", c.diagnostic, err)
			}
		})
	}
	t.Logf("%d source rejections; compiler-memory graphs recreated within their own lifetime", len(fieldReplacementRejections))
}

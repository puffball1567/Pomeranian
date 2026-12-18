package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const mutableOwnerFieldPrelude = `type R={owner:Box<int64>,other:Box<int64>,tag:int64};function Fresh():R{return {owner:box(1),other:box(2),tag:3};}function Add(p:Box<int64>,n:int64):int64{boxWrite(p,boxRead(p)+n);return boxRead(p);}function Mutate(r:R):int64{return Add(r.owner,1);}function Take(r:R):int64{const s=r;return boxRead(s.owner);}function TakeBox(p:Box<int64>):int64{const q=p;return boxRead(q);}function Pair(a:Box<int64>,b:Box<int64>):int64{const n=Add(a,1);return n+boxRead(b);}`

type mutableOwnerFieldRejection struct {
	body       string
	frontend   bool
	diagnostic string
}

var mutableOwnerFieldRejections = []mutableOwnerFieldRejection{
	{`const r=Fresh();boxWrite(r.owner,4);`, false, "read-only local"},
	{`const r=Fresh();Add(r.owner,4);`, false, "read-only local"},
	{`const r=Fresh();Mutate(r);`, false, "read-only local"},
	{`boxWrite(Fresh().owner,4);`, true, "existing owning record"},
	{`let r=Fresh();let s=Fresh();boxWrite((true?r:s).owner,4);`, true, "existing owning record"},
	{`let r=Fresh();const moved=r;Add(r.owner,4);`, false, "used after consume"},
	{`let r=Fresh();Pair(r.owner,r.owner);`, false, "incompatible within one expression"},
	{`let r=Fresh();Pair(r.owner,r.other);`, false, "incompatible within one expression"},
	{`let r=Fresh();const n=Add(r.owner,1)+boxRead(r.other);`, false, "incompatible within one expression"},
	{`let r=Fresh();Add(r.owner,boxRead(r.other));`, false, "incompatible within one expression"},
	{`let r=Fresh();boxWrite(r.owner,Add(r.other,1));`, false, "incompatible within one expression"},
	{`let r=Fresh();boxWrite(r.owner,Take(r));`, false, "incompatible within one expression"},
	{`let r=Fresh();TakeBox(r.owner);`, false, "partial moves"},
	{`let r=Fresh();const p=r.owner;`, false, "partial moves"},
	{`const r=Fresh();r.owner=box(4);`, true, "initialized and mutable"},
}

func testMutableOwnerFieldInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var cases []standardTextCompilerInput
	path := writeSourceModules(t, mutableOwnerFieldFiles())
	cases = append(cases, standardTextCompilerInput{path + "/main.kirsrc", false})
	for i, c := range mutableOwnerFieldRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			source := mutableOwnerFieldPrelude + `function result():int64{` + c.body + `return 0;}`
			dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
			path := dir + "/main.kirsrc"
			cases = append(cases, standardTextCompilerInput{path, c.frontend})
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) {
				t.Fatalf("expected %q with no partial output: %v", c.diagnostic, err)
			}
			if !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatal("expected checked-KIR rejection", err)
			}
		})
	}
	t.Logf("%d source rejections; %d compiler-memory graphs including the accepted module graph", len(mutableOwnerFieldRejections), len(cases))
	return cases
}

// Keep these files within the compiler-memory subtest's own lifetime. Inputs
// created by earlier sibling subtests have already been cleaned up.
func mutableOwnerFieldCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, mutableOwnerFieldFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range mutableOwnerFieldRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": mutableOwnerFieldPrelude + `function result():int64{` + c.body + `return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}

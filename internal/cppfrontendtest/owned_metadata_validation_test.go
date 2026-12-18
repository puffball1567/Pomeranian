package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const ownedMetadataPrelude = `type R={owner:Box<int64>,tag:int64,rows:[2]int64,text:string};function Fresh():R{return {owner:box(1),tag:2,rows:[0,1],text:"ready"};}function Mutate(r:R):int64{r.tag+=1;return r.tag;}function Take(r:R):int64{const s=r;return s.tag;}function Add(p:Box<int64>):int64{boxWrite(p,boxRead(p)+1);return boxRead(p);}function Pair(a:R,b:R):int64{a.tag+=1;return b.tag;}`

var ownedMetadataRejections = []struct {
	body, diagnostic string
	frontend         bool
}{
	{`const r=Fresh();r.tag=4;`, "initialized and mutable", true},
	{`const r=Fresh();r.rows[0]+=4;`, "initialized and mutable", true},
	{`const r=Fresh();Mutate(r);`, "read-only", false},
	{`let r=Fresh();const moved=r;r.tag=4;`, "used after consume", false},
	{`let r=Fresh();const moved=r;r.rows[0]=4;`, "used after consume", false},
	{`let r=Fresh();r.tag=Take(r);`, "cannot mutate or consume", false},
	{`let r=Fresh();r.tag+=Mutate(r);`, "cannot mutate or consume", false},
	{`let r=Fresh();r.tag=Add(r.owner);`, "cannot mutate or consume", false},
	{`let r=Fresh();r.rows[Mutate(r)%2]=4;`, "cannot mutate or consume", false},
	{`let r=Fresh();r.rows[Take(r)%2]+=4;`, "cannot mutate or consume", false},
	{`let r=Fresh();Pair(r,r);`, "incompatible within one expression", false},
	{`let r=Fresh();const n=Mutate(r)+boxRead(r.owner);`, "incompatible within one expression", false},
	{`const r=Fresh();r.owner=box(4);`, "initialized and mutable", true},
}

func ownedMetadataCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, ownedMetadataFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range ownedMetadataRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": ownedMetadataPrelude + `function result():int64{` + c.body + `return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}

func testOwnedMetadataInputs(t *testing.T) {
	cases := ownedMetadataCompilerCases(t)
	for i, c := range ownedMetadataRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || (!c.frontend && !strings.Contains(err.Error(), "KIR")) {
				t.Fatalf("expected %q at the declared validation stage with no partial output: %v", c.diagnostic, err)
			}
		})
	}
	t.Logf("%d source rejections; compiler-memory inputs are recreated within their own subtest lifetime", len(ownedMetadataRejections))
}

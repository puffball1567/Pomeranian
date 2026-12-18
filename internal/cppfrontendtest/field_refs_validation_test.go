package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const fieldRefPrelude = `type R={owner:Box<int64>,other:Box<int64>,tag:int64};function Fresh():R{return {owner:box(1),other:box(2),tag:3};}function ReadView(v:Ref<int64>):int64{return refRead(v).value;}function Mutate(r:R):int64{r.owner=box(4);return boxRead(r.owner);}function Both(v:Ref<int64>,r:R):int64{return ReadView(v)+Mutate(r);}`

var fieldRefRejections = []struct {
	body, diagnostic string
	frontend         bool
}{
	{`const view=boxRef(Fresh().owner);`, "not a temporary or selected", true},
	{`let r=Fresh();let s=Fresh();const view=boxRef((true?r:s).owner);`, "not a temporary or selected", true},
	{`let r=Fresh();const moved=r;const view=boxRef(r.owner);`, "used after consume", false},
	{`let r=Fresh();const view=boxRef(r.owner);boxWrite(r.owner,4);`, "live read-only reference", false},
	{`let r=Fresh();const view=boxRef(r.owner);boxWrite(r.other,4);`, "live read-only reference", false},
	{`let r=Fresh();const view=boxRef(r.owner);r.owner=box(4);`, "live read-only reference", false},
	{`let r=Fresh();const view=boxRef(r.owner);r.tag=4;`, "live read-only reference", false},
	{`let r=Fresh();const view=boxRef(r.owner);const moved=r;`, "live read-only reference", false},
	{`let r=Fresh();const view=boxRef(r.owner);const moved={...r};`, "live read-only reference", false},
	{`let r=Fresh();const view=boxRef(r.owner);r=Fresh();`, "live read-only reference", false},
	{`let r=Fresh();const view=boxRef(r.owner);Mutate(r);`, "live read-only reference", false},
	{`let r=Fresh();const view=boxRef(r.owner);const alias=view;ReadView(alias);Mutate(r);`, "live read-only reference", false},
	{`let r=Fresh();const view=boxRef(r.owner);Both(view,r);`, "live read-only reference", false},
	{`let r=Fresh();Both(boxRef(r.owner),r);`, "incompatible within one expression", false},
	{`let r=Fresh();const view=boxRef(r.owner);const list=[view];`, "array requires", true},
	{`let r=Fresh();const view=boxRef(r.owner);const cb=():int64=>ReadView(view);`, "Ref captures require", true},
}

func fieldRefCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, fieldRefFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range fieldRefRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": fieldRefPrelude + `function result():int64{` + c.body + `return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}

func testFieldRefInputs(t *testing.T) {
	cases := fieldRefCompilerCases(t)
	for i, c := range fieldRefRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || (!c.frontend && !strings.Contains(err.Error(), "KIR")) {
				t.Fatalf("expected %q at declared validation stage: %v", c.diagnostic, err)
			}
		})
	}
	t.Logf("%d source rejections; compiler-memory graphs recreated within their own subtest lifetime", len(fieldRefRejections))
}

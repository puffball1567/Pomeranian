package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var refSelectionRejections = []struct {
	body, diagnostic string
	frontend         bool
}{
	{`let r=Fresh();let s=Fresh();const v=true?boxRef(r.owner):boxRef(s.owner);Mutate(r);`, "live read-only reference", false},
	{`let r=Fresh();let s=Fresh();const v=false?boxRef(r.owner):boxRef(s.owner);Mutate(s);`, "live read-only reference", false},
	{`let r=Fresh();let s=Fresh();const empty:Ref<int64>=null;const v=true?boxRef(r.owner):empty;const alias=v;ReadView(alias);r=Fresh();`, "live read-only reference", false},
	{`let r=Fresh();let s=Fresh();const v=true?boxRef(r.owner):boxRef(s.owner);const alias=v;const moved=s;`, "live read-only reference", false},
	{`let r=Fresh();let s=Fresh();const v=true?boxRef(r.owner):boxRef(s.owner);r.tag=4;`, "live read-only reference", false},
	{`let r=Fresh();let s=Fresh();const v=true?boxRef(r.owner):boxRef(s.owner);boxWrite(s.other,4);`, "live read-only reference", false},
	{`let r=Fresh();let s=Fresh();const v=true?boxRef(r.owner):boxRef(s.owner);s.owner=box(9);`, "live read-only reference", false},
	{`let r=Fresh();let s=Fresh();Both(true?boxRef(r.owner):boxRef(s.owner),s);`, "incompatible within one expression", false},
	{`let r=Fresh();let s=Fresh();const moved=s;const v=true?boxRef(r.owner):boxRef(s.owner);`, "used after consume", false},
	{`let r=Fresh();let s=Fresh();const v=true?boxRef(r.owner):boxRef(Fresh().owner);`, "not a temporary or selected", true},
	{`let r=Fresh();let s=Fresh();const v=true?boxRef(r.owner):boxRef(s.owner);const list=[v];`, "array requires", true},
	{`let r=Fresh();let s=Fresh();const v=true?boxRef(r.owner):boxRef(s.owner);const cb=():int64=>ReadView(v);`, "Ref captures require", true},
}

func refSelectionCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, refSelectionFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range refSelectionRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": fieldRefPrelude + `function result():int64{` + c.body + `return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}

func testRefSelectionInputs(t *testing.T) {
	cases := refSelectionCompilerCases(t)
	for i, c := range refSelectionRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || (!c.frontend && !strings.Contains(err.Error(), "KIR")) {
				t.Fatalf("want %q at declared stage; got %v; output=%s", c.diagnostic, err, out)
			}
		})
	}
}

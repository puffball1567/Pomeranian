package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var borrowLoopRejections = []struct {
	body, diagnostic string
	frontend         bool
}{
	{`let r=Fresh();while(false){const moved=r;}`, "ownership backedges", false},
	{`let r=Fresh();for(let i=0;i<2;i++){const moved={...r};}`, "ownership backedges", false},
	{`let r=Fresh();do{Mutate(r);const moved=r;break;}while(false);ReadView(boxRef(r.owner));`, "used after consume", false},
	{`let r=Fresh();while(false){if(true){const moved=r;continue;}}`, "ownership backedges", false},
	{`let r=Fresh();while(false){const moved=r;if(true){continue;}r=Fresh();}`, "ownership backedges", false},
	{`let r=Fresh();while(false){Both(boxRef(r.owner),r);}`, "incompatible within one expression", false},
	{`let r=Fresh();const view=boxRef(r.owner);while(false){Mutate(r);}`, "live read-only reference", false},
	{`let r=Fresh();let s=Fresh();const view=true?boxRef(r.owner):boxRef(s.owner);for(let i=0;i<2;i++){s.owner=box(4);}`, "live read-only reference", false},
	{`let r=Fresh();while(false){let local=Fresh();while(false){const moved=local;}}`, "ownership backedges", false},
	{`let r=Fresh();const moved=r;while(boxRead(r.owner)>0){break;}`, "used after consume", false},
	{`let r=Fresh();while(false){const local=Fresh();const moved=local;ReadView(boxRef(local.owner));}`, "used after consume", false},
	{`let r=Fresh();while(false){const view=boxRef(Fresh().owner);}`, "not a temporary or selected", true},
	{`while(false){const local=box(1);}boxRead(local);`, "unknown", true},
	{`let r=Fresh();while(false){const view=boxRef(r.owner);const cb=():int64=>ReadView(view);}`, "Ref captures require", true},
}

func borrowLoopCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, borrowLoopFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range borrowLoopRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": fieldRefPrelude + `function result():int64{` + c.body + `return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testBorrowLoopInputs(t *testing.T) {
	cases := borrowLoopCompilerCases(t)
	for i, c := range borrowLoopRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || (!c.frontend && !strings.Contains(err.Error(), "KIR")) {
				t.Fatalf("want %q at declared stage; got %v; output=%s", c.diagnostic, err, out)
			}
		})
	}
}

package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const borrowSwitchPrelude = fieldRefPrelude + `function Take(r:R):int64{const moved=r;return boxRead(moved.owner);}`

var borrowSwitchRejections = []struct {
	body, diagnostic string
	frontend         bool
}{
	{`let r=Fresh();switch(Take(r)){default:break;}ReadView(boxRef(r.owner));`, "used after consume", false},
	{`let r=Fresh();switch(int64(0)){case Take(r):break;}ReadView(boxRef(r.owner));`, "used after consume", false},
	{`let r=Fresh();switch(0){default:{const moved=r;}}ReadView(boxRef(r.owner));`, "used after consume", false},
	{`let r=Fresh();switch(0){case 0:{const moved={...r};}default:break;}ReadView(boxRef(r.owner));`, "used after consume", false},
	{`let r=Fresh();switch(0){default:{if(true){Take(r);break;}}}ReadView(boxRef(r.owner));`, "used after consume", false},
	{`let r=Fresh();switch(0){default:{if(true){Take(r);break;}r=Fresh();}}ReadView(boxRef(r.owner));`, "used after consume", false},
	{`let r=Fresh();switch(0){default:{while(false){Take(r);}}}`, "ownership backedges", false},
	{`let r=Fresh();while(false){switch(0){default:Take(r);}}`, "ownership backedges", false},
	{`switch(0){default:{let local=Fresh();switch(0){default:{const moved=local;}}ReadView(boxRef(local.owner));}}`, "used after consume", false},
	{`let r=Fresh();const view=boxRef(r.owner);switch(0){default:Mutate(r);}`, "live read-only reference", false},
	{`let r=Fresh();let s=Fresh();const view=true?boxRef(r.owner):boxRef(s.owner);switch(0){default:{s.owner=box(4);}}`, "live read-only reference", false},
	{`let r=Fresh();switch(0){default:Both(boxRef(r.owner),r);}`, "incompatible within one expression", false},
	{`let r=Fresh();const moved=r;switch(boxRead(r.owner)){default:break;}`, "used after consume", false},
	{`switch(0){default:{const local=Fresh();const moved=local;ReadView(boxRef(local.owner));}}`, "used after consume", false},
	{`switch(0){default:{const view=boxRef(Fresh().owner);}}`, "not a temporary or selected", true},
	{`switch(0){case 0:{const local=box(1);}case 1:{boxRead(local);}break;}`, "unknown", true},
	{`let r=Fresh();switch(0){default:{const view=boxRef(r.owner);const cb=():int64=>ReadView(view);}}`, "Ref captures require", true},
}

func borrowSwitchCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, borrowSwitchFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range borrowSwitchRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": borrowSwitchPrelude + `function result():int64{` + c.body + `return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testBorrowSwitchInputs(t *testing.T) {
	cases := borrowSwitchCompilerCases(t)
	for i, c := range borrowSwitchRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || (!c.frontend && !strings.Contains(err.Error(), "KIR")) {
				t.Fatalf("want %q at declared stage; got %v; output=%s", c.diagnostic, err, out)
			}
		})
	}
}

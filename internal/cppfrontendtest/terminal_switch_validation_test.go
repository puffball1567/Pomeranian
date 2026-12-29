package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const terminalSwitchPrelude = borrowSwitchPrelude + `function ReturnR(r:R):R{switch(0){default:return r;}}function Pair(a:R,b:R):R{switch(true){default:return a;}}`

var terminalSwitchRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function Bad(r:R):int64{switch(0){default:{const moved=r;}}return boxRead(r.owner);}`, "used after consume", false},
	{`function Bad(r:R):int64{switch(0){default:{Take(r);break;}}return boxRead(r.owner);}`, "used after consume", false},
	{`function Bad(r:R,flag:boolean):int64{switch(0){default:{if(flag){const moved=r;break;}}}return boxRead(r.owner);}`, "used after consume", false},
	{`function Bad(r:R):R{switch(0){case 0:{const moved=r;}default:return r;}}`, "used after consume", false},
	{`function Bad(r:R):int64{switch(Take(r)){default:return boxRead(r.owner);}}`, "used after consume", false},
	{`function Bad(r:R):int64{switch(int64(0)){case Take(r):return 0;default:return boxRead(r.owner);}}`, "used after consume", false},
	{`function Bad(r:R):R{const view=boxRef(r.owner);switch(0){default:return r;}}`, "live read-only reference", false},
	{`function Bad(r:R):Box<int64>{switch(0){default:return r.owner;}}`, "partial moves", false},
	{`function Bad(r:R):R{switch(0){default:return Pair(r,r);}}`, "incompatible within one expression", false},
	{`function Bad(r:R):int64{switch(0){default:{const taken=r;return boxRead(r.owner);}}}`, "used after consume", false},
	{`function Bad():R{let local=Fresh();const view=boxRef(local.owner);switch(0){default:return local;}}`, "live read-only reference", false},
	{`function Bad():int64{let source=Fresh();const selected=ReturnR(source);return boxRead(source.owner);}`, "used after consume", false},
	{`function Bad(r:R):R{while(true){switch(0){default:{const moved=r;continue;}}}return Fresh();}`, "ownership backedges", false},
	{`function Bad(r:R):int64{try{switch(0){default:{const moved=r;return boxRead(moved.owner);}}}catch(e){return 0;}}`, "try/catch cannot rebind or consume", false},
	{`function Bad():R{switch(0){default:{const view=boxRef(Fresh().owner);return Fresh();}}}`, "not a temporary or selected", true},
	{`function Bad():R{switch(0){case 0:{const local=Fresh();}case 1:return local;default:return Fresh();}}`, "unknown", true},
	{`function Bad(r:R):R{switch(0){default:{const view=boxRef(r.owner);const cb=():int64=>ReadView(view);return r;}}}`, "Ref captures require", true},
}

func terminalSwitchCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, terminalSwitchFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range terminalSwitchRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": terminalSwitchPrelude + c.source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testTerminalSwitchInputs(t *testing.T) {
	cases := terminalSwitchCompilerCases(t)
	for i, c := range terminalSwitchRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || (!c.frontend && !strings.Contains(err.Error(), "KIR")) {
				t.Fatalf("want %q at declared stage; got %v; output=%s", c.diagnostic, err, out)
			}
		})
	}
}

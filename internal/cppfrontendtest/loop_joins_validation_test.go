package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var loopJoinRejections = []struct{ source, diagnostic string }{
	{`function Bad(r:R):int64{while(false){Take(r);}return 0;}`, "ownership backedges"},
	{`function Bad(r:R,flag:boolean):int64{while(false){Take(r);if(flag){continue;}r=Fresh();}return 0;}`, "ownership backedges"},
	{`function Bad(r:R,flag:boolean):int64{while(false){Take(r);if(flag){break;}r=Fresh();}return boxRead(r.owner);}`, "used after consume"},
	{`function Bad(r:R):int64{while(false){switch(0){default:{Take(r);continue;}}}return 0;}`, "ownership backedges"},
	{`function Bad(r:R):int64{while(false){Take(r);switch(0){default:break;}}return 0;}`, "ownership backedges"},
	{`function Bad(r:R):int64{while(false){Take(r);while(false){continue;}}return 0;}`, "ownership backedges"},
	{`function Bad(r:R):int64{while(false){Take(r);while(false){break;}}return 0;}`, "ownership backedges"},
	{`function Bad(r:R):int64{const old=r;while(false){r=Fresh();}return boxRead(r.owner);}`, "used after consume"},
	{`function Bad(r:R):int64{while(Take(r)>0){r=Fresh();}return boxRead(r.owner);}`, "used after consume"},
	{`function Bad(r:R):int64{const view=boxRef(r.owner);while(false){Take(r);r=Fresh();}return 0;}`, "live read-only reference"},
	{`function Bad(r:R):int64{while(false){const field=r.owner;r=Fresh();}return 0;}`, "partial moves"},
	{`function Bad(r:R):int64{try{while(false){Take(r);r=Fresh();}}catch(e){return 0;}return 0;}`, "try/catch cannot rebind or consume"},
	{`function Bad():int64{let p=Fresh();const got=Use(p);return boxRead(p.owner);}function Use(r:R):int64{while(false){Take(r);r=Fresh();}return 0;}`, "used after consume"},
}

func loopJoinCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, loopJoinFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range loopJoinRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": borrowSwitchPrelude + c.source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", false})
	}
	return cases
}
func testLoopJoinInputs(t *testing.T) {
	cases := loopJoinCompilerCases(t)
	for i, c := range loopJoinRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q in KIR, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

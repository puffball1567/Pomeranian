package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var switchJoinRejections = []struct{ source, diagnostic string }{
	{`function Bad(r:R):int64{switch(0){default:{const taken=r;break;}}return boxRead(r.owner);}`, "used after consume"},
	{`function Bad(r:R,flag:boolean):int64{switch(0){default:{if(flag){Take(r);break;}r=Fresh();}}return boxRead(r.owner);}`, "used after consume"},
	{`function Bad(r:R):int64{switch(0){case 0:{Take(r);}case 1:{boxRead(r.owner);}break;default:break;}return 0;}`, "used after consume"},
	{`function Bad(r:R,key:int64):int64{const before=r;switch(key){case 0:{r=Fresh();}break;}return boxRead(r.owner);}`, "used after consume"},
	{`function Bad(r:R,key:int64):int64{const before=r;switch(key){case 0:{r=Fresh();}break;default:break;}return boxRead(r.owner);}`, "used after consume"},
	{`function Bad(r:R):int64{switch(0){default:{switch(0){default:Take(r);}boxRead(r.owner);}}return 0;}`, "used after consume"},
	{`function Bad(r:R):int64{const view=boxRef(r.owner);switch(0){default:{Take(r);r=Fresh();}}return 0;}`, "live read-only reference"},
	{`function Bad(r:R):int64{const view=boxRef(r.owner);switch(0){default:{r=Fresh();}}return 0;}`, "live read-only reference"},
	{`function Bad(r:R):int64{switch(0){default:{const taken=r.owner;r=Fresh();}}return 0;}`, "partial moves"},
	{`function Bad(r:R):int64{while(false){switch(0){default:{Take(r);if(true){continue;}r=Fresh();}}}return 0;}`, "ownership backedges"},
	{`function Bad(r:R):int64{try{switch(0){default:{Take(r);r=Fresh();}}}catch(e){return 0;}return 0;}`, "try/catch cannot rebind or consume"},
}

func switchJoinCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, switchJoinFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range switchJoinRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": borrowSwitchPrelude + c.source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", false})
	}
	return cases
}
func testSwitchJoinInputs(t *testing.T) {
	cases := switchJoinCompilerCases(t)
	for i, c := range switchJoinRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q in KIR, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

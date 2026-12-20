package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var sharedControlRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{while(false){sharedBox("bad");}return 0;}`, "SharedBox/WeakBox requires a concrete fixed-width integer, boolean, floating", true},
	{`function result():int64{for(let i=0;i<1;i++){weakBox(sharedBox(1));}return 0;}`, "SharedBox variable", true},
	{`function result():int64{let p=sharedBox(1);switch(0){default:weakRead(p);}return 0;}`, "matching handle type", true},
	{`function result():int64{do{const r={owner:sharedBox(1)};}while(false);return 0;}`, "shared/weak aggregate storage", true},
	{`function result():int64{while(false){let a:Array<SharedBox<int64> >=[];}return 0;}`, "Array requires", true},
	{`function id<T>(p:T):T{return p;}function result():int64{switch(0){default:id(sharedBox(1));}return 0;}`, "shared/weak generic specialization", true},
	{`function copy(p:SharedBox<int64>):SharedBox<int64>{return p;}function result():int64{while(false){const f=copy;}return 0;}`, "shared/weak function values", true},
	{`function result():int64{let p=sharedBox(1);while(false){const f=():int64=>sharedRead(p).value;}return 0;}`, "shared/weak captures", true},
	{`function result():int64{const p=sharedBox(1);while(false){p=null;}return 0;}`, "assignment to const", true},
	{`function result():int64{let w:WeakBox<int64>=null;switch(w==null){default:break;}return 0;}`, "null comparison requires", true},
	{`function result():int64{switch(0){case 0:{const local=sharedBox(1);}case 1:{weakBox(local);}break;}return 0;}`, "unknown", true},
	{`function result():int64{while(false){const p=sharedBox(1);sharedWrite(p,2);}return 0;}`, "unknown function", true},
	{`function result():int64{const p=sharedBox(1);while(false){const view=boxRef(p);}return 0;}`, "Box variable", true},
	{`function result():int64{let p=box(1);let shared=sharedBox(2);while(false){sharedRead(shared);const moved=p;}return 0;}`, "ownership backedges", false},
	{`function result():int64{let p=sharedBox(1);try{switch(0){default:{p=null;}}}catch(e){return 0;}return 0;}`, "try/catch cannot rebind or consume", false},
}

func sharedControlCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, sharedControlFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range sharedControlRejections {
		source := strings.ReplaceAll(c.source, ">=", "> =")
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testSharedControlInputs(t *testing.T) {
	cases := sharedControlCompilerCases(t)
	for i, c := range sharedControlRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || (!c.frontend && !strings.Contains(err.Error(), "KIR")) {
				t.Fatalf("want %q at declared stage, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

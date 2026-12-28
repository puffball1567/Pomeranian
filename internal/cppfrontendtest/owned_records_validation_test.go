package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedRecordsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prelude := `type R={p:Box<int64>,n:int64};function make():R{return {p:box(3),n:7};}function read(r:R):int64{return boxRead(r.p);}function pass(r:R):R{return r;}function take(p:Box<int64>):int64{const q=p;return boxRead(q);}`
	for i, c := range []struct{ code, diagnostic string }{
		{`const a=make();const b=a;return read(a);`, "used after consume"},
		{`const p:Box<int64>=box(1);const a:R={p:p,n:0};return boxRead(p);`, "used after consume"},
		{`const p=box(1);const a={p:p,q:p};return 0;`, "incompatible within one expression"},
		{`const a=make();return take(a.p);`, "partial moves"},
		{`const a=make();const p=a.p;return boxRead(p);`, "partial moves"},
		{`const a=make();a.n=8;return read(a);`, "initialized and mutable"},
		{`const a=make();a.p=box(8);return read(a);`, "initialized and mutable"},
		{`let a=make();a=a;return 0;`, "using itself"},
		{`const a=make();const b=pass(a);return a.n;`, "used after consume"},
		{`const a=make();const b={...a};return read(a);`, "used after consume"},
		{`const a=make();const b=[a];return 0;`, "arrays of owning records"},
		{`const a=make();const b={inner:a};return 0;`, "nested owning record"},
		{`const a=make();const b:R=true?a:a;return read(a);`, "used after consume"},
		{`const a=make();const b=pass(a);return read(a)+read(b);`, "used after consume"},
		{`const a=make();const b=pass(a);while(false){const moved=b;}return 0;`, "ownership backedges"},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp"}, strings.NewReader(prelude+`function result():int64{`+c.code+`}`))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) {
				t.Fatalf("rejection=%v, want %q; output=%s", err, c.diagnostic, out)
			}
		})
	}
}

func TestCPPFrontendOwnedRecordsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{ownedRecordSource, false},
		{`type R={p:Box<int64>};function make():R{return {p:box(7)};}function result():int64{return boxRead(make().p);}`, false},
		{`type R={p:Box<int64>};type Bad={r:R};function result():int64{return 0;}`, true},
		{`type R={p:Box<int64>};type Bad=[1]R;function result():int64{return 0;}`, true},
	})
}

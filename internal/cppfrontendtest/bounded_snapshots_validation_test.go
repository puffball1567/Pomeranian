package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const boundedSnapshotPrelude = `import cpp {Step} from "argument_trace";type R={owner:Box<int64>,other:Box<int64>};function Fresh():R{return {owner:box(1),other:box(2)};}function Borrow(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}function Mutate(p:Box<int64>,n:int64):int64{boxWrite(p,n);return n;}function Drop(p:Box<int64>,n:int64):int64{const q=p;return boxRead(q)+n;}function Pass(p:BoundedBox<int64>):BoundedBox<int64>{return p;}function Probe(p:BoundedBox<int64>,n:int64):int64{return boxReadChecked(p).value+n;}`

var boundedSnapshotRejections = []struct {
	body, diagnostic string
	frontend         bool
}{
	{`let r=Fresh();return Drop(r.owner,boxReadChecked(tryBox(2)).value);`, "scalar argument trees", false},
	{`let r=Fresh();return Mutate(r.owner,boxReadChecked(tryBox(boxRead(r.other))).value);`, "incompatible within one expression", false},
	{`const p:Box<int64>=box(1);return Mutate(p,boxReadChecked(tryBox(2)).value);`, "read-only", false},
	{`let p:Box<int64>=box(1);const ref=boxRef(p);return Mutate(p,boxReadChecked(tryBox(2)).value);`, "live read-only reference", false},
	{`let p:Box<int64>=box(1);const result=Drop(p,boxReadChecked(tryBox(2)).value);return boxRead(p);`, "used after consume", false},
	{`let p:BoundedBox<int64>=tryBox(1);return Probe(p,boxReadChecked(true?p:tryBox(int64(2))).value);`, "incompatible within one expression", false},
	{`let p:Box<int64>=box(1);let a=tryBox(2);let b=tryBox(3);const result=Borrow(p,boxReadChecked(true?a:b).value);return boxHas(a)?result:0;`, "used after consume", false},
	{`const p=tryBox(1);const f=():boolean=>boxHas(p);return f()?1:0;`, "ownership signature", true},
}

func boundedSnapshotCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, boundedSnapshotFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range boundedSnapshotRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": boundedSnapshotPrelude + `function result():int64{` + c.body + `}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}

func testBoundedSnapshotInputs(t *testing.T) {
	cases := boundedSnapshotCompilerCases(t)
	catalog := ownerArgumentCatalog(t)
	capacity := uint32(1)
	for i, c := range boundedSnapshotRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp", CPPBindings: catalog, BoxSlots: &capacity}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

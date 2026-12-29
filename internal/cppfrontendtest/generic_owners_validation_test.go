package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const genericOwnerPrelude = `import cpp {Step} from "argument_trace";type R={owner:Box<int64>,other:Box<int64>};function Fresh():R{return {owner:box(1),other:box(2)};}function Read<T>(p:Box<int64>,value:T):T{boxRead(p);return value;}function Update<T>(p:Box<int64>,n:int64,value:T):T{boxWrite(p,n);return value;}function Drop<T>(p:Box<int64>,value:T):T{const q=p;boxRead(q);return value;}`

var genericOwnerRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{let p:Box<int64>=box(1);return Update<int64>(p,Step(1,2),Read<int64>(p,3));}`, "incompatible within one expression", false},
	{`function result():int64{const p:Box<int64>=box(1);return Update<int64>(p,Step(1,2),3);}`, "read-only", false},
	{`function result():int64{let p:Box<int64>=box(1);const ref=boxRef(p);return Update<int64>(p,Step(1,2),3);}`, "live read-only reference", false},
	{`function result():int64{let p:Box<int64>=box(1);const value=Drop<int64>(p,Step(1,2));return boxRead(p);}`, "used after consume", false},
	{`function result():int64{let r=Fresh();return Drop<int64>(r.owner,Step(1,2));}`, "scalar argument trees", false},
	{`function result():int64{let r=Fresh();return Update<int64>(r.owner,Step(1,2),Read<int64>(r.other,3));}`, "incompatible within one expression", false},
	{`function Side<T>(value:T):T{Step(1,2);return value;}function Symbolic<T>(p:Box<int64>,value:T):T{return Read<T>(p,Side<T>(value));}function result():int64{let p:Box<int64>=box(1);return Symbolic<int64>(p,2);}`, "scalar argument trees", false},
	{`function result():int64{let p:Box<int64>=box(1);const value=Read<Box<int64>>(p,box(2));return boxRead(value);}`, "generic specialization", false},
	{`function result():int64{let p:Box<int64>=box(1);const fn=Read<int64>;return fn(p,Step(1,2));}`, "ownership signature", true},
	{`function result():int64{const r=Fresh();return Update<int64>(r.owner,Step(1,2),3);}`, "read-only local", false},
}

func genericOwnerCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, genericOwnerFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range genericOwnerRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": genericOwnerPrelude + c.source})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testGenericOwnerInputs(t *testing.T) {
	cases := genericOwnerCompilerCases(t)
	catalog := ownerArgumentCatalog(t)
	for i, c := range genericOwnerRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp", CPPBindings: catalog}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}

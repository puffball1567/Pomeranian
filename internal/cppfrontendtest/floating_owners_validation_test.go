package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var floatingOwnerRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{let p=box(1.5);boxWrite(p,float32(2.5));return 0;}`, "payload type mismatch", true},
	{`function result():int64{let p:Box<float32>=box(float64(1.5));return 0;}`, "contextual Box type", true},
	{`function result():int64{let p=tryBox(float32(1.5));boxWriteChecked(p,float64(2.5));return 0;}`, "payload mismatch", true},
	{`function result():int64{const a:Ref<float32>=null;const b:Ref<float64>=null;refEqual(a,b);return 0;}`, "matching Ref payloads", true},
	{`function result():int64{const a=sharedBox(float32(1.5));const b=sharedBox(float64(1.5));sharedEqual(a,b);return 0;}`, "matching handle types", true},
	{`function result():int64{let p=box(1.5);const view=boxRef(p);boxWrite(p,2.5);return 0;}`, "live read-only reference", false},
	{`function Take(p:Box<float64>):float64{const q=p;return boxRead(q);}function result():int64{let p=box(1.5);Take(p);boxRead(p);return 0;}`, "used after consume", false},
	{`function result():int64{const view=boxRef(box(float32(1.5)));return 0;}`, "not a temporary or selected", true},
	{`type R={owner:Box<float64>,other:Box<float64>};function result():int64{let r:R={owner:box(1.5),other:box(2.5)};const view=boxRef(r.other);r.owner=box(3.5);return 0;}`, "live read-only reference", false},
	{`function result():int64{let p=tryBox(1.5);const q=p;boxHas(p);return 0;}`, "used after consume", false},
	{`function result():int64{const p=box(1.5);boxWrite(p,2.5);return 0;}`, "read-only local", false},
	{`function result():int64{const values=[box(1.5)];return 0;}`, "array requires", true},
	{`function result():int64{const p=sharedBox(1.5);const record={p:p};return 0;}`, "shared/weak aggregate storage", true},
	{`function result():int64{const p=box(complex64(1,2));return 0;}`, "Box requires a concrete fixed-width integer, boolean, floating, string", true},
	{`function result():int64{let p:Box<Array<string>>;return 0;}`, "Box requires a concrete fixed-width integer, boolean, floating, string", true},
	{`function result():int64{const p=new Channel<complex64>(1);return 0;}`, "Channel requires", true},
}

func floatingOwnerCompilerCases(t *testing.T) []standardTextCompilerInput {
	d := writeSourceModules(t, floatingOwnerFiles())
	cases := []standardTextCompilerInput{{d + "/main.kirsrc", false}}
	for _, source := range floatingOwnerPromotions() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{d + "/main.kirsrc", false})
	}
	for _, c := range floatingOwnerRejections {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": c.source})
		cases = append(cases, standardTextCompilerInput{d + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testFloatingOwnerInputs(t *testing.T) {
	cases := floatingOwnerCompilerCases(t)
	capacity := uint32(1)
	for i, c := range floatingOwnerRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[1+len(floatingOwnerPromotions())+i].path, Emit: "cpp", BoxSlots: &capacity}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q; got %v", c.diagnostic, err)
			}
		})
	}
}

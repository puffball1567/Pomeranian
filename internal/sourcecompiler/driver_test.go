package sourcecompiler

import (
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"io"
	"strings"
	"testing"
)

func TestOptions(t *testing.T) {
	for _, o := range []Options{{Emit: "cpp"}, {Frontend: "f", Emit: "go"}, {Frontend: "f", Emit: "kir", Header: true, Library: "api"}, {Frontend: "f", Emit: "cpp", Header: true}, {Frontend: "f", Emit: "cpp", Library: "api", Executable: true}, {Frontend: "f", Emit: "kir", Executable: true}} {
		if o.Validate() == nil {
			t.Fatalf("accepted %+v", o)
		}
	}
}

func sampleModule() kir.Module {
	return kir.Module{Version: kir.Version, Name: "driver", Entry: "result", Functions: []kir.Function{{Name: "result", Symbol: "result", Result: kir.TypeI64, ExportC: true, Body: []kir.Statement{{Op: "return", Value: &kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "42"}}}}}}
}

func TestEmission(t *testing.T) {
	for _, format := range []string{"kir", "cpp"} {
		for _, exe := range []bool{false, true} {
			o := Options{Frontend: "unused", Emit: format, Executable: exe}
			out, err := Emit(o, sampleModule())
			if format == "kir" && exe {
				if err == nil {
					t.Fatal("invalid mode accepted")
				}
				continue
			}
			if err != nil || len(out) == 0 {
				t.Fatalf("%s: %v", format, err)
			}
		}
	}
	m := sampleModule()
	m.Entry = ""
	m.Library = true
	m.Functions[0].ExportC = false
	m.Exports = []kir.Export{{Name: "value", Symbol: "result"}}
	for _, header := range []bool{false, true} {
		out, err := Emit(Options{Frontend: "unused", Emit: "cpp", Library: "api", Header: header}, m)
		if err != nil || !strings.Contains(string(out), "namespace api") {
			t.Fatalf("library: %v", err)
		}
	}
	if _, err := Emit(Options{Frontend: "unused", Emit: "cpp"}, m); err == nil {
		t.Fatal("mode mismatch accepted")
	}
	if _, err := Emit(Options{Frontend: "unused", Emit: "kir", Library: "std"}, m); err == nil {
		t.Fatal("invalid namespace accepted")
	}
}

func TestLimits(t *testing.T) {
	if err := (Options{Frontend: "unused", Emit: "cpp", PointerBits: 16}).Validate(); err == nil {
		t.Fatal("invalid pointer width")
	}
	if _, err := Emit(Options{Frontend: "unused", Emit: "cpp", PointerBits: 64}, sampleModule()); err == nil {
		t.Fatal("missing pointer contract accepted")
	}
	o := Options{Frontend: "nonexistent-frontend", Emit: "cpp"}
	if out, err := Generate(context.Background(), o, strings.NewReader(strings.Repeat("x", SourceLimit+1))); err == nil || out != nil || !strings.Contains(err.Error(), "source exceeds") {
		t.Fatalf("input limit: %v", err)
	}
	b := boundedBuffer{limit: 3}
	if _, err := b.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Write([]byte("d")); err == nil || !b.overflow || b.String() != "abc" {
		t.Fatal("output limit")
	}
	stream := boundedBuffer{limit: 3}
	// Hide WriterTo to exercise io.Copy's destination capability selection.
	if _, err := io.Copy(&stream, struct{ io.Reader }{strings.NewReader("abcdef")}); err == nil || !stream.overflow || stream.Len() > 3 {
		t.Fatal("streaming output bypassed limit")
	}
}

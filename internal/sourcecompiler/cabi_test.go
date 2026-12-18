package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCABIHeaderMode(t *testing.T) {
	m := sampleModule()
	m.Library = true
	m.Entry = ""
	m.Exports = []kir.Export{{Name: "answer", Symbol: "result"}}
	m.Functions[0].ExportSymbol = "answer"
	o := Options{Frontend: "unused", Emit: "cpp", Library: "api", CABIHeader: true}
	out, err := Emit(o, m)
	if err != nil || !strings.Contains(string(out), "int64_t answer(void)") || strings.Contains(string(out), "namespace") {
		t.Fatalf("header: %v %s", err, out)
	}
	for _, invalid := range []Options{{Frontend: "f", Emit: "cpp", CABIHeader: true}, {Frontend: "f", Emit: "kir", Library: "api", CABIHeader: true}, {Frontend: "f", Emit: "cpp", Library: "api", CABIHeader: true, Header: true}} {
		if invalid.Validate() == nil {
			t.Fatal("invalid header options")
		}
	}
	m.Functions[0].ExportC = false
	m.Functions[0].ExportSymbol = ""
	if _, err := Emit(o, m); err == nil {
		t.Fatal("empty C API accepted")
	}
}

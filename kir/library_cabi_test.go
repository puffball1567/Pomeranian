package kir

import (
	"strings"
	"testing"
)

func TestLibraryCABIContract(t *testing.T) {
	m := scalarLibrary()
	m.Functions[0].ExportC = true
	m.Functions[0].ExportSymbol = "answer"
	a, err := EmitLibrary(m, BackendCPP, "api")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(a.Source), `extern "C" std::int64_t answer() noexcept`) || !strings.Contains(string(a.Header), "namespace api") {
		t.Fatal("missing dual exports")
	}
	h, err := EmitCABIHeader(m)
	if err != nil || !strings.Contains(string(h), "int64_t answer(void)") {
		t.Fatalf("header: %v %s", err, h)
	}
	if _, err := EmitLibrary(m, BackendGo, "api"); err == nil {
		t.Fatal("Go accepted C ABI library")
	}
	if _, err := EmitLibrary(m, BackendCPP, "answer"); err == nil {
		t.Fatal("namespace collision")
	}
	m.Functions[0].ExportSymbol = "hidden"
	if Validate(m) == nil {
		t.Fatal("unlisted export")
	}
	for _, name := range []string{"main", "std", "kir_private", "source_fn_0", "_reserved"} {
		m.Functions[0].ExportSymbol = name
		m.Exports[0].Name = name
		if Validate(m) == nil {
			t.Fatalf("reserved %s", name)
		}
	}
}

func TestLibraryCABIDirectExports(t *testing.T) {
	m := scalarLibrary()
	m.Functions[0].ExportC = true
	m.Functions[0].ExportSymbol = "answer"
	m.Exports = append(m.Exports, Export{Name: "flag", Symbol: "identity"})
	m.Functions = append(m.Functions, Function{
		Name: "flag", Symbol: "identity", ExportC: true, ExportSymbol: "flag",
		Parameters: []Value{{Name: "x", Type: TypeBool, Ownership: OwnershipValue}},
		Result:     TypeBool, Body: []Statement{ownedReturn(ownedVar("x", TypeBool))},
	})
	a, err := EmitLibrary(m, BackendCPP, "api")
	if err != nil {
		t.Fatal(err)
	}
	source := string(a.Source)
	// bool uses the native type on both sides, so it needs no adapter.
	if strings.Contains(source, "kir_library_callable_0") || !strings.Contains(source, "return ::answer();") ||
		strings.Contains(source, "kir_library_callable_1") || !strings.Contains(source, "return ::flag(") {
		t.Fatalf("unexpected C entry selection: %s", source)
	}
	if m.Functions[0].Symbol != "result" || m.Exports[0].Symbol != "result" {
		t.Fatal("emission changed the input module")
	}
	runGeneratedCPP(t, append(a.Source, []byte(`
extern "C" std::uint32_t kir_result() noexcept {
    return ::answer() == 42 && api::answer() == 42 &&
           ::flag(255) == 1 && ::flag(0) == 0 && api::flag(true) ? 42u : 0u;
}
`)...), "42")
}

func TestLibraryCABIRetainsPrivateCallTargets(t *testing.T) {
	m := scalarLibrary()
	m.Functions[0].ExportC = true
	m.Functions[0].ExportSymbol = "answer"
	m.Exports = append(m.Exports, Export{Name: "readAnswer", Symbol: "reader"})
	m.Functions = append(m.Functions, Function{
		Name: "readAnswer", Symbol: "reader", Result: TypeI64,
		Body: []Statement{ownedReturn(ownedCall("result", TypeI64))},
	})
	a, err := EmitLibrary(m, BackendCPP, "api")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(a.Source), "kir_library_callable_0") {
		t.Fatal("internal caller lost its private target")
	}
	for _, s := range []Statement{
		{Post: []Statement{{KoichiroCalls: []string{"result"}}}},
		{Else: []Statement{{Value: &Expression{Op: "function-ref", Target: "result"}}}},
	} {
		m.Functions[1].Body = []Statement{s}
		if len(directLibraryCExports(m)) != 0 {
			t.Fatalf("missed nested callback target in %v", s)
		}
	}
}

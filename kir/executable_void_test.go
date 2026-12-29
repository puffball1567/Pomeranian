package kir

import (
	"bytes"
	"testing"
)

func TestVoidExecutableEntry(t *testing.T) {
	module := Module{Version: Version, Name: "task", Entry: "work", Functions: []Function{
		{Name: "main", Symbol: "work", Result: TypeVoid, ExportC: true, Body: []Statement{{Op: "return"}}},
	}}
	for _, test := range []struct {
		backend Backend
		driver  string
		print   string
	}{
		{BackendCPP, "int main(){kir_executable_0(); return 0;}", "std::printf"},
		{BackendGo, "func main(){kir_callable_0()}", "kir_console"},
	} {
		code, err := EmitExecutable(module, test.backend)
		if err != nil || !bytes.Contains(code, []byte(test.driver)) || bytes.Contains(code, []byte(test.print)) {
			t.Fatalf("%s void driver: %v\n%s", test.backend, err, code)
		}
	}
}

func TestCPPDebugExecutableNames(t *testing.T) {
	module := Module{Version: Version, Name: "debug", Entry: "entry", Functions: []Function{
		{Name: "module_answer", Symbol: "helper", SourceFile: "debug.pome", SourceName: "answer", SourceLine: 1, Result: TypeI64,
			Parameters: []Value{{Name: "value", Type: TypeI64}},
			Body:       []Statement{ownedReturn(ownedVar("value", TypeI64))}},
		{Name: "main", Symbol: "entry", SourceFile: "debug.pome", SourceLine: 2, Result: TypeI64, ExportC: true,
			Body: []Statement{ownedReturn(Expression{Op: "call", Type: TypeI64, Target: "helper",
				Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "42"}}})}},
	}}
	code, err := EmitExecutable(module, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"kir_executable_0_answer(", "kir_executable_1_main()", "int main()", "p0 [[maybe_unused]] /* value */"} {
		if !bytes.Contains(code, []byte(want)) {
			t.Fatalf("missing %q in executable C++", want)
		}
	}
	if got := runExecutableSource(t, BackendCPP, code); got != "42\n" {
		t.Fatalf("debug executable returned %q", got)
	}
}

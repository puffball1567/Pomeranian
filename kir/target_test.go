package kir

import (
	"strings"
	"testing"
)

func targetModule(target Target) Module {
	return Module{Version: Version, Name: "target", Entry: "result", Functions: []Function{{Name: "result", Symbol: "result", Target: target, Result: TypeI64, ExportC: true, Body: []Statement{{Op: "return", Value: &Expression{Op: "constant", Type: TypeI64, Value: "1"}}}}}}
}

func TestTargetConstraintSelectsEmitter(t *testing.T) {
	if _, err := EmitGo(targetModule(TargetGo), "main"); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitCPP(targetModule(TargetCPP)); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitGo(targetModule(TargetCPP), "main"); err == nil || !strings.Contains(err.Error(), "requires C++") {
		t.Fatalf("Go accepted C++-only function: %v", err)
	}
	if _, err := EmitCPP(targetModule(TargetGo)); err == nil || !strings.Contains(err.Error(), "requires Go") {
		t.Fatalf("C++ accepted Go-only function: %v", err)
	}
}

func TestTargetConstraintRoundtrip(t *testing.T) {
	m := targetModule(TargetCPP)
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Functions[0].Target != TargetCPP {
		t.Fatalf("target constraint lost: %+v", decoded.Functions[0])
	}
}

func TestTargetConstraintRejectsUnknownValue(t *testing.T) {
	m := targetModule(Target("wat"))
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "unknown target") {
		t.Fatalf("unknown target accepted: %v", err)
	}
}

func TestTargetFeatureCompatibility(t *testing.T) {
	goModule := targetModule(TargetGo)
	goModule.Functions[0].Feature = FeatureGenerics
	if _, err := EmitGo(goModule, "main"); err != nil {
		t.Fatal(err)
	}
	cppModule := targetModule(TargetCPP)
	cppModule.Functions[0].Feature = FeatureTemplates
	if _, err := EmitCPP(cppModule); err != nil {
		t.Fatal(err)
	}
	bad := targetModule(TargetGo)
	bad.Functions[0].Feature = FeatureTemplates
	if err := Validate(bad); err == nil || !strings.Contains(err.Error(), "not supported for Go") {
		t.Fatalf("incompatible feature accepted: %v", err)
	}
}

func TestCABIExportSymbol(t *testing.T) {
	m := targetModule(TargetCommon)
	m.Functions[0].ExportSymbol = "sample_add"
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cpp), "sample_add(") {
		t.Fatalf("custom C ABI symbol missing: %s", cpp)
	}
	m.Functions[0].ExportSymbol = "not-valid"
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "invalid C ABI export symbol") {
		t.Fatalf("invalid C ABI symbol accepted: %v", err)
	}
}

func TestCABIExportSymbolCollision(t *testing.T) {
	m := targetModule(TargetCommon)
	m.Functions[0].ExportSymbol = "sample_add"
	m.Functions = append(m.Functions, Function{Name: "other", Symbol: "other", ExportC: true, ExportSymbol: "sample_add", Result: TypeI64, Body: []Statement{{Op: "return", Value: &Expression{Op: "constant", Type: TypeI64, Value: "2"}}}})
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "C ABI export symbol sample_add is duplicated") {
		t.Fatalf("duplicate C ABI symbol accepted: %v", err)
	}
}

func TestEmitCABIHeader(t *testing.T) {
	m := targetModule(TargetCommon)
	m.Functions[0].ExportSymbol = "sample_add"
	header, err := EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(header), "#ifndef KIR_GENERATED_CABI_") || !strings.Contains(string(header), "int64_t sample_add(void)\n") || !strings.Contains(string(header), "extern \"C\"") {
		t.Fatalf("unexpected C ABI header: %s", header)
	}
}

func TestCABINativeBool(t *testing.T) {
	m := targetModule(TargetCommon)
	m.Functions = append(m.Functions, Function{Name: "flag", Symbol: "flag", ExportC: true, ExportSymbol: "sample_flag", Parameters: []Value{{Name: "flag", Type: TypeBool, Ownership: OwnershipValue}}, Result: TypeBool, Body: []Statement{{Op: "return", Value: &Expression{Op: "constant", Type: TypeBool, Value: "true"}}}})
	header, err := EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	// <stdbool.h> spells C11/C17 _Bool as bool; C++ uses its native bool.
	if !strings.Contains(string(header), "#include <stdbool.h>") || !strings.Contains(string(header), "bool sample_flag(bool p0)\n") {
		t.Fatalf("bool C ABI does not use the native boolean type: %s", header)
	}
	cppFunction := m.Functions[1]
	cppFunction.Symbol = cppFunction.ExportSymbol
	cppFunction.ExportSymbol = ""
	cpp, err := cppFunctionHeader(cppFunction)
	if err != nil || !strings.Contains(string(cpp), "bool sample_flag(bool p0") || strings.Contains(string(cpp), "uint8_t") {
		t.Fatalf("C++ bool C ABI does not use the native boolean type: %v\n%s", err, cpp)
	}
}

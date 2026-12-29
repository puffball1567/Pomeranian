package cppfrontendtest

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeScalarSpellings(t *testing.T) {
	frontend := buildFrontend(t)
	compile := func(t *testing.T, source string) []byte {
		t.Helper()
		data, diagnostic, err := invoke(t, frontend, source)
		if err != nil {
			t.Fatalf("%s: %v\n%s", source, err, diagnostic)
		}
		if _, err = kir.Decode(data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	for _, pair := range [][2]string{
		{"bool", "boolean"}, {"float", "float32"}, {"double", "float64"},
		{"int8_t", "int8"}, {"int16_t", "int16"}, {"int32_t", "int32"}, {"int64_t", "int64"},
		{"uint8_t", "uint8"}, {"uint16_t", "uint16"}, {"uint32_t", "uint32"}, {"uint64_t", "uint64"},
	} {
		t.Run(pair[0], func(t *testing.T) {
			const template = `
type Entry = { value: TYPE };
type Pair = TYPE[2];
function first(input: Pair): TYPE {
    type Local = TYPE;
    const item: Entry = { value: input[0] };
    const value: Local = item.value;
    return value;
}
function result(): int64 { return 42; }`
			native := compile(t, strings.ReplaceAll(template, "TYPE", pair[0]))
			original := compile(t, strings.ReplaceAll(template, "TYPE", pair[1]))
			if !bytes.Equal(native, original) {
				t.Fatalf("%s and %s emitted different KIR", pair[0], pair[1])
			}
			if pair[0] != "bool" {
				const conversion = `function convertValue(x: int32_t): TYPE { return EXPR; }
function result(): int64_t { return 42; }`
				source := strings.ReplaceAll(conversion, "TYPE", pair[0])
				call := compile(t, strings.Replace(source, "EXPR", pair[0]+"(x)", 1))
				cast := compile(t, strings.Replace(source, "EXPR", "x as "+pair[0], 1))
				if !bytes.Equal(call, cast) {
					t.Fatalf("%s(x) and x as %s emitted different KIR", pair[0], pair[0])
				}
			}
			for _, declaration := range []string{
				"function NAME(x: int64): int64 { return x; }",
				"type NAME = uint8;",
				"function use(NAME: int64): int64 { return 1; }",
				"function use(): void { const NAME = 1; }",
				"function use(): void { type NAME = uint8; }",
			} {
				source := strings.Replace(declaration, "NAME", pair[0], 1)
				out, diagnostic, err := invoke(t, frontend, source+`function result(): int64 { return 42; }`)
				if err == nil || len(out) != 0 || diagnostic == "" {
					t.Errorf("accepted reserved name in %q", source)
				}
			}
		})
	}
	const enumBody = `function echo(x: E): E { return x; } function result(): int64 { return 0; }`
	for _, tc := range []struct{ name, source, equivalent string }{
		{"forward type", `type A = Sample; type Sample = double; function result(): A { return 42.0; }`,
			`function result(): float64 { return 42.0; }`},
		{"local type", `function result(): int64 { type Word = int64_t; const x: Word = 42; return x; }`,
			`function result(): int64 { const x: int64 = 42; return x; }`},
		{"enum ABI", `type E = CppEnum<"native_enums.hpp", "enum_fixture::U8", uint8_t>;` + enumBody,
			`type E = CppEnum<"native_enums.hpp", "enum_fixture::U8", uint8>;` + enumBody},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !bytes.Equal(compile(t, tc.source), compile(t, tc.equivalent)) {
				t.Fatal("unexpected resolved type")
			}
		})
	}
}

func TestCPPFrontendNativeScalarImports(t *testing.T) {
	files := map[string]string{
		"sample.pome": `
export type Sample = uint16_t;
export function read(value: Sample): uint16_t { return value; }`,
		"main.pome": `
import type { Sample as Word } from "./sample.pome";
import { read } from "./sample.pome";
type Buffer = Word[2];
function result(): int64_t {
    const input: Buffer = [42, 43];
    return read(input[0]) as int64_t;
}`,
	}
	m := standardTextModule(t, files, "main.pome", sourcecompiler.Options{})
	if _, err := kir.EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	for _, binding := range []string{"type { Sample as double }", "{ read as double }", "* as double"} {
		files["main.pome"] = "import " + binding + ` from "./sample.pome"; function result(): int64 { return 42; }`
		root := writeSourceModules(t, files)
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
			Frontend: buildFrontend(t), SourceFile: filepath.Join(root, "main.pome"), Emit: "kir",
		}, nil)
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "identifier") {
			t.Errorf("expected reserved import binding %q to fail, got %v", binding, err)
		}
	}
}

func TestCPPFrontendNativeScalarRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`type T = uint24_t;`, `type T = int32_t_t;`, `type T = float32_t;`,
		`type double = double;`, `type A = double; type double = A;`,
		`type E = CppEnum<"native_enums.hpp","enum_fixture::U8",double>;`,
		`function bad(): uint8_t { return 256; }`,
		`function bad(): bool { return "text"; }`,
		`function bad(x: string): int32_t { return x as int32_t; }`,
		`function bad(): int64_t { return 1 as bool; }`,
		`function bad(): double { return double(); }`,
		`function bad(): double { return double(1, 2); }`,
		`function bad(): int32_t { return int32_t([1]); }`,
		`function bad(): double { return double(true); }`,
	} {
		out, diagnostic, err := invoke(t, frontend, source+`function result(): int64 { return 0; }`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Errorf("expected rejection of %q, got %v %s", source, err, diagnostic)
		}
	}
}

func TestCPPFrontendNativeScalarDifferential(t *testing.T) {
	checkDecisionConditionMatrix(t, "native_scalar_spellings", "clang++", "g++")
}

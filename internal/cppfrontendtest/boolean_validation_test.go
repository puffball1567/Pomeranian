package cppfrontendtest

import (
	"context"
	"errors"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendBooleanRejections(t *testing.T) {
	catalog := writeOutCatalog(t, booleanBindings())
	for _, call := range []string{
		`PBool("text",true,false,int32(0))`,
		`RPlain(true,"text",int32(0))`,
		`BBool([true,false],true,false,int32(0))`,
		`ABool([uint8(1),uint8(0),uint8(1)],true,false,int32(0))`,
		`DBool([true,false,true],true,"text",int32(0))`,
		`FInteger([true,false,true],true,"text",int32(0))`,
		`Vbool("text",false,int32(0))`,
		`Obool(true,"text",int32(0))`,
		`FieldsStatus(true,"text",int32(0))`,
		`Word("a","b","text",int32(0))`,
		`DRows([["a","b"],["c","d"],["e","f"]],["x"],false,int32(0))`,
		`Ordered([true,false,true],[true],false)`,
	} {
		if _, err := generateCPPImport(t, booleanImports()+`function result():int64{const r=`+call+`;return 0;}`, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog}); err == nil {
			t.Fatal("invalid Boolean boundary call accepted", call)
		}
	}
	for _, body := range []string{
		`const r=PBool(true,false,false,int32(0));const text:string=r.status;return len(text);`,
		`const r=PBool(true,false,false,int32(0));const text:string=r.value;return len(text);`,
		`const r=PBool(true,false,false,int32(0));return r.ok?1:0;`,
	} {
		if _, err := generateCPPImport(t, booleanImports()+`function result():int64{`+body+`}`, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog}); err == nil {
			t.Fatal("invalid result conversion or unknown field accepted", body)
		}
	}
}

func TestCPPFrontendBooleanSignatures(t *testing.T) {
	for _, name := range []string{"PBool", "BBool", "UBool", "RBool", "ABool", "DBool", "FBool", "Vbool", "Obool", "FieldsStatus"} {
		var binding outBinding
		for _, b := range booleanBindings() {
			if b.Name == name {
				binding = b
			}
		}
		call := name + `(true,false,false,int32(2))`
		if strings.HasPrefix(name, "B") || strings.HasPrefix(name, "U") || strings.HasPrefix(name, "A") || strings.HasPrefix(name, "D") || strings.HasPrefix(name, "F") {
			call = name + `([true,false,true],false,false,int32(2))`
		}
		if name == "Vbool" || name == "Obool" || name == "FieldsStatus" {
			call = name + `(true,false,int32(2))`
		}
		cpp, err := generateCPPImport(t, `import cpp {`+name+`} from "output";function result():int64{return `+call+`.status?1:0;}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{binding})})
		if err != nil {
			t.Fatal(err)
		}
		parameters := "bool*, const bool&, bool, std::int32_t"
		switch name {
		case "BBool":
			parameters = "bool*, std::size_t, const bool&, bool, std::int32_t"
		case "RBool":
			parameters = "bool&, const bool&, bool, std::int32_t"
		case "ABool":
			parameters = "std::array<bool, 3>&, const bool&, bool, std::int32_t"
		case "DBool":
			parameters = "std::span<bool>, const bool&, bool, std::int32_t"
		case "FBool":
			parameters = "std::span<bool, 3>, const bool&, bool, std::int32_t"
		case "Vbool":
			parameters = "bool, bool, std::int32_t, bool*"
		case "Obool":
			parameters = "bool, bool, std::int32_t, bool*, std::size_t"
		case "FieldsStatus":
			parameters = "bool, bool, std::int32_t, bool*, std::size_t, bool&, std::uint8_t*"
		}
		i := strings.LastIndex(binding.Contract.Symbol, "::")
		namespace, symbol := binding.Contract.Symbol[:i], binding.Contract.Symbol[i+2:]
		declaration := func(result, args, exception string) string {
			return result + " " + symbol + "(" + args + ")" + exception + ";"
		}
		constParameters := parameters
		switch name {
		case "DBool", "FBool":
			constParameters = strings.Replace(parameters, "std::span<bool", "std::span<const bool", 1)
		case "ABool":
			constParameters = strings.Replace(parameters, "std::array<bool, 3>&", "const std::array<bool, 3>&", 1)
		case "RBool":
			constParameters = strings.Replace(parameters, "bool&", "const bool&", 1)
		default:
			constParameters = strings.Replace(parameters, "bool*", "const bool*", 1)
		}
		tests := []nativeStringSignature{
			{"exact", declaration("bool", parameters, " noexcept"), true},
			{"integer status", declaration("std::uint8_t", parameters, " noexcept"), false},
			{"void status", declaration("void", parameters, " noexcept"), false},
			{"integer storage", declaration("bool", strings.ReplaceAll(parameters, "bool", "std::uint8_t"), " noexcept"), false},
			{"const storage", declaration("bool", constParameters, " noexcept"), false},
			{"throwing", declaration("bool", parameters, ""), false},
		}
		if strings.Contains(parameters, "std::size_t") {
			tests = append(tests, nativeStringSignature{"wrong capacity", declaration("bool", strings.ReplaceAll(parameters, "std::size_t", "std::uint8_t"), " noexcept"), false})
		}
		if name == "DBool" || name == "FBool" {
			span := "std::span<bool>"
			if name == "FBool" {
				span = "std::span<bool, 3>"
			}
			tests = append(tests, nativeStringSignature{"wrong extent", declaration("bool", strings.Replace(parameters, span, "std::span<bool, 4>", 1), " noexcept"), false})
		}
		for _, test := range tests {
			t.Run(name+"/"+test.name, func(t *testing.T) {
				dir := t.TempDir()
				header := "#include <array>\n#include <span>\n#include <cstdint>\n#include <cstddef>\nnamespace " + namespace + " {" + test.declaration + "}\n"
				if err := os.WriteFile(filepath.Join(dir, binding.Contract.Header), []byte(header), 0600); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(dir, "program.cpp")
				if err := os.WriteFile(path, cpp, 0600); err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-fsyntax-only", path).CombinedOutput()
				if ctx.Err() != nil {
					t.Fatal("compiler deadline", ctx.Err())
				}
				if !test.accepted {
					var exit *exec.ExitError
					if !errors.As(err, &exit) || exit.ExitCode() != 1 {
						t.Fatalf("expected ordinary compiler rejection, got %v %s", err, out)
					}
				} else if err != nil {
					t.Fatalf("exact Boolean signature rejected: %v %s", err, out)
				}
			})
		}
	}
}

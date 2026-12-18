package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendOptionalArrayInputSignatures(t *testing.T) {
	for _, f := range optionalArrayInputBindings() {
		argument, projection := "", ""
		switch f.Name {
		case "cSumu8", "cppSumu8", "cCountedu8", "cppCountedu8":
			argument = `{present:true,value:[uint8(1),uint8(2),uint8(3)]}`
		case "cEchoEmpty", "cppEchoEmpty":
			argument, projection = `{present:true,value:[]}`, ".present"
		default:
			continue
		}
		source := fmt.Sprintf(`import cpp {%s} from "output";function result():int64{return int64(%s(%s));}`, f.Name, f.Name, argument)
		if projection != "" {
			source = fmt.Sprintf(`import cpp {%s} from "output";function result():boolean{return %s(%s).present;}`, f.Name, f.Name, argument)
		}
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{f})})
		if err != nil {
			t.Fatal(err)
		}
		base, lead, symbol, suffix := "uint8_t", "", f.Contract.Symbol, ";"
		result := "uint64_t"
		if projection != "" {
			result = "const uint8_t*"
		}
		if f.Contract.LanguageLinkage == "cpp" {
			base, lead, symbol, suffix = "T", "template<class T> ", strings.TrimPrefix(symbol, "optional_array_input::"), " noexcept;"
			if projection != "" {
				result = "const T*"
			}
		}
		counted := strings.Contains(f.Name, "Counted")
		params := "const " + base + "*"
		if counted {
			params += ", size_t"
		}
		decl := func(returnType, parameters string) string {
			return lead + returnType + " " + symbol + "(" + parameters + ")" + suffix
		}
		cases := []nativeStringSignature{
			{"exact", decl(result, params), true},
			{"mutable pointer", decl(result, strings.Replace(params, "const ", "", 1)), false},
			{"wrong pointee", decl(result, strings.Replace(params, base+"*", "uint16_t*", 1)), false},
			{"void pointer", decl(result, strings.Replace(params, base+"*", "void*", 1)), false},
			{"double pointer", decl(result, strings.Replace(params, base+"*", base+"**", 1)), false},
			{"wrong result", decl("uint32_t", params), false},
		}
		if counted {
			cases = append(cases,
				nativeStringSignature{"wrong count", decl(result, "const "+base+"*, int32_t"), false},
				nativeStringSignature{"missing count", decl(result, "const "+base+"*"), false})
		} else {
			cases = append(cases, nativeStringSignature{"extra count", decl(result, "const "+base+"*, size_t"), false})
		}
		if f.Contract.LanguageLinkage == "cpp" {
			cases = append(cases, nativeStringSignature{"throwing", strings.Replace(decl(result, params), " noexcept", "", 1), false})
		}
		t.Run(f.Name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					dir := t.TempDir()
					header := "#include <stdint.h>\n#include <stddef.h>\n" + tc.declaration + "\n"
					if f.Contract.LanguageLinkage == "cpp" {
						header = "#include <stdint.h>\n#include <stddef.h>\nnamespace optional_array_input {" + tc.declaration + "}\n"
					}
					if err := os.WriteFile(filepath.Join(dir, f.Contract.Header), []byte(header), 0600); err != nil {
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
						t.Fatal(ctx.Err())
					}
					if (err == nil) != tc.accepted {
						t.Fatalf("signature accepted=%t want %t: %s", err == nil, tc.accepted, out)
					}
				})
			}
		})
	}
}

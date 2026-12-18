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

func TestCPPFrontendInOutVariantSignatures(t *testing.T) {
	for _, f := range inoutBindings() {
		arg, projection := "uint8(1),uint8(17)", ""
		switch f.Name {
		case "cUncountedu8", "cppUncountedu8", "cppArrayReferenceu8":
			arg, projection = "[uint8(1),uint8(2),uint8(3)],uint8(17)", "[0]"
		case "cppReferenceu8":
		default:
			continue
		}
		source := fmt.Sprintf(`import cpp {%s} from "output";function result():int64{return int64(%s(%s)%s);}`, f.Name, f.Name, arg, projection)
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{f})})
		if err != nil {
			t.Fatal(err)
		}
		base, lead, symbol, suffix := "uint8_t", "", f.Contract.Symbol, ";"
		if f.Contract.LanguageLinkage == "cpp" {
			base, lead, symbol, suffix = "T", "template<class T> ", strings.TrimPrefix(symbol, "inout_test::"), " noexcept;"
		}
		input := base + "*"
		wrongConst, wrongType := "const "+input, "uint16_t*"
		switch f.Name {
		case "cppReferenceu8":
			input, wrongConst, wrongType = base+"&", "const "+base+"&", "uint16_t&"
		case "cppArrayReferenceu8":
			input = "std::array<" + base + ", 3>&"
			wrongConst = "const std::array<" + base + ", 3>&"
			wrongType = "std::array<" + base + ", 4>&"
		}
		params := input + ", " + base
		decl := func(result, arguments string) string {
			return lead + result + " " + symbol + "(" + arguments + ")" + suffix
		}
		cases := []nativeStringSignature{
			{"exact", decl("void", params), true},
			{"const input", decl("void", wrongConst+", "+base), false},
			{"wrong input type", decl("void", wrongType+", "+base), false},
			{"wrong result", decl(base, params), false},
			{"wrong bias", decl("void", input+", uint16_t"), false},
			{"missing bias", decl("void", input), false},
			{"extra count", decl("void", input+", size_t, "+base), false},
		}
		if f.Contract.LanguageLinkage == "cpp" {
			cases = append(cases, nativeStringSignature{"throwing", strings.Replace(decl("void", params), " noexcept", "", 1), false})
		}
		t.Run(f.Name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					dir := t.TempDir()
					header := "#include <stdint.h>\n#include <stddef.h>\n" + tc.declaration + "\n"
					if f.Contract.LanguageLinkage == "cpp" {
						header = "#include <stdint.h>\n#include <stddef.h>\n#include <array>\nnamespace inout_test {" + tc.declaration + "}\n"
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

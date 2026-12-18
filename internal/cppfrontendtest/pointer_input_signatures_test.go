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

func TestCPPFrontendPointerInputSignatures(t *testing.T) {
	for _, f := range pointerInputBindings() {
		argument := ""
		switch f.Name {
		case "cReadu8", "cppReadu8":
			argument = "uint8(1)"
		case "cMaybeu8", "cppMaybeu8":
			argument = "{present:false,value:uint8(1)}"
		case "cSumu8", "cppSumu8":
			argument = "[uint8(1),uint8(2),uint8(3)]"
		default:
			continue
		}
		source := fmt.Sprintf(`import cpp {%s} from "output";function result():int64{return int64(%s(%s));}`, f.Name, f.Name, argument)
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{f})})
		if err != nil {
			t.Fatal(err)
		}
		base, lead, symbol, suffix := "uint8_t", "", f.Contract.Symbol, ";"
		result := "uint8_t"
		if strings.Contains(f.Name, "Sum") {
			result = "uint64_t"
		}
		if f.Contract.LanguageLinkage == "cpp" {
			base, lead, suffix = "T", "template<class T> ", " noexcept;"
			symbol = strings.TrimPrefix(symbol, "pointer_input::")
			if result == "uint8_t" {
				result = "T"
			}
		}
		decl := func(p string) string { return lead + result + " " + symbol + "(" + p + ")" + suffix }
		cases := []nativeStringSignature{
			{"exact", decl("const " + base + "*"), true},
			{"mutable pointer", decl(base + "*"), false},
			{"wrong width", decl("const uint16_t*"), false},
			{"wrong signedness", decl("const int8_t*"), false},
			{"void pointer", decl("const void*"), false},
			{"pointer depth", decl("const " + base + "**"), false},
			{"by value", decl(base), false},
			{"extra count", decl("const " + base + "*, uint64_t"), false},
		}
		if f.Contract.LanguageLinkage == "cpp" {
			cases = append(cases, nativeStringSignature{"throwing", strings.Replace(decl("const "+base+"*"), " noexcept", "", 1), false})
		}
		t.Run(f.Name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					dir := t.TempDir()
					header := "#include <stdint.h>\n" + tc.declaration + "\n"
					if f.Contract.LanguageLinkage == "cpp" {
						header = "#include <stdint.h>\nnamespace pointer_input {" + tc.declaration + "}\n"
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

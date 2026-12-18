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

func TestCPPFrontendOutMixedSignatures(t *testing.T) {
	for _, f := range outMixedBindings() {
		if !strings.HasSuffix(f.Name, "i8") {
			continue
		}
		result, wrong, projection := "void", "int32_t", ".data[0]"
		if f.Contract.ResultPassing == "out-fields-status" {
			result, wrong, projection = "int32_t", "void", ".value.data[0]"
		}
		source := fmt.Sprintf(`import cpp {%s} from "output";function result():int64{return int64(%s(int8(1),int32(0))%s);}`, f.Name, f.Name, projection)
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{f})})
		if err != nil {
			t.Fatal(err)
		}
		base, prefix, suffix := "int8_t", result+" "+f.Contract.Symbol, ";"
		if f.Contract.LanguageLinkage == "cpp" {
			base = "T"
			prefix = "template<class T> " + result + " " + strings.TrimPrefix(f.Contract.Symbol, "out_mixed::")
			suffix = " noexcept;"
		}
		scalar, other := "uint32_t*", "uint32_t&"
		if f.Contract.OutputPassing[1] == "reference" {
			scalar, other = other, scalar
		}
		decl := prefix + "(" + base + ", int32_t, uint16_t*, size_t, " + scalar + ", " + base + "*, size_t)" + suffix
		cases := []nativeStringSignature{
			{"exact", decl, true},
			{"const data", strings.Replace(decl, base+"*", "const "+base+"*", 1), false},
			{"const tail", strings.Replace(decl, "uint16_t*", "const uint16_t*", 1), false},
			{"count width", strings.Replace(decl, "size_t", "uint8_t", 1), false},
			{"missing capacity", strings.Replace(decl, "uint16_t*, size_t", "uint16_t*", 1), false},
			{"pointer versus reference", strings.Replace(decl, scalar, other, 1), false},
			{"scalar signedness", strings.Replace(decl, "uint32_t", "int32_t", 1), false},
			{"const scalar", strings.Replace(decl, scalar, "const "+scalar, 1), false},
			{"wrong result", strings.Replace(decl, result+" ", wrong+" ", 1), false},
		}
		if f.Contract.LanguageLinkage == "cpp" {
			cases = append(cases, nativeStringSignature{"throwing", strings.Replace(decl, " noexcept", "", 1), false})
		}
		t.Run(f.Name, func(t *testing.T) {
			for _, test := range cases {
				t.Run(test.name, func(t *testing.T) {
					dir := t.TempDir()
					header := "#include <stdint.h>\n#include <stddef.h>\n" + test.declaration + "\n"
					if f.Contract.LanguageLinkage == "cpp" {
						header = "#include <stdint.h>\n#include <stddef.h>\nnamespace out_mixed {" + test.declaration + "}\n"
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
					if (err == nil) != test.accepted {
						t.Fatalf("signature accepted=%t want %t: %s", err == nil, test.accepted, out)
					}
				})
			}
		})
	}
}

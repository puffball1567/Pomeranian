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

func TestCPPFrontendArgumentOrderSignatures(t *testing.T) {
	for _, f := range argumentOrderBindings() {
		if !strings.HasSuffix(f.Name, "i8") {
			continue
		}
		source := fmt.Sprintf(`import cpp {%s} from "output";function result():int64{return int64(%s([int8(1),int8(2),int8(3)],int8(13)).value.data[0]);}`, f.Name, f.Name)
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{f})})
		if err != nil {
			t.Fatal(err)
		}
		base, prefix, suffix := "int8_t", "int32_t "+f.Contract.Symbol, ";"
		if f.Contract.LanguageLinkage == "cpp" {
			base = "T"
			prefix = "template<class T> int32_t " + strings.TrimPrefix(f.Contract.Symbol, "argument_order::")
			suffix = " noexcept;"
		}
		scalar, other := "uint32_t*", "uint32_t&"
		if f.Contract.OutputPassing[1] == "reference" {
			scalar, other = other, scalar
		}
		decl := prefix + "(" + scalar + ", size_t, const " + base + "*, size_t, uint16_t*, " + base + ", size_t, " + base + "*)" + suffix
		cases := []nativeStringSignature{
			{"exact", decl, true},
			{"canonical order", prefix + "(const " + base + "*, size_t, " + base + ", uint16_t*, size_t, " + scalar + ", " + base + "*, size_t)" + suffix, false},
			{"input count swapped", strings.Replace(decl, "size_t, const "+base+"*", "const "+base+"*, size_t", 1), false},
			{"mutable input", strings.Replace(decl, "const "+base+"*", base+"*", 1), false},
			{"const output", strings.Replace(decl, base+"*)", "const "+base+"*)", 1), false},
			{"count width", strings.Replace(decl, "size_t", "uint8_t", 1), false},
			{"missing capacity", strings.Replace(decl, "size_t, uint16_t*", "uint16_t*", 1), false},
			{"pointer versus reference", strings.Replace(decl, scalar, other, 1), false},
			{"wrong status", strings.Replace(decl, "int32_t ", "void ", 1), false},
		}
		if f.Contract.LanguageLinkage == "cpp" {
			cases = append(cases, nativeStringSignature{"throwing", strings.Replace(decl, " noexcept", "", 1), false})
		}
		t.Run(f.Name, func(t *testing.T) {
			for _, test := range cases {
				t.Run(test.name, func(t *testing.T) {
					dir := t.TempDir()
					header := "#include <stdint.h>\n#include <stddef.h>\n"
					if f.Contract.LanguageLinkage == "cpp" {
						header += "namespace argument_order {" + test.declaration + "}\n"
					} else {
						header += test.declaration + "\n"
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

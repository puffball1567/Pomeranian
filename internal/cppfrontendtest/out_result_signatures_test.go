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

func TestCPPFrontendOutResultSignatures(t *testing.T) {
	for _, f := range outResultBindings() {
		if f.Name != "cValueu64" && f.Name != "cppValueu64" && f.Name != "cBufferu64" && f.Name != "cppBufferu64" {
			continue
		}
		source := fmt.Sprintf("import cpp {%s} from \"output\";function result():int64{return int64(%s(uint64(1))", f.Name, f.Name)
		if f.Contract.ResultPassing == "out-buffer" {
			source += "[0]"
		}
		source += ");}"
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{f})})
		if err != nil {
			t.Fatal(err)
		}
		base := "uint64_t"
		prefix := "void " + f.Contract.Symbol
		suffix := ";"
		if f.Contract.LanguageLinkage == "cpp" {
			base = "T"
			prefix = "template<class T> void " + strings.TrimPrefix(f.Contract.Symbol, "out_test::")
			suffix = " noexcept;"
		}
		count := ""
		if f.Contract.ResultPassing == "out-buffer" {
			count = ", size_t"
		}
		decl := prefix + "(" + base + ", " + base + "*" + count + ")" + suffix
		cases := []nativeStringSignature{
			{"exact", decl, true},
			{"const output", strings.Replace(decl, base+"*", "const "+base+"*", 1), false},
			{"wrong output width", strings.Replace(decl, base+"*", "uint32_t*", 1), false},
			{"wrong output signedness", strings.Replace(decl, base+"*", "int64_t*", 1), false},
			{"status must not be discarded", strings.Replace(decl, "void ", "uint64_t ", 1), false},
			{"pointer reference", strings.Replace(decl, base+"*", base+"*&", 1), false},
		}
		if count != "" {
			cases = append(cases, nativeStringSignature{"missing count", strings.Replace(decl, count, "", 1), false}, nativeStringSignature{"wrong count", strings.Replace(decl, "size_t", "uint8_t", 1), false})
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
						header = "#include <cstdint>\n#include <cstddef>\nnamespace out_test {" + test.declaration + "}\n"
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

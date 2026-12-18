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

func TestCPPFrontendOutFieldsSignatures(t *testing.T) {
	for _, f := range outFieldsBindings() {
		if f.Name != "cFieldi8" && f.Name != "cStatusi8" && f.Name != "cppFieldi8" && f.Name != "cppStatusi8" {
			continue
		}
		projection := ".zeta"
		result := "void"
		wrongResult := "int32_t"
		if f.Contract.ResultPassing == "out-fields-status" {
			projection = ".value.zeta"
			result = "int32_t"
			wrongResult = "void"
		}
		source := fmt.Sprintf(`import cpp {%s} from "output";function result():int64{return int64(%s(int8(1),int32(0))%s);}`, f.Name, f.Name, projection)
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{f})})
		if err != nil {
			t.Fatal(err)
		}
		base, prefix, suffix := "int8_t", result+" "+f.Contract.Symbol, ";"
		if f.Contract.LanguageLinkage == "cpp" {
			base = "T"
			prefix = "template<class T> " + result + " " + strings.TrimPrefix(f.Contract.Symbol, "out_fields::")
			suffix = " noexcept;"
		}
		decl := prefix + "(" + base + ", int32_t, " + base + "*, uint64_t*)" + suffix
		cases := []nativeStringSignature{
			{"exact", decl, true},
			{"const first", strings.Replace(decl, base+"*", "const "+base+"*", 1), false},
			{"const second", strings.Replace(decl, "uint64_t*", "const uint64_t*", 1), false},
			{"first width", strings.Replace(decl, base+"*", "int16_t*", 1), false},
			{"second width", strings.Replace(decl, "uint64_t*", "uint32_t*", 1), false},
			{"second signedness", strings.Replace(decl, "uint64_t*", "int64_t*", 1), false},
			{"swapped pointers", strings.Replace(decl, base+"*, uint64_t*", "uint64_t*, "+base+"*", 1), false},
			{"missing output", strings.Replace(decl, ", uint64_t*", "", 1), false},
			{"pointer reference", strings.Replace(decl, base+"*", base+"*&", 1), false},
			{"wrong result", strings.Replace(decl, result+" ", wrongResult+" ", 1), false},
		}
		if f.Contract.LanguageLinkage == "cpp" {
			cases = append(cases, nativeStringSignature{"throwing", strings.Replace(decl, " noexcept", "", 1), false})
		}
		t.Run(f.Name, func(t *testing.T) {
			for _, test := range cases {
				t.Run(test.name, func(t *testing.T) {
					dir := t.TempDir()
					header := "#include <stdint.h>\n" + test.declaration + "\n"
					if f.Contract.LanguageLinkage == "cpp" {
						header = "#include <stdint.h>\nnamespace out_fields {" + test.declaration + "}\n"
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

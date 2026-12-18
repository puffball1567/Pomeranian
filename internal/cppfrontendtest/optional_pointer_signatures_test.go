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

func TestCPPFrontendOptionalPointerSignatures(t *testing.T) {
	for _, f := range optionalPointerBindings() {
		if !strings.HasSuffix(f.Name, "u8") {
			continue
		}
		projection := ""
		if strings.Contains(f.Name, "MaybeValue") {
			projection = ".value"
		}
		if strings.Contains(f.Name, "MaybeArray") {
			projection = ".value[0]"
		}
		source := fmt.Sprintf(`import cpp {%s} from "output";function result():int64{return int64(%s(uint8(1),int32(1))%s);}`, f.Name, f.Name, projection)
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{f})})
		if err != nil {
			t.Fatal(err)
		}
		base, lead, symbol, suffix := "uint8_t", "", f.Contract.Symbol, ";"
		if f.Contract.LanguageLinkage == "cpp" {
			base = "T"
			lead = "template<class T> "
			symbol = strings.TrimPrefix(symbol, "optional_pointer::")
			suffix = " noexcept;"
		}
		result, opposite := base+"*", "const "+base+"*"
		if strings.Contains(f.Contract.ResultPassing, "const-pointer") {
			result, opposite = opposite, result
		}
		decl := func(r, p string) string { return lead + r + " " + symbol + "(" + p + ", int32_t)" + suffix }
		cases := []nativeStringSignature{
			{"exact", decl(result, base), true},
			{"constness", decl(opposite, base), false},
			{"signedness", decl("int8_t*", base), false},
			{"double pointer", decl(result+"*", base), false},
			{"void pointer", decl("void*", base), false},
			{"value result", decl(base, base), false},
			{"argument width", decl(result, "uint16_t"), false},
		}
		if f.Contract.LanguageLinkage == "cpp" {
			cases = append(cases, nativeStringSignature{"throwing", strings.Replace(decl(result, base), " noexcept", "", 1), false})
		}
		t.Run(f.Name, func(t *testing.T) {
			for _, test := range cases {
				t.Run(test.name, func(t *testing.T) {
					dir := t.TempDir()
					header := "#include <stdint.h>\n"
					if f.Contract.LanguageLinkage == "cpp" {
						header += "namespace optional_pointer {" + test.declaration + "}\n"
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

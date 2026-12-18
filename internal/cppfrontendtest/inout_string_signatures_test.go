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

func TestCPPFrontendInOutStringSignatures(t *testing.T) {
	for _, f := range inoutStringBindings() {
		argument, projection := `"x","!"`, ""
		input := "std::string&"
		switch f.Name {
		case "Append":
		case "AppendWords":
			argument, projection = `["x","y","z"],"!"`, "[0]"
			input = "std::array<std::string, 3>&"
		case "EmptyWords":
			argument = `[],"!"`
			input = "std::array<std::string, 0>&"
		default:
			continue
		}
		body := "return int64(len(" + f.Name + "(" + argument + ")" + projection + "));"
		if f.Name == "EmptyWords" {
			body = "return int64(len(" + f.Name + "(" + argument + ")));"
		}
		source := fmt.Sprintf(`import cpp {%s} from "output";function result():int64{%s}`, f.Name, body)
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{f})})
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimPrefix(f.Contract.Symbol, "string_inout::")
		params := input + ", const std::string&"
		decl := func(result, arguments string) string {
			return result + " " + name + "(" + arguments + ") noexcept;"
		}
		wrongInput := "const " + input
		wrongShape := "std::string_view&"
		if f.Name != "Append" {
			wrongInput = "const " + strings.TrimSuffix(input, "&") + "&"
			wrongShape = "std::array<std::string, 4>&"
		}
		cases := []nativeStringSignature{
			{"exact", decl("void", params), true},
			{"const input", decl("void", wrongInput+", const std::string&"), false},
			{"wrong input type or extent", decl("void", wrongShape+", const std::string&"), false},
			{"wrong result", decl("std::string", params), false},
			{"wrong suffix", decl("void", input+", std::string"), false},
			{"missing suffix", decl("void", input), false},
			{"extra count", decl("void", input+", std::size_t, const std::string&"), false},
			{"throwing", strings.Replace(decl("void", params), " noexcept", "", 1), false},
		}
		t.Run(f.Name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					dir := t.TempDir()
					header := "#include <array>\n#include <string>\n#include <string_view>\n#include <cstddef>\nnamespace string_inout {" + tc.declaration + "}\n"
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

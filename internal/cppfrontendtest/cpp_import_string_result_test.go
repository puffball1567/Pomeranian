package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

// TestMain checks the implementation before any compiler invocation here.
// The headers contain declarations only; no unchecked native body is executed.
func TestCPPFrontendCPPImportStringResultSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {ReverseText} from "demo";function result():int64{return len(ReverseText("abc"));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"value", "std::string reverse_text(std::string_view) noexcept;", true},
		{"overload", "std::string reverse_text(std::string_view) noexcept; void reverse_text(int);", true},
		{"borrowed view", "std::string_view reverse_text(std::string_view) noexcept;", false},
		{"borrowed reference", "const std::string& reverse_text(std::string_view) noexcept;", false},
		{"pointer", "const char* reverse_text(std::string_view) noexcept;", false},
		{"throwing", "std::string reverse_text(std::string_view);", false},
	})
}

type nativeStringSignature struct {
	name, declaration string
	accepted          bool
}

func TestCPPFrontendCPPImportStringParameterSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {AppendText} from "demo";function result():int64{return len(AppendText("a","b"));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "std::string append_text(std::string, const std::string&) noexcept;", true},
		{"overloaded", "std::string append_text(std::string, const std::string&) noexcept; void append_text(int);", true},
		{"view", "std::string append_text(std::string_view, const std::string&) noexcept;", false},
		{"rvalue reference", "std::string append_text(std::string&&, const std::string&) noexcept;", false},
		{"mutable reference", "std::string append_text(std::string, std::string&) noexcept;", false},
		{"value instead of borrow", "std::string append_text(std::string, std::string) noexcept;", false},
		{"throwing", "std::string append_text(std::string, const std::string&);", false},
	})
}

func checkStringSignatures(t *testing.T, cpp []byte, cases []nativeStringSignature) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			header := "#include <string>\n#include <string_view>\nnamespace import_demo {" + tc.declaration + "}\n"
			if err := os.WriteFile(filepath.Join(dir, "cpp_import.hpp"), []byte(header), 0600); err != nil {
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
				t.Fatalf("accepted=%v, want %v: %s", err == nil, tc.accepted, out)
			}
		})
	}
}

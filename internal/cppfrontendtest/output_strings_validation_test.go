package cppfrontendtest

import (
	"context"
	"errors"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendOutputStringsRejections(t *testing.T) {
	catalog := writeOutCatalog(t, outputStringBindings())
	for _, body := range []string{
		`const r=Readbool3(1,false,int32(0));return 0;`,
		`const r=Readbool3("a",uint8(0),int32(0));return 0;`,
		`const r=Readbool3("a",false);return 0;`,
		`const r=Readvoid3("a",false,int32(0));return 0;`,
		`const r=Readbool3("a",false,int32(0));const value:uint8=r.value.text;return int64(value);`,
		`const r=Readbool3("a",false,int32(0));return r.value.length;`,
	} {
		if _, err := generateCPPImport(t, outputStringImports()+`function result():int64{`+body+`}`, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog}); err == nil {
			t.Fatal("invalid owning-string boundary accepted", body)
		}
	}
}

func TestCPPFrontendOutputStringsSignatures(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {Readbool3} from "output";function result():int64{return len(Readbool3("a",false,int32(0)).value.text);}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, outputStringBindings())})
	if err != nil {
		t.Fatal(err)
	}
	parameters := "std::string&, const std::string&, bool*, std::size_t, std::string&, std::uint32_t*, bool&, bool, std::int32_t"
	decl := func(result, args, exception string) string { return result + " read(" + args + ")" + exception + ";" }
	cases := []nativeStringSignature{
		{"exact", decl("bool", parameters, " noexcept"), true},
		{"string pointer", decl("bool", strings.Replace(parameters, "std::string&", "std::string*", 1), " noexcept"), false},
		{"const output", decl("bool", "const "+parameters, " noexcept"), false},
		{"string view", decl("bool", strings.Replace(parameters, "std::string&", "std::string_view&", 1), " noexcept"), false},
		{"string value", decl("bool", strings.Replace(parameters, "std::string&", "std::string", 1), " noexcept"), false},
		{"character owner", decl("bool", strings.Replace(parameters, "std::string&", "char*&", 1), " noexcept"), false},
		{"integer status", decl("std::uint8_t", parameters, " noexcept"), false},
		{"void status", decl("void", parameters, " noexcept"), false},
		{"const flags", decl("bool", strings.Replace(parameters, "bool*", "const bool*", 1), " noexcept"), false},
		{"wrong capacity", decl("bool", strings.Replace(parameters, "std::size_t", "std::uint8_t", 1), " noexcept"), false},
		{"throwing", decl("bool", parameters, ""), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			header := "#include <string>\n#include <string_view>\n#include <cstdint>\n#include <cstddef>\nnamespace out_string {" + c.declaration + "}\n"
			if err := os.WriteFile(filepath.Join(dir, "out_string.hpp"), []byte(header), 0600); err != nil {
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
				t.Fatal("compiler deadline", ctx.Err())
			}
			if c.accepted {
				if err != nil {
					t.Fatalf("exact owning-string signature rejected: %v %s", err, out)
				}
			} else {
				var exit *exec.ExitError
				if !errors.As(err, &exit) || exit.ExitCode() != 1 {
					t.Fatalf("expected normal compiler rejection, got %v %s", err, out)
				}
			}
		})
	}
}

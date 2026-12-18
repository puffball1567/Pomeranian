package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendCPPImportCStringSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {CStringBytes} from "demo";function result():int64{return int64(CStringBytes("abc"));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "std::uint64_t c_string_bytes(const char*) noexcept;", true},
		{"mutable", "std::uint64_t c_string_bytes(char*) noexcept;", false},
		{"unsigned bytes", "std::uint64_t c_string_bytes(const unsigned char*) noexcept;", false},
		{"throwing", "std::uint64_t c_string_bytes(const char*);", false},
	})
}

func TestCPPFrontendCPPImportCStringNULTrap(t *testing.T) {
	checkCPPImportFixture(t)
	data, err := generateCPPImport(t, `import cpp {CStringBytes} from "demo";
function Evaluate(x:int64):int64{return int64(CStringBytes(x==0?"\0":x==1?"a\0b":x==2?"ab\0":"abc"));}
function result():int64{return Evaluate(3);}`, sourcecompiler.Options{Emit: "kir", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing Evaluate")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err = nativefailstoptest.ObserveCPP(cpp)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\nint main(int argc,char** argv){if(argc!=2)return 90;return "+symbol+"(argv[1][0]-'0')==294?0:91;}\n")...)
	dir := t.TempDir()
	path := filepath.Join(dir, "program.cpp")
	binary := filepath.Join(dir, "program")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Itestdata", "-O2", "-fsanitize=undefined", "-fno-sanitize-recover=all", path, "testdata/cpp_import.cpp", "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	for _, arg := range []string{"3", "0", "1", "2"} {
		out, err := exec.CommandContext(ctx, binary, arg).CombinedOutput()
		if arg == "3" {
			if err != nil {
				t.Fatalf("valid string: %v %s", err, out)
			}
			continue
		}
		exit, ok := err.(*exec.ExitError)
		if !ok || ctx.Err() != nil || strings.Contains(string(out), "runtime error:") {
			t.Fatalf("missing explicit NUL trap: %v %s", err, out)
		}
		if !nativefailstoptest.Stopped(exit) {
			t.Fatalf("unexpected failure: %v %s", err, out)
		}
	}
}

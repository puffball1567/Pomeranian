package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendOptionalPointerNullTraps(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/optional_pointer.c", "testdata/optional_pointer.cpp")
	var names []string
	for _, f := range optionalPointerBindings() {
		names = append(names, f.Name)
	}
	var source strings.Builder
	fmt.Fprintf(&source, `import cpp {%s} from "output";function Evaluate(x:int64):int64{`, strings.Join(names, ","))
	for i, name := range []string{"cMut", "cConst", "cppMut", "cppConst"} {
		fmt.Fprintf(&source, `if(x==%d){return int64(%sValueu8(uint8(1),int32(0)));}if(x==%d){%sValueu8(uint8(1),int32(0));return 0;}if(x==%d){return int64(%sValueu8(uint8(1),int32(0)))+int64(After());}if(x==%d){return false?int64(%sValueu8(uint8(1),int32(0))):(%sMaybeValueu8(uint8(1),int32(0)).present?99:0);}`, i*4, name, i*4+1, name, i*4+2, name, i*4+3, name, name)
	}
	source.WriteString(`return 99;}function result():int64{return Evaluate(3);}`)
	data, err := generateCPPImport(t, source.String(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, optionalPointerBindings())})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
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
	cpp = append(cpp, []byte("\n#include <cstdlib>\nint main(int argc,char** argv){if(argc!=2)return 90;return "+symbol+"(std::strtoll(argv[1],nullptr,10))==0?0:91;}\n")...)
	dir := t.TempDir()
	path := filepath.Join(dir, "program.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"O0", "O2"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			object, binary := filepath.Join(dir, mode+".o"), filepath.Join(dir, mode)
			if out, err := exec.CommandContext(ctx, "clang", "-std=c11", "-pedantic-errors", "-"+mode, "-fsanitize=undefined", "-fno-sanitize-recover=all", "-Itestdata", "-c", "testdata/optional_pointer.c", "-o", object).CombinedOutput(); err != nil {
				t.Fatalf("C build: %v %s", err, out)
			}
			if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-"+mode, "-fsanitize=undefined", "-fno-sanitize-recover=all", "-Itestdata", path, "testdata/optional_pointer.cpp", object, "-o", binary).CombinedOutput(); err != nil {
				t.Fatalf("C++ build: %v %s", err, out)
			}
			for i := 0; i < 16; i++ {
				out, err := exec.CommandContext(ctx, binary, strconv.Itoa(i)).CombinedOutput()
				if len(out) != 0 || ctx.Err() != nil {
					t.Fatalf("case %d: native access or post-trap effect: %v %s", i, err, out)
				}
				if i%4 == 3 {
					if err != nil {
						t.Fatalf("empty/short circuit %d: %v", i, err)
					}
					continue
				}
				exit, ok := err.(*exec.ExitError)
				if !ok {
					t.Fatalf("case %d missing trap: %v", i, err)
				}
				if !nativefailstoptest.Stopped(exit) {
					t.Fatalf("case %d unexpected failure: %v", i, err)
				}
			}
		})
	}
	t.Log("24 required-scalar null traps and eight optional/short-circuit successes across O0/O2; no native reads or later sibling effects after null")
}

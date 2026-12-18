package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPFrontendNativeObjectArgumentCompositions(t *testing.T) {
	catalog := nativeObjectArgumentCatalog(t)
	prefix := `import cpp {Make_int64 as Make,Read_int64 as Read,Write_int64 as Write,Same_int64 as Same,Clone_int64 as Clone,Copy_int64 as Copy,Snapshot_int64 as Snapshot,Restore_int64 as Restore} from "args";`
	for _, source := range []string{
		`function result():int64{return Read(Make(42));}`,
		`function result():int64{const snapshot=Snapshot(Make(42));let a=Make(0);Restore(snapshot,a);return Read(a);}`,
		`function result():int64{let a=Make(20);const b=Clone(a);Write(a,22);return Same(b,b)&&!Same(a,b)?Read(a)+Read(b):0;}`,
		`function result():int64{let a=Make(1);const b=Clone(a);a=Clone(b);Write(a,42);return Read(a);}`,
	} {
		raw, err := generateCPPImport(t, prefix+source, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
		if err != nil {
			t.Fatal(err)
		}
		m, err := kir.Decode(raw)
		if err != nil {
			t.Fatal(err)
		}
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	}
}
func TestCPPFrontendNativeObjectArgumentCLI(t *testing.T) {
	const dir = "../../examples/native-object-arguments"
	h, err := os.ReadFile(dir + "/cells.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(t.TempDir(), "header.cpp")
	if err := os.WriteFile(unit, h[len("#pragma once\n"):], 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-cpp-bindings", dir + "/bindings.json", "-executable", dir + "/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+dir)
}

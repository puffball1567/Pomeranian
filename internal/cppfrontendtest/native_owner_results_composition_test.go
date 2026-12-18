package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNativeOwnerResultCompositions(t *testing.T) {
	catalog := nativeOwnerResultCatalog(t)
	prefix := `import cpp {Make_int64 as Make,Clone_int64 as Clone,Read_int64 as Read,Freeze_int64 as Freeze,Thaw_int64 as Thaw} from "results";`
	for _, source := range []string{
		`function result():int64{return Read(Clone(Make(42)));}`,
		`function result():int64{const frozen=Freeze(Make(1),42);return Read(Thaw(frozen));}`,
		`function result():int64{let a=Make(1);a=Clone(a);return Read(a)+41;}`,
		`function result():int64{let a=Make(20);const b=Clone(a);a=Make(22);return Read(a)+Read(b);}`,
		`function result():int64{let a=Make(1);a=Thaw(Freeze(a,42));return Read(a);}`,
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
func TestCPPFrontendNativeOwnerResultCLI(t *testing.T) {
	const dir = "../../examples/native-owner-results"
	h, err := os.ReadFile(dir + "/builder.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(t.TempDir(), "header.cpp")
	if err := os.WriteFile(unit, []byte(strings.TrimPrefix(string(h), "#pragma once\n")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-cpp-bindings", dir + "/bindings.json", "-executable", dir + "/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+dir)
}

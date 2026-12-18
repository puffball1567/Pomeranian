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

func TestCPPFrontendNativeConsumingArgumentCompositions(t *testing.T) {
	catalog := nativeConsumingCatalog(t)
	prefix := `import cpp {Make_int64 as Make,Read_int64 as Read,Value_int64 as Value,Rvalue_int64 as Rvalue,ConstRvalue_int64 as ConstRvalue,RelayValue_int64 as Relay,RelayRvalue_int64 as RelayRvalue,FromConst_int64 as FromConst} from "consume";type Owner=CppObject<"native_consuming_arguments.hpp","native_consume::Owner",[int64]>;`
	for _, source := range []string{
		`function result():int64{return Value(Make(42));}`,
		`function result():int64{return Rvalue(Make(42));}`,
		`function result():int64{return ConstRvalue(Make(42));}`,
		`function result():int64{let a=Make(42);a=Relay(a);return Read(a);}`,
		`function Select(v:Owner,first:boolean):int64{if(first){return Rvalue(v);}return ConstRvalue(v);}function result():int64{return Select(Make(20),true)+Select(Make(22),false);}`,
		`function result():int64{const a=Make(42);return Read(FromConst(RelayRvalue(a)));}`,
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
func TestCPPFrontendNativeConsumingArgumentCLI(t *testing.T) {
	const dir = "../../examples/native-consuming-arguments"
	h, err := os.ReadFile(dir + "/parcel.hpp")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "header.cpp")
	if err := os.WriteFile(p, h[len("#pragma once\n"):], 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, p)
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-cpp-bindings", dir + "/bindings.json", "-executable", dir + "/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+dir)
}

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

func TestCPPFrontendNativeReceiverCompositions(t *testing.T) {
	catalog := nativeReceiverCatalog(t)
	prefix := `import cpp {Create_int64 as Create,Read_int64 as Read,Replace_int64 as Replace,Finish_int64 as Finish,FinishConst_int64 as FinishConst} from "receivers";type Owner=CppObject<"native_receivers.hpp","native_receivers::Owner",[int64]>;`
	for _, source := range []string{
		`function result():int64{return Finish(Create(42));}`,
		`function result():int64{let a=Create(20);const first=Finish(a);a=Create(22);return first+FinishConst(a);}`,
		`function Select(v:Owner,first:boolean):int64{if(first){return Finish(v);}return FinishConst(v);}function result():int64{return Select(Create(20),true)+Select(Create(22),false);}`,
		`function Last(v:Owner):int64{return Finish(v);}function Middle(v:Owner):int64{return Last(v);}function result():int64{let a=Create(0);Replace(a,42);return Middle(a);}`,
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
func TestCPPFrontendNativeReceiverCLI(t *testing.T) {
	const dir = "../../examples/native-receivers"
	h, err := os.ReadFile(dir + "/counter.hpp")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "counter.cpp")
	if err := os.WriteFile(p, []byte(strings.TrimPrefix(string(h), "#pragma once\n")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, p)
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-cpp-bindings", dir + "/bindings.json", "-executable", dir + "/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+dir)
}

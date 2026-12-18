package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeNestedClassesCLI(t *testing.T) {
	catalog := nativeNestedCatalog(t)
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-I", nativeNestedDirectory, "-frontend", buildFrontend(t), "-cpp-bindings", catalog, "-executable", nativeNestedDirectory + "/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+nativeNestedDirectory)
}
func TestCPPFrontendNativeNestedClassesRejections(t *testing.T) {
	catalog := nativeNestedCatalog(t)
	const prefix = `import cpp {Create,Read,Set,Take,Same,Token} from "vault";type Entry=CppObject<"vault.hpp","native_vault::Vault::Entry">;function Forward(v:Entry):uint64{return Take(v);}function Mixed(a:Entry,b:Entry):boolean{const same=Same(a,b);Take(b);return same;}`
	for _, s := range []string{
		`function result():int64{const a=Create(uint64(1));Set(a,uint64(2));return 42;}`,
		`function result():uint64{const a=Create(uint64(1));Forward(a);return Read(a);}`,
		`function result():boolean{const a=Create(uint64(1));return Mixed(a,a);}`,
		`function result():uint64{const a=Create(uint64(1));if(true){Take(a);}return Read(a);}`,
		`function result():uint64{return Read(Token(uint64(1)));}`,
		`function result():uint64{const a=Create(uint64(1));const f=Read;return f(a);}`,
	} {
		if out, err := generateCPPImport(t, prefix+s, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog}); err == nil || len(out) != 0 {
			t.Fatal("invalid nested owner source accepted", s)
		}
	}
}
func TestCPPFrontendNativeNestedClassesModules(t *testing.T) {
	catalog := nativeNestedCatalog(t)
	files := map[string]string{"entry.kirsrc": `import cpp {Create,Take} from "vault";type Entry=CppObject<"vault.hpp","native_vault::Vault::Entry">;export function Make(x:uint64):Entry{return Create(x);}export function Finish(x:Entry):uint64{return Take(x);}`, "main.kirsrc": `import {Make,Finish} from "./entry.kirsrc";function result():int64{const value=Make(uint64(42));return int64(Finish(value));}`}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{CPPBindings: catalog})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+nativeNestedDirectory)
}

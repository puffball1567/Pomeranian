package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeMemberTemplateCompositions(t *testing.T) {
	catalog := nativeMemberTemplateCatalog(t)
	prefix := `import cpp {Create_int64 as Create,Read_int64 as Read,Write_int64 as Write,Exchange_int64 as Exchange,Clone_int64 as Clone,ConsumeClone_int64 as ConsumeClone,TextKind,ArrayKind} from "members";`
	for _, s := range []string{
		`function result():int64{const a=Create(1);return int64(TextKind(a)+ArrayKind(a));}`,
		`function result():int64{return Read(Clone(ConsumeClone(Create(42))));}`,
		`function result():int64{let a=Create(1);a=ConsumeClone(a);Write(a,42);return Read(a);}`,
		`function result():int64{let a=Create(1);const x:int64=21;Exchange(a,x);return x+Read(a);}`,
	} {
		raw, err := generateCPPImport(t, prefix+s, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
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
func TestCPPFrontendNativeMemberTemplateModules(t *testing.T) {
	catalog := nativeMemberTemplateCatalog(t)
	files := map[string]string{"cell.kirsrc": `import cpp {Create_int64 as Create,Read_int64 as Read,Clone_int64 as Clone} from "members";type Owner=CppObject<"native_member_templates.hpp","member_templates::Owner",[int64]>;export function Make(x:int64):Owner{return Create(x);}export function CopyRead(a:Owner):int64{const b=Clone(a);return Read(b);}`, "main.kirsrc": `import {Make,CopyRead} from "./cell.kirsrc";function result():int64{const a=Make(42);return CopyRead(a);}`}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{CPPBindings: catalog})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
}

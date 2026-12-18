package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

func nativeClassTemplateShapes() []string {
	const full = `CppObject<"native_class_templates.hpp","class_templates::Cell",[int64,CppValue<uint64,18446744073709551615>,CppValue<boolean,false>,CppValue<int64,-9223372036854775808>]>`
	return []string{
		`import cpp {Create_int64,Read_int64} from "cells";function Read(v:` + full + `):int64{return Read_int64(v);}function result():int64{return Read(Create_int64(42));}`,
		`import cpp {Create_int64,Read_int64} from "cells";type C=CppObject<"native_class_templates.hpp","class_templates::Cell",[Item,CppValue<Tag,0xffffffffffffffff>,CppValue<boolean,false>,CppValue<int64,-0x8000000000000000>]>;type Item=int64;type Tag=uint64;function result():int64{const v:C=Create_int64(42);return Read_int64(v);}`,
		`import cpp {CreateDefault,TagDefault} from "cells";function result():int64{type C=CppObject<"native_class_templates.hpp","class_templates::Cell",[]>;const v:C=CreateDefault();return int64(TagDefault(v))-1;}`,
		`import cpp {CreateArray,TagArray} from "cells";type C=CppObject<"native_class_templates.hpp","class_templates::Cell",[[2][3]string]>;function result():int64{const v:C=CreateArray();return int64(TagArray(v))-1;}`,
		`import cpp {CreateString,TagString} from "cells";type C=CppObject<"native_class_templates.hpp","class_templates::Cell",[string]>;function result():int64{const v:C=CreateString();return int64(TagString(v))-1;}`,
	}
}

func nativeClassTemplateBadPrograms() []string {
	const prefix = `import cpp {Create_int64,Read_int64,Write_int64} from "cells";`
	var out []string
	for _, args := range []string{"Box<int64>", "Array<int64>", "(n:int64)=>int64", "CppValue<uint8,256>", "CppValue<int8,-129>", "CppValue<uint64,-1>", "CppValue<int64,9223372036854775808>", "CppValue<boolean,0>", "CppValue<float32,1>", "CppValue<int64,1+2>", "CppValue<int64,unknown>", strings.TrimSuffix(strings.Repeat("int64,", 17), ",")} {
		out = append(out, `type C=CppObject<"native_class_templates.hpp","class_templates::Cell",[`+args+`]>;function result():int64{return 0;}`)
	}
	out = append(out, prefix+`function result():int64{const a=Create_int64(1);const b=a;return Read_int64(a);}`, prefix+`function result():int64{const a=Create_int64(1);Write_int64(a,2);return 0;}`,
		prefix+`type C=CppObject<"native_class_templates.hpp","class_templates::Cell",[]>;function result():int64{const v:C=Create_int64(42);return Read_int64(v);}`,
		`function F<T>(v:T):void{type C=CppObject<"native_class_templates.hpp","class_templates::Cell",[T]>;}function result():int64{return 0;}`)
	return out
}

func TestCPPFrontendNativeClassTemplateShapes(t *testing.T) {
	catalog := nativeClassTemplateCatalog(t)
	for i, s := range append([]string{nativeClassTemplateSource()}, nativeClassTemplateShapes()...) {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			data, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
			if err != nil {
				t.Fatal(err)
			}
			m, err := kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendNativeClassTemplateRejections(t *testing.T) {
	catalog := nativeClassTemplateCatalog(t)
	for i, s := range nativeClassTemplateBadPrograms() {
		out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid class template accepted", i, err)
		}
	}
}
func TestCPPFrontendNativeClassTemplateCompilerMemory(t *testing.T) {
	catalog := nativeClassTemplateCatalog(t)
	var cases []standardTextCompilerInput
	for _, s := range append(append([]string{nativeClassTemplateSource()}, nativeClassTemplateShapes()...), nativeClassTemplateBadPrograms()...) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		p := filepath.Join(d, "main.kirsrc")
		cases = append(cases, standardTextCompilerInput{p, false})
	}
	// Imports need the same validated private prelude as the ordinary driver.
	prelude := writeNativeClassTemplatePrelude(t, catalog)
	for i := range cases {
		_, _, err := invoke(t, buildFrontend(t), "", "--source-file", cases[i].path, "--cpp-prelude", prelude)
		cases[i].reject = err != nil
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", prelude)
	t.Logf("%d valid/invalid compiler graphs; rejected programs never execute", len(cases))
}

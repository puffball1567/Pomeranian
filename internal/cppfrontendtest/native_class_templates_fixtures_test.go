package cppfrontendtest

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeNativeClassTemplatePrelude(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	c, err := cppbindings.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	prelude, err := c.Prelude()
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "bindings.kirsrc")
	if err := os.WriteFile(p, prelude, 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func nativeClassTemplateArgs(t kir.Type) []kir.ForeignTemplateArgument {
	return []kir.ForeignTemplateArgument{{Kind: "type", Type: t}, {Kind: "constant", Type: kir.TypeU64, Value: "18446744073709551615"}, {Kind: "constant", Type: kir.TypeBool, Value: "false"}, {Kind: "constant", Type: kir.TypeI64, Value: "-9223372036854775808"}}
}

func nativeClassTemplateCatalog(t *testing.T) string {
	t.Helper()
	header, err := os.ReadFile("testdata/native_class_templates.hpp")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	unit := filepath.Join(d, "native.cpp")
	if err := os.WriteFile(unit, []byte(strings.TrimPrefix(string(header), "#pragma once\n")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var entries []any
	add := func(name, op, symbol string, params []kir.Value, result kir.Type, modes []string) {
		entries = append(entries, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "native_class_templates.hpp", Symbol: symbol, ObjectOperation: op, Effects: "stateful", NoThrow: true, NoEscape: op != "", Safety: "trusted", TrustReason: "Reviewed inline move-only class template; scalar arguments are snapshots and no caller references are retained.", ParameterPassing: modes}})
	}
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		owner := kir.NativeObjectTemplateType("native_class_templates.hpp", "class_templates::Cell", nativeClassTemplateArgs(nativeClassScalarType(f.name)))
		add("Create_"+f.name, "constructor", "class_templates::Cell", []kir.Value{{Name: "v", Type: nativeClassScalarType(f.name)}}, owner, nil)
		add("Read_"+f.name, "const-method", "read", []kir.Value{{Name: "self", Type: owner}}, nativeClassScalarType(f.name), nil)
		add("Write_"+f.name, "method", "write", []kir.Value{{Name: "self", Type: owner}, {Name: "v", Type: nativeClassScalarType(f.name)}}, kir.TypeVoid, nil)
		add("Exchange_"+f.name, "method", "exchange", []kir.Value{{Name: "self", Type: owner}, {Name: "v", Type: nativeClassScalarType(f.name)}}, nativeClassScalarType(f.name), []string{"receiver", "const-ref"})
		add("Tag_"+f.name, "const-method", "tag", []kir.Value{{Name: "self", Type: owner}}, kir.TypeU64, nil)
	}
	for _, s := range []struct {
		name string
		args []kir.ForeignTemplateArgument
	}{{"Default", nil}, {"String", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeString}}}, {"Array", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.ArrayType(2, kir.ArrayType(3, kir.TypeString))}}}} {
		owner := kir.NativeObjectTemplateType("native_class_templates.hpp", "class_templates::Cell", s.args)
		add("Create"+s.name, "constructor", "class_templates::Cell", nil, owner, nil)
		add("Tag"+s.name, "const-method", "tag", []kir.Value{{Name: "self", Type: owner}}, kir.TypeU64, nil)
	}
	for _, s := range []struct{ name, symbol string }{{"Reset", "reset"}, {"Live", "live_count"}, {"Created", "created_count"}, {"Released", "released_count"}} {
		result := kir.TypeU64
		if s.name == "Reset" {
			result = kir.TypeVoid
		}
		add(s.name, "", "class_templates::"+s.symbol, nil, result, nil)
	}
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "cells", "functions": entries}}})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func nativeClassTemplateSource() string {
	var b strings.Builder
	var names []string
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		for _, p := range []string{"Create_", "Read_", "Write_", "Exchange_", "Tag_"} {
			names = append(names, p+f.name)
		}
	}
	names = append(names, "CreateDefault", "TagDefault", "CreateString", "TagString", "CreateArray", "TagArray", "Reset", "Live", "Created", "Released")
	b.WriteString(`import cpp {` + strings.Join(names, ",") + `} from "cells";`)
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		b.WriteString(strings.NewReplacer("$T", f.name, "$ITEMS", strings.Join(f.items, ",")).Replace(`
type Cell_$T=CppObject<"native_class_templates.hpp","class_templates::Cell",[$T,CppValue<uint64,0xffff_ffff_ffff_ffff>,CppValue<boolean,false>,CppValue<int64,-9223372036854775808>]>;
function Pass_$T(cell:Cell_$T):Cell_$T{return cell;}
function Values_$T(seed:uint64):{values:[4]$T,tag:uint64}{
 const xs:[5]$T=[$ITEMS];let cell=Create_$T(xs[0]);const first=Read_$T(cell);Write_$T(cell,xs[1]);const second=Read_$T(cell);
 const old=Exchange_$T(cell,xs[2]);const moved=Pass_$T(cell);return {values:[first,second,old,Read_$T(moved)],tag:Tag_$T(moved)};
}
function Evaluate_$T(seed:uint64):{values:[4]$T,tag:uint64,state:[3]uint64}{Reset();const r=Values_$T(seed);return {values:r.values,tag:r.tag,state:[Live(),Created(),Released()]};}
`))
	}
	b.WriteString(`type Defaults=CppObject<"native_class_templates.hpp","class_templates::Cell",[]>;
type TextCell=CppObject<"native_class_templates.hpp","class_templates::Cell",[string]>;
type Nested=CppObject<"native_class_templates.hpp","class_templates::Cell",[[2][3]string]>;
function result():int64{const a:Defaults=CreateDefault();const b:TextCell=CreateString();const c:Nested=CreateArray();return int64(TagDefault(a)+TagString(b)-TagArray(c))-1;}`)
	return b.String()
}

func nativeClassScalarType(name string) kir.Type {
	switch name {
	case "boolean":
		return kir.TypeBool
	case "float32":
		return kir.TypeF32
	case "float64":
		return kir.TypeF64
	}
	if strings.HasPrefix(name, "uint") {
		return kir.Type("u" + strings.TrimPrefix(name, "uint"))
	}
	return kir.Type("i" + strings.TrimPrefix(name, "int"))
}

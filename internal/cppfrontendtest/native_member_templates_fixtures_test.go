package cppfrontendtest

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nativeMemberTemplateCatalog(t *testing.T) string {
	t.Helper()
	header, err := os.ReadFile("testdata/native_member_templates.hpp")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	unit := filepath.Join(d, "header.cpp")
	if err := os.WriteFile(unit, []byte(strings.TrimPrefix(string(header), "#pragma once\n")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var fs []any
	add := func(name, op, symbol, q string, params []kir.Value, result kir.Type, modes []string, types []kir.Type, args []kir.ForeignTemplateArgument) {
		fs = append(fs, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "native_member_templates.hpp", Symbol: symbol, ObjectOperation: op, ReceiverQualifier: q, Effects: "stateful", NoThrow: true, NoEscape: op != "", Safety: "trusted", TrustReason: "Reviewed synchronous explicit member specializations preserve native value and automatic owner contracts.", ParameterPassing: modes, TemplateArguments: types, TemplateSpecialization: args}})
	}
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		typ := nativeClassScalarType(f.name)
		arg := []kir.ForeignTemplateArgument{{Kind: "type", Type: typ}}
		owner := kir.NativeObjectTemplateType("native_member_templates.hpp", "member_templates::Owner", arg)
		self := []kir.Value{{Name: "self", Type: owner}}
		scalar := append(append([]kir.Value(nil), self...), kir.Value{Name: "input", Type: typ})
		objects := append(append([]kir.Value(nil), self...), kir.Value{Name: "input", Type: owner})
		add("Create_"+f.name, "constructor", "member_templates::Owner", "", []kir.Value{{Name: "input", Type: typ}}, owner, nil, nil, nil)
		add("Read_"+f.name, "const-method", "read", "&", self, typ, nil, []kir.Type{typ}, nil)
		add("Write_"+f.name, "method", "write", "&", scalar, kir.TypeVoid, nil, nil, arg)
		add("Exchange_"+f.name, "method", "exchange", "&", scalar, typ, []string{"receiver", "const-ref"}, nil, arg)
		for _, choose := range []bool{true, false} {
			flag, name := "false", "SelectFalse_"
			if choose {
				flag, name = "true", "SelectTrue_"
			}
			args := append(append([]kir.ForeignTemplateArgument(nil), arg...), kir.ForeignTemplateArgument{Kind: "constant", Type: kir.TypeU64, Value: "18446744073709551615"}, kir.ForeignTemplateArgument{Kind: "constant", Type: kir.TypeBool, Value: flag}, kir.ForeignTemplateArgument{Kind: "constant", Type: kir.TypeI64, Value: "-9223372036854775808"})
			add(name+f.name, "const-method", "select", "&", scalar, typ, nil, nil, args)
		}
		add("Clone_"+f.name, "const-method", "clone", "&", self, owner, nil, nil, arg)
		add("ConsumeClone_"+f.name, "method", "consume_clone", "&&", self, owner, nil, nil, arg)
		add("Copy_"+f.name, "method", "copy_from", "&", objects, kir.TypeVoid, []string{"receiver", "const-ref"}, nil, arg)
		add("ConsumeArgument_"+f.name, "method", "consume_argument", "&", objects, typ, []string{"receiver", "value"}, nil, arg)
		add("Defaults_"+f.name, "const-method", "defaults", "&", scalar, typ, nil, []kir.Type{typ}, nil)
		constants := []kir.ForeignTemplateArgument{{Kind: "constant", Type: kir.TypeU64, Value: "18446744073709551615"}, {Kind: "constant", Type: kir.TypeBool, Value: "true"}, {Kind: "constant", Type: kir.TypeI64, Value: "-9223372036854775808"}}
		add("Tag_"+f.name, "const-method", "tag", "&&", self, kir.TypeU64, nil, nil, constants)
	}
	owner := kir.NativeObjectTemplateType("native_member_templates.hpp", "member_templates::Owner", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeI64}})
	for _, x := range []struct {
		name string
		typ  kir.Type
	}{{"TextKind", kir.TypeString}, {"ArrayKind", kir.ArrayType(2, kir.ArrayType(3, kir.TypeString))}} {
		add(x.name, "const-method", "kind", "&", []kir.Value{{Name: "self", Type: owner}}, kir.TypeU64, nil, []kir.Type{x.typ}, nil)
	}
	for i, symbol := range []string{"reset", "live_count", "created_count", "released_count", "move_count"} {
		result := kir.TypeU64
		if i == 0 {
			result = kir.TypeVoid
		}
		add([]string{"Reset", "Live", "Created", "Released", "Moves"}[i], "", "member_templates::"+symbol, "", nil, result, nil, nil, nil)
	}
	raw, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "members", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func nativeMemberTemplateSource() string {
	var b strings.Builder
	var names []string
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		for _, prefix := range []string{"Create", "Read", "Write", "Exchange", "SelectTrue", "SelectFalse", "Clone", "ConsumeClone", "Copy", "ConsumeArgument", "Defaults", "Tag"} {
			names = append(names, prefix+"_"+f.name)
		}
	}
	names = append(names, "TextKind", "ArrayKind", "Reset", "Live", "Created", "Released", "Moves")
	b.WriteString(`import cpp {` + strings.Join(names, ",") + `} from "members";`)
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		b.WriteString(strings.NewReplacer("$T", f.name, "$ITEMS", strings.Join(f.items, ",")).Replace(`
 type Owner_$T=CppObject<"native_member_templates.hpp","member_templates::Owner",[$T]>;
 function Observe_$T(a:Owner_$T):$T{return Read_$T(a);}
 function Work_$T(seed:uint64):{values:[9]$T,tag:uint64}{
 const xs:[5]$T=[$ITEMS];let a=Create_$T(xs[0]);const v0=Observe_$T(a);Write_$T(a,xs[1]);const v1=Exchange_$T(a,xs[2]);
 const v2=SelectTrue_$T(a,xs[3]);const v3=SelectFalse_$T(a,xs[3]);const b=Clone_$T(a);const v4=Read_$T(b);const c=ConsumeClone_$T(b);const v5=Read_$T(c);
 Copy_$T(a,c);const v6=Read_$T(a);const d=Create_$T(xs[4]);const v7=ConsumeArgument_$T(a,d);const v8=Defaults_$T(a,xs[4]);const tag=Tag_$T(c);
 return {values:[v0,v1,v2,v3,v4,v5,v6,v7,v8],tag:tag};}
 function Evaluate_$T(seed:uint64):{values:[9]$T,tag:uint64,state:[4]uint64}{Reset();const r=Work_$T(seed);return {values:r.values,tag:r.tag,state:[Live(),Created(),Released(),Moves()]};}
 `))
	}
	b.WriteString(`function result():int64{const a=Create_int64(1);return int64(TextKind(a)+ArrayKind(a));}`)
	return b.String()
}

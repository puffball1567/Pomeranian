package cppfrontendtest

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nativeObjectArgumentCatalog(t *testing.T) string {
	t.Helper()
	h, err := os.ReadFile("testdata/native_object_arguments.hpp")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	unit := filepath.Join(d, "native.cpp")
	if err := os.WriteFile(unit, []byte(strings.TrimPrefix(string(h), "#pragma once\n")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var fs []any
	add := func(name, op, symbol, q string, params []kir.Value, result kir.Type, modes []string, template []kir.ForeignTemplateArgument) {
		fs = append(fs, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "native_object_arguments.hpp", Symbol: symbol, ObjectOperation: op, ReceiverQualifier: q, Effects: "stateful", NoThrow: true, NoEscape: op != "", Safety: "trusted", TrustReason: "Reviewed synchronous native lvalue references; no references retained and returned owners are independent.", ParameterPassing: modes, TemplateSpecialization: template}})
	}
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		typ := nativeClassScalarType(f.name)
		args := []kir.ForeignTemplateArgument{{Kind: "type", Type: typ}}
		cell := kir.NativeObjectTemplateType("native_object_arguments.hpp", "native_args::Cell", args)
		snapshot := kir.NativeObjectTemplateType("native_object_arguments.hpp", "native_args::Snapshot", args)
		one := []kir.Value{{Name: "self", Type: cell}}
		two := []kir.Value{{Name: "self", Type: cell}, {Name: "other", Type: cell}}
		add("Make_"+f.name, "factory", "native_args::make", "", []kir.Value{{Name: "v", Type: typ}}, cell, nil, args)
		add("Read_"+f.name, "function", "native_args::read", "", one, typ, []string{"const-ref"}, args)
		add("Write_"+f.name, "function", "native_args::write", "", []kir.Value{{Name: "dst", Type: cell}, {Name: "v", Type: typ}}, kir.TypeVoid, []string{"ref", "value"}, args)
		add("Copy_"+f.name, "function", "native_args::copy", "", two, kir.TypeVoid, []string{"ref", "const-ref"}, args)
		add("Same_"+f.name, "function", "native_args::same", "", two, kir.TypeBool, []string{"const-ref", "const-ref"}, args)
		add("Clone_"+f.name, "factory", "native_args::clone", "", one, cell, []string{"const-ref"}, args)
		add("Merge_"+f.name, "method", "merge", "&", two, kir.TypeVoid, []string{"receiver", "const-ref"}, nil)
		add("Assign_"+f.name, "const-method", "assign", "&", two, kir.TypeVoid, []string{"receiver", "ref"}, nil)
		add("MemberSame_"+f.name, "const-method", "same", "&", two, kir.TypeBool, []string{"receiver", "const-ref"}, nil)
		add("CloneOther_"+f.name, "const-method", "clone_other", "&", two, cell, []string{"receiver", "const-ref"}, nil)
		add("Snapshot_"+f.name, "constructor", "native_args::Snapshot", "", one, snapshot, []string{"const-ref"}, nil)
		add("Restore_"+f.name, "const-method", "restore", "&", []kir.Value{{Name: "self", Type: snapshot}, {Name: "dst", Type: cell}}, kir.TypeVoid, []string{"receiver", "ref"}, nil)
	}
	for _, s := range []struct{ name, symbol string }{{"Reset", "reset"}, {"Live", "live_count"}, {"Created", "created_count"}, {"Released", "released_count"}, {"Moves", "move_count"}} {
		result := kir.TypeU64
		if s.name == "Reset" {
			result = kir.TypeVoid
		}
		add(s.name, "", "native_args::"+s.symbol, "", nil, result, nil, nil)
	}
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "args", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	return p
}
func nativeObjectArgumentSource() string {
	var b strings.Builder
	var names []string
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		for _, p := range []string{"Make", "Read", "Write", "Copy", "Same", "Clone", "Merge", "Assign", "MemberSame", "CloneOther", "Snapshot", "Restore"} {
			names = append(names, p+"_"+f.name)
		}
	}
	names = append(names, "Reset", "Live", "Created", "Released", "Moves")
	b.WriteString(`import cpp {` + strings.Join(names, ",") + `} from "args";`)
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		b.WriteString(strings.NewReplacer("$T", f.name, "$ITEMS", strings.Join(f.items, ",")).Replace(`
 type Cell_$T=CppObject<"native_object_arguments.hpp","native_args::Cell",[$T]>;
 function Forward_$T(dst:Cell_$T,src:Cell_$T):void{Copy_$T(dst,src);}
 function Values_$T(seed:uint64):{values:[9]$T,identity:[4]boolean}{
 const xs:[5]$T=[$ITEMS];let a=Make_$T(xs[0]);let b=Make_$T(xs[1]);const v0=Read_$T(a);const v1=Read_$T(b);
 Write_$T(b,xs[2]);const v2=Read_$T(b);Merge_$T(a,b);const v3=Read_$T(a);Write_$T(b,xs[3]);Forward_$T(a,b);const v4=Read_$T(a);Assign_$T(a,b);
 const snapshot=Snapshot_$T(a);Write_$T(a,xs[4]);const v5=Read_$T(a);Restore_$T(snapshot,a);const v6=Read_$T(a);const c=Clone_$T(a);const d=CloneOther_$T(a,b);
 return {values:[v0,v1,v2,v3,v4,v5,v6,Read_$T(c),Read_$T(d)],identity:[Same_$T(a,a),Same_$T(a,b),MemberSame_$T(a,a),MemberSame_$T(a,c)]};}
 function Evaluate_$T(seed:uint64):{values:[9]$T,identity:[4]boolean,state:[4]uint64}{Reset();const r=Values_$T(seed);return {values:r.values,identity:r.identity,state:[Live(),Created(),Released(),Moves()]};}
 `))
	}
	b.WriteString(`function result():int64{return 42;}`)
	return b.String()
}

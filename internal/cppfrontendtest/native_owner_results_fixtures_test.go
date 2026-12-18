package cppfrontendtest

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nativeOwnerResultCatalog(t *testing.T) string {
	t.Helper()
	h, err := os.ReadFile("testdata/native_owner_results.hpp")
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
		fs = append(fs, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "native_owner_results.hpp", Symbol: symbol, ObjectOperation: op, ReceiverQualifier: q, Effects: "stateful", NoThrow: true, NoEscape: op != "", Safety: "trusted", TrustReason: "Reviewed native value results create or transfer independent automatic owners; no caller references are retained.", ParameterPassing: modes, TemplateSpecialization: template}})
	}
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		typ := nativeClassScalarType(f.name)
		args := []kir.ForeignTemplateArgument{{Kind: "type", Type: typ}}
		owner := kir.NativeObjectTemplateType("native_owner_results.hpp", "native_results::Owner", args)
		snapshot := kir.NativeObjectTemplateType("native_owner_results.hpp", "native_results::Snapshot", args)
		for _, x := range []struct{ name, symbol, mode string }{{"Make", "make", "value"}, {"MakeRef", "from_ref", "const-ref"}} {
			add(x.name+"_"+f.name, "factory", "native_results::"+x.symbol, "", []kir.Value{{Name: "input", Type: typ}}, owner, []string{x.mode}, args)
		}
		self := []kir.Value{{Name: "self", Type: owner}}
		snap := []kir.Value{{Name: "self", Type: snapshot}}
		add("Read_"+f.name, "const-method", "read", "&", self, typ, nil, nil)
		add("Clone_"+f.name, "const-method", "clone", "&", self, owner, nil, nil)
		add("SetClone_"+f.name, "method", "set_clone", "&", append(append([]kir.Value{}, self...), kir.Value{Name: "v", Type: typ}), owner, []string{"receiver", "const-ref"}, nil)
		add("Freeze_"+f.name, "method", "freeze", "&&", append(append([]kir.Value{}, self...), kir.Value{Name: "v", Type: typ}), snapshot, nil, nil)
		add("SnapshotRead_"+f.name, "const-method", "read", "&", snap, typ, nil, nil)
		add("Thaw_"+f.name, "method", "thaw", "&&", snap, owner, nil, nil)
	}
	for _, s := range []struct{ name, symbol string }{{"Reset", "reset"}, {"Live", "live_count"}, {"Created", "created_count"}, {"Released", "released_count"}, {"Moves", "move_count"}} {
		result := kir.TypeU64
		if s.name == "Reset" {
			result = kir.TypeVoid
		}
		add(s.name, "", "native_results::"+s.symbol, "", nil, result, nil, nil)
	}
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "results", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func nativeOwnerResultSource() string {
	var b strings.Builder
	var names []string
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		for _, p := range []string{"Make", "MakeRef", "Read", "Clone", "SetClone", "Freeze", "SnapshotRead", "Thaw"} {
			names = append(names, p+"_"+f.name)
		}
	}
	names = append(names, "Reset", "Live", "Created", "Released")
	b.WriteString(`import cpp {` + strings.Join(names, ",") + `} from "results";`)
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		b.WriteString(strings.NewReplacer("$T", f.name, "$ITEMS", strings.Join(f.items, ",")).Replace(`
 type Owner_$T=CppObject<"native_owner_results.hpp","native_results::Owner",[$T]>;
 type Snapshot_$T=CppObject<"native_owner_results.hpp","native_results::Snapshot",[$T]>;
 function Forward_$T(v:Owner_$T,x:$T):Snapshot_$T{return Freeze_$T(v,x);}
 function Values_$T(seed:uint64):[8]$T{
 const xs:[5]$T=[$ITEMS];let a=Make_$T(xs[0]);const first=Read_$T(a);const b=Clone_$T(a);let c=SetClone_$T(a,xs[1]);const changed=Read_$T(a);const copied=Read_$T(b);const set=Read_$T(c);
 const frozen=Forward_$T(c,xs[2]);const frozenValue=SnapshotRead_$T(frozen);let d=Thaw_$T(frozen);const thawed=Read_$T(d);d=MakeRef_$T(xs[3]);const replaced=Read_$T(d);const e=Clone_$T(Make_$T(xs[4]));
 return [first,changed,copied,set,frozenValue,thawed,replaced,Read_$T(e)];}
 function Evaluate_$T(seed:uint64):{values:[8]$T,state:[3]uint64}{Reset();const r=Values_$T(seed);return {values:r,state:[Live(),Created(),Released()]};}
 `))
	}
	b.WriteString(`function result():int64{return 42;}`)
	return b.String()
}

package cppfrontendtest

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nativeReceiverCatalog(t *testing.T) string {
	t.Helper()
	h, err := os.ReadFile("testdata/native_receivers.hpp")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	unit := filepath.Join(d, "fixture.cpp")
	if err := os.WriteFile(unit, []byte(strings.TrimPrefix(string(h), "#pragma once\n")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var fs []any
	add := func(name, op, symbol, q string, params []kir.Value, result kir.Type, modes []string) {
		fs = append(fs, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "native_receivers.hpp", Symbol: symbol, ObjectOperation: op, ReceiverQualifier: q, Effects: "stateful", NoThrow: true, NoEscape: op != "", Safety: "trusted", TrustReason: "Reviewed inline native receiver; scalar snapshots and receiver addresses do not escape.", ParameterPassing: modes}})
	}
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		typ := nativeClassScalarType(f.name)
		owner := kir.NativeObjectTemplateType("native_receivers.hpp", "native_receivers::Owner", []kir.ForeignTemplateArgument{{Kind: "type", Type: typ}})
		self := []kir.Value{{Name: "self", Type: owner}}
		add("Create_"+f.name, "constructor", "native_receivers::Owner", "", []kir.Value{{Name: "v", Type: typ}}, owner, nil)
		add("Read_"+f.name, "const-method", "read", "&", self, typ, nil)
		add("Replace_"+f.name, "method", "replace", "&", append(append([]kir.Value{}, self...), kir.Value{Name: "v", Type: typ}), kir.TypeVoid, []string{"receiver", "const-ref"})
		for _, p := range []string{"Finish", "FinishConst"} {
			op := "method"
			if p == "FinishConst" {
				op = "const-method"
			}
			add(p+"_"+f.name, op, "finish", "&&", self, typ, nil)
		}
		for i, p := range []string{"TagL", "TagM", "TagR", "TagC"} {
			op, q := "const-method", "&"
			if i == 1 || i == 2 {
				op = "method"
			}
			if i >= 2 {
				q = "&&"
			}
			add(p+"_"+f.name, op, "select", q, self, kir.TypeU64, nil)
		}
	}
	for _, s := range []struct{ name, symbol string }{{"Reset", "reset"}, {"Live", "live_count"}, {"Created", "created_count"}, {"Released", "released_count"}} {
		result := kir.TypeU64
		if s.name == "Reset" {
			result = kir.TypeVoid
		}
		add(s.name, "", "native_receivers::"+s.symbol, "", nil, result, nil)
	}
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "receivers", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func nativeReceiverSource() string {
	var b strings.Builder
	var names []string
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		for _, p := range []string{"Create", "Read", "Replace", "Finish", "FinishConst", "TagL", "TagM", "TagR", "TagC"} {
			names = append(names, p+"_"+f.name)
		}
	}
	names = append(names, "Reset", "Live", "Created", "Released")
	b.WriteString(`import cpp {` + strings.Join(names, ",") + `} from "receivers";`)
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		b.WriteString(strings.NewReplacer("$T", f.name, "$ITEMS", strings.Join(f.items, ",")).Replace(`
 type Owner_$T=CppObject<"native_receivers.hpp","native_receivers::Owner",[$T]>;
 function FinishThrough_$T(v:Owner_$T):$T{return Finish_$T(v);}
 function Values_$T(seed:uint64):{values:[4]$T,tags:[4]uint64}{
 const xs:[5]$T=[$ITEMS];let a=Create_$T(xs[0]);const v0=Read_$T(a);const t0=TagL_$T(a);const t1=TagM_$T(a);Replace_$T(a,xs[1]);const v1=Read_$T(a);const v2=FinishThrough_$T(a);
 const b=Create_$T(xs[2]);const v3=FinishConst_$T(b);const c=Create_$T(xs[3]);const t2=TagR_$T(c);const d=Create_$T(xs[4]);const t3=TagC_$T(d);
 return {values:[v0,v1,v2,v3],tags:[t0,t1,t2,t3]};}
 function Evaluate_$T(seed:uint64):{values:[4]$T,tags:[4]uint64,state:[3]uint64}{Reset();const r=Values_$T(seed);return {values:r.values,tags:r.tags,state:[Live(),Created(),Released()]};}
 `))
	}
	b.WriteString(`function result():int64{return 42;}`)
	return b.String()
}

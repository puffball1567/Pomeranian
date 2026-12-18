package cppfrontendtest

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nativeConsumingCatalog(t *testing.T) string {
	t.Helper()
	h, err := os.ReadFile("testdata/native_consuming_arguments.hpp")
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
		fs = append(fs, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "native_consuming_arguments.hpp", Symbol: symbol, ObjectOperation: op, ReceiverQualifier: q, Effects: "stateful", NoThrow: true, NoEscape: op != "", Safety: "trusted", TrustReason: "Reviewed native ownership transfer; no references to wrapper objects are retained.", ParameterPassing: modes, TemplateSpecialization: template}})
	}
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		typ := nativeClassScalarType(f.name)
		args := []kir.ForeignTemplateArgument{{Kind: "type", Type: typ}}
		owner := kir.NativeObjectTemplateType("native_consuming_arguments.hpp", "native_consume::Owner", args)
		slot := kir.NativeObjectTemplateType("native_consuming_arguments.hpp", "native_consume::Slot", args)
		one := []kir.Value{{Name: "input", Type: owner}}
		add("Make_"+f.name, "factory", "native_consume::make", "", []kir.Value{{Name: "input", Type: typ}}, owner, nil, args)
		add("Read_"+f.name, "const-method", "read", "&", one, typ, nil, nil)
		for _, s := range []struct {
			name, symbol, mode string
			result             kir.Type
		}{{"Value", "take_value", "value", typ}, {"Rvalue", "take_rvalue", "rvalue-ref", typ}, {"ConstRvalue", "take_const_rvalue", "const-rvalue-ref", typ}, {"RelayValue", "relay_value", "value", owner}, {"RelayRvalue", "relay_rvalue", "rvalue-ref", owner}, {"FromConst", "from_const_rvalue", "const-rvalue-ref", owner}, {"Sink", "sink", "value", kir.TypeVoid}} {
			op := "function"
			if s.result == owner {
				op = "factory"
			}
			add(s.name+"_"+f.name, op, "native_consume::"+s.symbol, "", one, s.result, []string{s.mode}, args)
		}
		add("Slot_"+f.name, "constructor", "native_consume::Slot", "", one, slot, []string{"value"}, nil)
		add("SlotRead_"+f.name, "const-method", "read", "&", []kir.Value{{Name: "self", Type: slot}}, typ, nil, nil)
		two := []kir.Value{{Name: "self", Type: slot}, {Name: "input", Type: owner}}
		add("SlotValue_"+f.name, "method", "take_value", "&", two, typ, []string{"receiver", "value"}, nil)
		add("Receive_"+f.name, "const-method", "receive", "&", two, owner, []string{"receiver", "rvalue-ref"}, nil)
		add("Inspect_"+f.name, "const-method", "inspect", "&", two, typ, []string{"receiver", "const-rvalue-ref"}, nil)
	}
	for _, s := range []struct{ name, symbol string }{{"Reset", "reset"}, {"Live", "live_count"}, {"Created", "created_count"}, {"Released", "released_count"}, {"Moves", "move_count"}} {
		result := kir.TypeU64
		if s.name == "Reset" {
			result = kir.TypeVoid
		}
		add(s.name, "", "native_consume::"+s.symbol, "", nil, result, nil, nil)
	}
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "consume", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	return p
}
func nativeConsumingSource() string {
	var b strings.Builder
	var names []string
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		for _, p := range []string{"Make", "Read", "Value", "Rvalue", "ConstRvalue", "RelayValue", "RelayRvalue", "FromConst", "Sink", "Slot", "SlotRead", "SlotValue", "Receive", "Inspect"} {
			names = append(names, p+"_"+f.name)
		}
	}
	names = append(names, "Reset", "Live", "Created", "Released", "Moves")
	b.WriteString(`import cpp {` + strings.Join(names, ",") + `} from "consume";`)
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		b.WriteString(strings.NewReplacer("$T", f.name, "$ITEMS", strings.Join(f.items, ",")).Replace(`
 type Owner_$T=CppObject<"native_consuming_arguments.hpp","native_consume::Owner",[$T]>;
 function Forward_$T(v:Owner_$T):Owner_$T{return RelayValue_$T(v);}
 function Values_$T(seed:uint64):[10]$T{
 const xs:[5]$T=[$ITEMS];const a=Make_$T(xs[0]);const v0=Value_$T(a);const b=Make_$T(xs[1]);const v1=Rvalue_$T(b);const c=Make_$T(xs[2]);const v2=ConstRvalue_$T(c);
 const d=Make_$T(xs[3]);const e=Forward_$T(d);const v3=Read_$T(e);const f=Make_$T(xs[4]);const g=RelayRvalue_$T(f);const v4=Read_$T(g);
 const h=Make_$T(xs[0]);const i=FromConst_$T(h);const v5=Read_$T(i);const j=Make_$T(xs[1]);let slot=Slot_$T(j);const v6=SlotRead_$T(slot);
 const k=Make_$T(xs[2]);const v7=SlotValue_$T(slot,k);const l=Make_$T(xs[3]);const m=Receive_$T(slot,l);const v8=Read_$T(m);const n=Make_$T(xs[4]);const v9=Inspect_$T(slot,n);const o=Make_$T(xs[0]);Sink_$T(o);
 return [v0,v1,v2,v3,v4,v5,v6,v7,v8,v9];}
 function Evaluate_$T(seed:uint64):{values:[10]$T,state:[4]uint64}{Reset();const r=Values_$T(seed);return {values:r,state:[Live(),Created(),Released(),Moves()]};}
 `))
	}
	b.WriteString(`function result():int64{return 42;}`)
	return b.String()
}

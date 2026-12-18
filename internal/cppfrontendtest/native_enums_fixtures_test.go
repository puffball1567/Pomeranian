package cppfrontendtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var enumProfiles = []struct {
	name, source string
	typ          kir.Type
	high         uint64
}{
	{"I8", "int8", kir.TypeI8, 127}, {"I16", "int16", kir.TypeI16, 32767}, {"I32", "int32", kir.TypeI32, 2147483647}, {"I64", "int64", kir.TypeI64, 9223372036854775807},
	{"U8", "uint8", kir.TypeU8, 255}, {"U16", "uint16", kir.TypeU16, 65535}, {"U32", "uint32", kir.TypeU32, 4294967295}, {"U64", "uint64", kir.TypeU64, ^uint64(0)},
}

func nativeEnumCatalog(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	b, err := os.ReadFile("testdata/native_enums.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(d, "enums.cpp")
	if err = os.WriteFile(unit, []byte(strings.ReplaceAll(string(b), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	var functions []any
	add := func(name, symbol string, params []kir.Value, result kir.Type, passing, mode []string, stateful bool) {
		if params == nil {
			params = []kir.Value{}
		}
		effects := "pure"
		if stateful {
			effects = "stateful"
		}
		c := kir.ForeignCPP{Header: "native_enums.hpp", Symbol: "enum_fixture::" + symbol, Effects: effects, NoThrow: true, Safety: "trusted", TrustReason: "Reviewed scoped enum fixture preserves complete values and retains no argument references.", ParameterPassing: passing, NoEscape: len(passing) > 0}
		if len(mode) > 0 {
			c.ResultPassing = mode[0]
		}
		functions = append(functions, map[string]any{"name": name, "parameters": params, "result": result, "contract": c})
	}
	for _, p := range enumProfiles {
		typ := kir.NativeEnumType("native_enums.hpp", "enum_fixture::"+p.name, p.typ)
		for _, member := range []string{"Zero", "One", "High"} {
			add(member+p.name, p.name+"::"+member, nil, typ, nil, []string{"enum-member"}, false)
		}
		add("Echo"+p.name, "echo_"+strings.ToLower(p.name), []kir.Value{{Name: "x", Type: typ}}, typ, nil, nil, false)
		add("Choose"+p.name, "choose_"+strings.ToLower(p.name), []kir.Value{{Name: "x", Type: typ}, {Name: "y", Type: typ}}, typ, []string{"const-ref", "const-ref"}, nil, false)
	}
	u8 := kir.NativeEnumType("native_enums.hpp", "enum_fixture::U8", kir.TypeU8)
	add("OtherOne", "Other::One", nil, kir.NativeEnumType("native_enums.hpp", "enum_fixture::Other", kir.TypeU8), nil, []string{"enum-member"}, false)
	add("Reset", "reset", nil, kir.TypeVoid, nil, nil, true)
	add("Step", "step", []kir.Value{{Name: "x", Type: kir.TypeU8}}, u8, nil, nil, true)
	add("Pair", "pair", []kir.Value{{Name: "a", Type: u8}, {Name: "b", Type: u8}}, kir.TypeU64, nil, nil, false)
	add("Trace", "get_trace", nil, kir.TypeU64, nil, nil, true)
	add("Calls", "get_calls", nil, kir.TypeU64, nil, nil, true)
	data, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "enums", "functions": functions}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = cppbindings.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func nativeEnumSource() string {
	var out strings.Builder
	for _, p := range enumProfiles {
		fmt.Fprintf(&out, `import cpp {Zero%s,One%s,High%s,Echo%s,Choose%s} from "enums";type E%s=CppEnum<"native_enums.hpp","enum_fixture::%s",%s>;`, p.name, p.name, p.name, p.name, p.name, p.name, p.name, p.source)
		r := strings.NewReplacer("$N", p.name, "$T", p.source)
		out.WriteString(r.Replace(`function Run$N(x:uint64,y:uint64):[22]uint64{
 let a=enumFromValue<E$N>($T(x));const copy=a;a=enumFromValue<E$N>($T(y));
 const echoed=Echo$N(copy);let values:[2]E$N=[copy,a];const saved=values;values[0]=High$N();
 let record:{mode:E$N}={mode:copy};const original=record;record.mode=One$N();
 let sum:uint64=0;for(const v of saved){sum+=uint64(enumValue(v));}
 return [uint64(enumValue(enumFromValue<E$N>($T(x)))),uint64(enumValue(a)),uint64(enumValue(copy)),uint64(enumValue(echoed)),
 uint64(enumValue(saved[0])),uint64(enumValue(values[0])),uint64(enumValue(saved[1])),uint64(enumValue(original.mode)),uint64(enumValue(record.mode)),
 uint64(enumValue(Zero$N())),uint64(enumValue(One$N())),uint64(enumValue(High$N())),copy==a?1:0,copy!=a?1:0,copy<a?1:0,copy<=a?1:0,copy>a?1:0,copy>=a?1:0,
 uint64(enumValue(Choose$N(a,copy))),uint64(sizeOf<E$N>()),sum,alignOf<E$N>()>0?1:0];}`))
	}
	out.WriteString(`import cpp {Reset,Step,Pair,Trace,Calls} from "enums";function Evaluate(x:uint64,y:uint64):[179]uint64{Reset();const pair=Pair(Step(uint8(1)),Step(uint8(2)));return [`)
	for _, p := range enumProfiles {
		fmt.Fprintf(&out, "...Run%s(x,y),", p.name)
	}
	out.WriteString(`pair,Trace(),Calls()];}function result():int64{return int64(Evaluate(20,22)[178])+40;}`)
	return out.String()
}

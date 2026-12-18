package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const enumOperationsHeader = "native_enum_cells.hpp"

func enumOperationsType(name string, base kir.Type) kir.Type {
	return kir.NativeEnumType(enumOperationsHeader, "enum_fixture::"+name, base)
}

func enumOperationsPlan() cppbindings.DiscoveryPlan {
	p := cppbindings.DiscoveryPlan{Version: 1, Library: "enum-ops", Header: enumOperationsHeader}
	add := func(name, symbol string, borrow bool, sig *cppbindings.DiscoverySignature) {
		p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: name, Symbol: symbol, NoEscape: borrow, Signature: sig, TrustReason: "Reviewed nonthrowing enum snapshots; native owners move uniquely and retain no caller references."})
	}
	for _, profile := range enumProfiles {
		for _, member := range []string{"Zero", "One", "High"} {
			p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: member + profile.name, Symbol: "enum_fixture::" + profile.name + "::" + member, Kind: "enum-member", TrustReason: "Reviewed named scoped enumerator."})
		}
		add("Echo"+profile.name, "enum_cells::Holder::"+strings.ToLower(profile.name), true, nil)
	}
	p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: "OtherOne", Symbol: "enum_fixture::Other::One", Kind: "enum-member", TrustReason: "Reviewed distinct scoped enumerator."})
	for _, profile := range []struct {
		name, label string
		base        kir.Type
	}{{"U64", "64", kir.TypeU64}, {"I8", "8", kir.TypeI8}} {
		add("Create"+profile.label, "enum_cells::Holder::Holder", true, &cppbindings.DiscoverySignature{Parameters: []kir.Type{enumOperationsType(profile.name, profile.base)}, Result: kir.TypeVoid, ParameterPassing: []string{"const-ref"}})
	}
	for _, op := range []struct{ name, symbol string }{{"Has", "has"}, {"Read", "read"}, {"Set", "set"}, {"Exchange", "exchange"}} {
		add(op.name, "enum_cells::Holder::"+op.symbol, true, nil)
	}
	for _, mode := range []struct{ name, passing string }{{"SelectValue", "value"}, {"SelectRef", "const-ref"}} {
		typ := enumOperationsType("U64", kir.TypeU64)
		add(mode.name, "enum_cells::Holder::select", true, &cppbindings.DiscoverySignature{Parameters: []kir.Type{typ}, Result: typ, ParameterPassing: []string{mode.passing}, Receiver: "const"})
	}
	for _, op := range []struct{ name, symbol string }{{"Reset", "reset"}, {"Live", "live_count"}, {"Created", "created_count"}, {"Released", "released_count"}} {
		add(op.name, "enum_cells::"+op.symbol, false, nil)
	}
	for _, op := range []struct{ name, symbol string }{{"ResetTrace", "reset"}, {"Step", "step"}, {"Trace", "get_trace"}, {"Calls", "get_calls"}} {
		add(op.name, "enum_fixture::"+op.symbol, false, nil)
	}
	return p
}

func enumOperationsCatalog(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	header, err := os.ReadFile("testdata/" + enumOperationsHeader)
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(d, "enum-cells.cpp")
	if err = os.WriteFile(unit, []byte(strings.ReplaceAll(string(header), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata"}, unit)
	p := enumOperationsPlan()
	b, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{"testdata"}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := cppbindings.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	var names []cppbindings.Selection
	for _, s := range p.Functions {
		names = append(names, cppbindings.Selection{Name: s.Name})
	}
	f, err := c.Resolve([]cppbindings.Import{{Library: p.Library, Names: names}}, nil)
	if err != nil || len(f) != 49 {
		t.Fatal("incomplete enum operations catalog", len(f), err)
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func enumOperationsSource() string {
	var out strings.Builder
	fmt.Fprint(&out, `type Holder=CppObject<"native_enum_cells.hpp","enum_cells::Holder">;import cpp {Create64,Create8,Has,Read,Set,Exchange,SelectValue,SelectRef,Reset,Live,Created,Released,ResetTrace,Step,Trace,Calls,OtherOne} from "enum-ops";`)
	for _, p := range enumProfiles {
		fmt.Fprintf(&out, `import cpp {Zero%s,One%s,High%s,Echo%s} from "enum-ops";type E%s=CppEnum<"native_enum_cells.hpp","enum_fixture::%s",%s>;`, p.name, p.name, p.name, p.name, p.name, p.name, p.source)
		out.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(`
function Dispatch$N(value:E$N):uint64{switch(value){case Zero$N():return 10;case One$N():return 20;case High$N():return 30;default:return 40;}}
function Flow$N(value:E$N):uint64{let n:uint64=0;switch(value){default:n=100;case Zero$N():n+=3;case One$N():n+=5;break;case High$N():n=9;}return n;}
function Loop$N(value:E$N):uint64{let n:uint64=0;for(const v of [value,Zero$N(),One$N(),High$N()]){switch(v){case One$N():continue;case Zero$N():n+=2;break;default:n+=3;}n+=5;}return n;}
function Width$N(p:Holder,x:uint64,y:uint64):[5]uint64{const v=enumFromValue<E$N>($T(x));return [uint64(enumValue(Echo$N(p,v))),Dispatch$N(v),Flow$N(v),Loop$N(v),Dispatch$N(enumFromValue<E$N>($T(y)))];}`))
	}
	out.WriteString(`function Pass(p:Holder):Holder{return p;}function Observe(p:Holder):EU64{return Read(p);}
function Values(x:uint64,y:uint64):[56]uint64{
 let seed=enumFromValue<EU64>(x);let p=Create64(seed);const q=Create8(enumFromValue<EI8>(int8(x)));const first=Read(p);seed=enumFromValue<EU64>(y);const retained=Read(p);
 Set(p,seed);seed=ZeroU64();const saved=Read(p);const old=Exchange(p,enumFromValue<EU64>(x));const exchanged=Read(p);
 const byValue=SelectValue(p,enumFromValue<EU64>(y));const byRef=SelectRef(p,enumFromValue<EU64>(y));const observed=Observe(p);
 let moved=Pass(p);moved=Create64(enumFromValue<EU64>(y));const selected=(x&1)==0?Create8(enumFromValue<EI8>(int8(y))):Create64(enumFromValue<EU64>(y));
 Create64(enumFromValue<EU64>(uint64(42)));const before=Live();let inCase:uint64=0;
 switch(Read(moved)){case OneU64():{const temporary=Create8(enumFromValue<EI8>(int8(x)));inCase=uint64(enumValue(Read(temporary)));}break;default:{const temporary=Create64(enumFromValue<EU64>(x));inCase=enumValue(Read(temporary));}}
 return [Has(moved)?1:0,Has(q)?1:0,enumValue(first),enumValue(retained),enumValue(Read(q)),enumValue(saved),enumValue(old),enumValue(exchanged),enumValue(byValue),enumValue(byRef),enumValue(observed),enumValue(Read(moved)),enumValue(Read(selected)),before,inCase,Live(),`)
	for _, p := range enumProfiles {
		fmt.Fprintf(&out, "...Width%s(moved,x,y),", p.name)
	}
	out.WriteString(`];}
function Effects(n:uint8):[5]uint64{ResetTrace();let result:uint64=0;switch(Step(n)){default:result=99;case Step(uint8(0)):result+=5;case Step(uint8(1)):result+=7;break;case Step(uint8(2)):result+=11;break;}const trace=Trace();const calls=Calls();switch(Step(uint8(1))){}return [result,trace,calls,Trace(),Calls()];}
function Evaluate(x:uint64,y:uint64):[64]uint64{Reset();const values=Values(x,y);const effects=Effects(uint8(x&3));return [...values,...effects,Live(),Created(),Released()];}
function result():int64{return int64(Evaluate(20,22)[63])+36;}`)
	return out.String()
}

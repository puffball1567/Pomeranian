package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const nativeScalarSource = `import cpp {Create32,Has32,Read32,Set32,Exchange32,Create64,Has64,Read64,Set64,Exchange64,Echo,HasEcho,I8,I16,I32,I64,U8,U16,U32,U64,Boolean,F32,F64,Reset,Live,Created,Released} from "cells";
function Values(x:uint64,y:uint64,a:uint32,b:uint32):[24]uint64{
 let input32=bitCast<float32>(a);let input64=bitCast<float64>(x);
 let c32=Create32(input32);let c64=Create64(input64);const e=Echo();
 const first32=Read32(c32);const first64=Read64(c64);
 input32=bitCast<float32>(b);input64=bitCast<float64>(y);
 const retained32=Read32(c32);const retained64=Read64(c64);
 Set32(c32,input32);Set64(c64,input64);input32=float32(0);input64=float64(0);
 const saved32=Read32(c32);const saved64=Read64(c64);
 const old32=Exchange32(c32,bitCast<float32>(a));const old64=Exchange64(c64,bitCast<float64>(x));
 return [Has32(c32)?1:0,Has64(c64)?1:0,HasEcho(e)?1:0,
 uint64(bitCast<uint32>(first32)),bitCast<uint64>(first64),uint64(bitCast<uint32>(retained32)),bitCast<uint64>(retained64),
 uint64(bitCast<uint32>(saved32)),bitCast<uint64>(saved64),uint64(bitCast<uint32>(old32)),uint64(bitCast<uint32>(Read32(c32))),bitCast<uint64>(old64),bitCast<uint64>(Read64(c64)),
 uint64(I8(e,int8(x))),uint64(I16(e,int16(x))),uint64(I32(e,int32(x))),uint64(I64(e,int64(x))),uint64(U8(e,uint8(x))),uint64(U16(e,uint16(x))),uint64(U32(e,uint32(x))),U64(e,x),Boolean(e,(x&1)!=0)?1:0,
 uint64(bitCast<uint32>(F32(e,bitCast<float32>(a)))),bitCast<uint64>(F64(e,bitCast<float64>(y)))];
}
function Evaluate(x:uint64,y:uint64,a:uint32,b:uint32):[27]uint64{Reset();const values=Values(x,y,a,b);return [...values,Live(),Created(),Released()];}
function result():int64{return int64(Evaluate(20,22,0,0)[26])+39;}`

func nativeScalarPlan() cppbindings.DiscoveryPlan {
	p := cppbindings.DiscoveryPlan{Version: 1, Library: "cells", Header: "native_scalar_cells.hpp"}
	add := func(name, symbol string, borrow bool, sig *cppbindings.DiscoverySignature) {
		p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: name, Symbol: "scalar_cells::" + symbol, NoEscape: borrow, Signature: sig, TrustReason: "Reviewed nothrow move-only cells copy scalar snapshots and never retain caller references."})
	}
	for _, cell := range []struct {
		suffix string
		typ    kir.Type
	}{{"32", kir.TypeF32}, {"64", kir.TypeF64}} {
		add("Create"+cell.suffix, "Cell"+cell.suffix+"::Cell"+cell.suffix, true, &cppbindings.DiscoverySignature{Parameters: []kir.Type{cell.typ}, Result: kir.TypeVoid, ParameterPassing: []string{"const-ref"}})
		for _, op := range []struct{ name, method string }{{"Has", "has"}, {"Read", "read"}, {"Set", "set"}, {"Exchange", "exchange"}} {
			add(op.name+cell.suffix, "Cell"+cell.suffix+"::"+op.method, true, nil)
		}
	}
	add("Echo", "Echo::Echo", true, nil)
	add("HasEcho", "Echo::has", true, nil)
	for _, s := range []struct{ name, symbol string }{{"I8", "i8"}, {"I16", "i16"}, {"I32", "i32"}, {"I64", "i64"}, {"U8", "u8"}, {"U16", "u16"}, {"U32", "u32"}, {"U64", "u64"}, {"Boolean", "boolean"}, {"F32", "f32"}, {"F64", "f64"}} {
		add(s.name, "Echo::"+s.symbol, true, nil)
	}
	for _, s := range []struct{ name, symbol string }{{"Reset", "reset"}, {"Live", "live_count"}, {"Created", "created_count"}, {"Released", "released_count"}} {
		add(s.name, s.symbol, false, nil)
	}
	return p
}

func nativeScalarCatalog(t *testing.T) string {
	t.Helper()
	header, err := os.ReadFile("testdata/native_scalar_cells.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(t.TempDir(), "cells.cpp")
	if err = os.WriteFile(unit, []byte(strings.ReplaceAll(string(header), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	checked, err := exec.CommandContext(ctx, os.Getenv("KIR_KOICHIRO"), "--format=json", unit, "--", "-std=c++20").Output()
	var report struct {
		Findings []json.RawMessage   `json:"findings"`
		Scope    []koichiroFileScope `json:"scope"`
		Coverage struct {
			UnsafeVouches []json.RawMessage `json:"unsafeVouches"`
		} `json:"coverage"`
	}
	if err != nil || json.Unmarshal(checked, &report) != nil || report.Findings == nil || len(report.Findings) != 0 || len(report.Coverage.UnsafeVouches) != 0 {
		t.Fatalf("native scalar fixture gate: %v %s", err, checked)
	}
	scope, err := verifyKoichiroFrontendScope([]string{unit}, report.Scope)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(scope)
	p := nativeScalarPlan()
	data, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{"testdata"}})
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Version   int `json:"version"`
		Libraries []struct {
			Functions []struct {
				Contract kir.ForeignCPP `json:"contract"`
			} `json:"functions"`
		} `json:"libraries"`
	}
	if err = json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Libraries) != 1 || len(doc.Libraries[0].Functions) != 27 {
		t.Fatal("incomplete scalar class catalog")
	}
	references := 0
	for _, f := range doc.Libraries[0].Functions {
		for _, mode := range f.Contract.ParameterPassing {
			if mode == "const-ref" {
				references++
			}
		}
	}
	if references != 15 {
		t.Fatal("missing native scalar reference modes", references)
	}
	if _, err = cppbindings.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

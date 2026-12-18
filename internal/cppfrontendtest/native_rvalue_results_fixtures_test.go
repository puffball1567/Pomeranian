package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"path/filepath"
	"testing"
)

func nativeRvaluePlan(t *testing.T) cppbindings.DiscoveryPlan {
	t.Helper()
	nativeReferencePlan(t) // Check the complete native implementation before discovery.
	b, err := os.ReadFile(nativeReferenceDirectory + "/rvalue-selections.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func nativeRvalueCatalog(t *testing.T) string {
	t.Helper()
	p := nativeRvaluePlan(t)
	opts := cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeReferenceDirectory}}
	b, err := cppbindings.Discover(context.Background(), p, opts)
	if err != nil {
		t.Fatal(err)
	}
	again, err := cppbindings.Discover(context.Background(), p, opts)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("nondeterministic rvalue catalog", err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

const nativeRvalueSource = `import cpp {Create,Read,Add,Reset,Live,Created,Released,TakeBOOL,ConstBOOL,TakeI8,ConstI8,TakeU8,ConstU8,TakeI16,ConstI16,TakeU16,ConstU16,TakeI32,ConstI32,TakeU32,ConstU32,TakeI64,ConstI64,TakeU64,ConstU64,TakeF32,ConstF32,TakeF64,ConstF64,TakeMODE,ConstMODE,PeekR,BumpR,AliasR,FinishSelf,ConstFinishSelf,ViewSelf,ConstViewSelf} from "references";
type Number=CppObject<"number.hpp","native_ref_results::Number">;
function Snapshot(value:Number):uint64{return AliasR(value);}
function Change(value:Number):uint64{return BumpR(value);}
function Work(x:uint64,y:uint64):{words:[22]uint64,narrow:[2]float32,wide:[2]float64}{
 const m0=Create(x);const v_m0=TakeBOOL(m0);
 const c0=Create(x);const v_c0=ConstBOOL(c0);
 const m1=Create(x);const v_m1=TakeI8(m1);
 const c1=Create(x);const v_c1=ConstI8(c1);
 const m2=Create(x);const v_m2=TakeU8(m2);
 const c2=Create(x);const v_c2=ConstU8(c2);
 const m3=Create(x);const v_m3=TakeI16(m3);
 const c3=Create(x);const v_c3=ConstI16(c3);
 const m4=Create(x);const v_m4=TakeU16(m4);
 const c4=Create(x);const v_c4=ConstU16(c4);
 const m5=Create(x);const v_m5=TakeI32(m5);
 const c5=Create(x);const v_c5=ConstI32(c5);
 const m6=Create(x);const v_m6=TakeU32(m6);
 const c6=Create(x);const v_c6=ConstU32(c6);
 const m7=Create(x);const v_m7=TakeI64(m7);
 const c7=Create(x);const v_c7=ConstI64(c7);
 const m8=Create(x);const v_m8=TakeU64(m8);
 const c8=Create(x);const v_c8=ConstU64(c8);
 const m9=Create(x);const v_m9=TakeF32(m9);
 const c9=Create(x);const v_c9=ConstF32(c9);
 const m10=Create(x);const v_m10=TakeF64(m10);
 const c10=Create(x);const v_c10=ConstF64(c10);
 const m11=Create(x);const v_m11=TakeMODE(m11);
 const c11=Create(x);const v_c11=ConstMODE(c11);
 let value=Create(x);ViewSelf(value);ConstViewSelf(value);
 const saved=Change(value);Add(value,y);const after=Snapshot(value);
 const first=Create(x);FinishSelf(first);const second=Create(x);ConstFinishSelf(second);
 return {words:[v_m0?uint64(1):uint64(0),v_c0?uint64(1):uint64(0),uint64(int64(v_m1)),uint64(int64(v_c1)),uint64(v_m2),uint64(v_c2),uint64(int64(v_m3)),uint64(int64(v_c3)),uint64(v_m4),uint64(v_c4),uint64(int64(v_m5)),uint64(int64(v_c5)),uint64(v_m6),uint64(v_c6),uint64(int64(v_m7)),uint64(int64(v_c7)),uint64(v_m8),uint64(v_c8),uint64(enumValue(v_m11)),uint64(enumValue(v_c11)),saved,after],narrow:[v_m9,v_c9],wide:[v_m10,v_c10]};
}
function Evaluate(x:uint64,y:uint64):{words:[22]uint64,narrow:[2]float32,wide:[2]float64,state:[3]uint64}{Reset();const r=Work(x,y);return {...r,state:[Live(),Created(),Released()]};}
function result():int64{return 42;}
`

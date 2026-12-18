package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"path/filepath"
	"testing"
)

const nativeReferenceDirectory = "../../examples/native-reference-results"

func nativeReferencePlan(t *testing.T) cppbindings.DiscoveryPlan {
	t.Helper()
	h, err := os.ReadFile(nativeReferenceDirectory + "/number.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(t.TempDir(), "header.cpp")
	if err = os.WriteFile(unit, bytes.Replace(h, []byte("#pragma once\n"), nil, 1), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	b, err := os.ReadFile(nativeReferenceDirectory + "/selections.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func nativeReferenceCatalog(t *testing.T) string {
	t.Helper()
	p := nativeReferencePlan(t)
	opts := cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeReferenceDirectory}}
	b, err := cppbindings.Discover(context.Background(), p, opts)
	if err != nil {
		t.Fatal(err)
	}
	again, err := cppbindings.Discover(context.Background(), p, opts)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("nondeterministic reference catalog", err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

const nativeReferenceSource = `
import cpp {Create,ReadBool,ReadI8,ReadU8,ReadI16,ReadU16,ReadI32,ReadU32,ReadI64,Read,ReadF32,ReadF64,ReadMode,Add,Inspect,Bump,Finish,FinishMut,Touch,InspectR,Reset,Live,Created,Released} from "references";
type Number=CppObject<"number.hpp","native_ref_results::Number">;
function Observe(n:Number):uint64{return Read(n);}
function Mutate(n:Number,y:uint64):void{Add(n,y);}
function Work(x:uint64,y:uint64):{words:[14]uint64,narrow:float32,wide:float64}{
 let a=Create(x);Inspect(a);
 const first:[9]uint64=[ReadBool(a)?uint64(1):uint64(0),uint64(int64(ReadI8(a))),uint64(ReadU8(a)),uint64(int64(ReadI16(a))),uint64(ReadU16(a)),uint64(int64(ReadI32(a))),uint64(ReadU32(a)),uint64(ReadI64(a)),Observe(a)];
 const narrow=ReadF32(a);const wide=ReadF64(a);const mode=uint64(enumValue(ReadMode(a)));
 Mutate(a,y);let saved=Bump(a);saved+=3;Add(a,uint64(1));const after=Read(a);
 const r=Create(x+1);const finished=Finish(r);
 const s=Create(x+2);const changed=FinishMut(s);
 const t=Create(x+3);Touch(t);const u=Create(x+4);InspectR(u);
 return {words:[...first,saved,after,finished,changed,mode],narrow:narrow,wide:wide};
}
function Evaluate(x:uint64,y:uint64):{words:[14]uint64,narrow:float32,wide:float64,state:[3]uint64}{Reset();const result=Work(x,y);return {...result,state:[Live(),Created(),Released()]};}
function result():int64{let value=Create(uint64(40));Add(value,uint64(2));const saved=Read(value);const copied=Finish(value);assert(saved==copied);return int64(copied);}
`

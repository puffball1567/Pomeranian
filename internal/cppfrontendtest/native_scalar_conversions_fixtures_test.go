package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"path/filepath"
	"testing"
)

const scalarConversionDirectory = "../../examples/native-scalar-conversions"

func scalarConversionPlan(t *testing.T) cppbindings.DiscoveryPlan {
	t.Helper()
	h, err := os.ReadFile(scalarConversionDirectory + "/number.hpp")
	if err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(t.TempDir(), "header.cpp")
	if err = os.WriteFile(unit, bytes.Replace(h, []byte("#pragma once\n"), nil, 1), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	b, err := os.ReadFile(scalarConversionDirectory + "/selections.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func scalarConversionCatalog(t *testing.T) string {
	t.Helper()
	p := scalarConversionPlan(t)
	b, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{scalarConversionDirectory}})
	if err != nil {
		t.Fatal(err)
	}
	again, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{scalarConversionDirectory}})
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("nondeterministic conversion catalog", err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

const scalarConversionSource = `
import cpp {Create,ToBool,ToI8,ToU8,ToI16,ToU16,ToI32,ToU32,ToI64,ToU64,ToF32,ToF64,Change,Finish,FinishConst,Reset,Live,Created,Released} from "conversions";
type Number=CppObject<"number.hpp","scalar_conversions::Number">;
function Observe(n:Number):uint64{return ToU64(n);}
function Mutate(n:Number):uint64{return Change(n);}
function Work(x:uint64):{words:[12]uint64,narrow:float32,wide:float64}{
 let a=Create(x);
 const words:[9]uint64=[ToBool(a)?uint64(1):uint64(0),uint64(int64(ToI8(a))),uint64(ToU8(a)),uint64(int64(ToI16(a))),uint64(ToU16(a)),uint64(int64(ToI32(a))),uint64(ToU32(a)),uint64(ToI64(a)),Observe(a)];
 const narrow=ToF32(a);const wide=ToF64(a);const changed=Mutate(a);
 const r=Create(x+1);const c=Create(x+2);
 const last=Finish(r);const constant=FinishConst(c);
 return {words:[...words,changed,last,constant],narrow:narrow,wide:wide};
}
function Evaluate(x:uint64):{words:[12]uint64,narrow:float32,wide:float64,state:[3]uint64}{
 Reset();const result=Work(x);return {...result,state:[Live(),Created(),Released()]};
}
function result():int64{const value=Create(uint64(42));return int64(ToU64(value));}
`

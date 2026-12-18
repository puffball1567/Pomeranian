package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"path/filepath"
	"testing"
)

const nativeFreeOperatorDirectory = "../../examples/native-free-operators"

func nativeFreeOperatorCatalog(t *testing.T) string {
	t.Helper()
	h, err := os.ReadFile(nativeFreeOperatorDirectory + "/number.hpp")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	unit := filepath.Join(d, "header.cpp")
	if err = os.WriteFile(unit, bytes.Replace(h, []byte("#pragma once\n"), nil, 1), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	b, err := os.ReadFile(nativeFreeOperatorDirectory + "/selections.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	for i, s := range []string{"reset", "live_count", "created_count", "released_count", "move_count", "tick_count"} {
		p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: []string{"Reset", "Live", "Created", "Released", "Moves", "Ticks"}[i], Symbol: "free_ops::" + s, TrustReason: "Reviewed scalar lifetime/event counters; reset only when no resources are live."})
	}
	p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: "Tick", Symbol: "free_ops::tick", TrustReason: "Reviewed synchronous scalar event recorder."})
	b, err = cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeFreeOperatorDirectory}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

const nativeFreeOperatorPrefix = `import cpp {Create,Read,Add,AddScalar,LeftAdd,Negate,Equal,Zero,AddAssign,TakeXor,Relay,Either,Less,Reset,Live,Created,Released,Moves,Tick,Ticks} from "operators";
type Number=CppObject<"number.hpp","free_ops::Number">;
function Inspect(n:Number):uint64{return Read(n);}
function Modify(n:Number):void{AddAssign(n,uint64(3));}
function Consume(n:Number):uint64{return Read(Relay(n));}
`
const nativeFreeOperatorWork = `
function Work(x:uint64,y:uint64):[12]uint64{
 let a=Create(x);const b=Create(y);const sum=Add(a,b);const left=LeftAdd(uint64(7),a);const neg=Negate(a);
 const v0=Inspect(sum);const v1=AddScalar(a,uint64(9));const v2=Inspect(left);const v3=Inspect(neg);
 const v4=Equal(a,b)?uint64(1):uint64(0);const v5=Zero(a)?uint64(1):uint64(0);const v6=Less(a,b)?uint64(1):uint64(0);
 Modify(a);const v7=Inspect(a);const c=Create(x^uint64(11400714819323198485));const d=Create(y+uint64(11));
 const taken=TakeXor(c,d);const relay=Relay(taken);const v8=Inspect(relay);const v9=Inspect(b);
 const v10=Either(a,Tick(y))?uint64(1):uint64(0);const v11=Equal(b,b)?uint64(1):uint64(0);
 return [v0,v1,v2,v3,v4,v5,v6,v7,v8,v9,v10,v11];
}
function Evaluate(x:uint64,y:uint64):{values:[12]uint64,state:[5]uint64}{Reset();const values=Work(x,y);return {values:values,state:[Live(),Created(),Released(),Moves(),Ticks()]};}
function result():int64{return 42;}
`

func handwrittenNativeFreeOperators(x, y uint64) []uint64 {
	truth := func(b bool) uint64 {
		if b {
			return 1
		}
		return 0
	}
	return []uint64{x + y, x + 9, 7 + x, 0 - x, truth(x&255 == y&255), truth(x == 0), truth(x < y), x + 3, (x ^ classOperatorMix) ^ (y + 11), y, truth(x+3 != 0 || y != 0), 1, 0, 8, 8, 3, 1}
}

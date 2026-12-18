package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

const nativeOperatorDirectory = "../../examples/native-operators"

func nativeOperatorCatalog(t *testing.T) string {
	t.Helper()
	h, err := os.ReadFile(nativeOperatorDirectory + "/number.hpp")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	unit := filepath.Join(d, "header.cpp")
	if err = os.WriteFile(unit, bytes.Replace(h, []byte("#pragma once\n"), nil, 1), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	b, err := os.ReadFile(nativeOperatorDirectory + "/selections.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	for i, s := range []string{"reset", "live_count", "created_count", "released_count", "move_count"} {
		p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: []string{"Reset", "Live", "Created", "Released", "Moves"}[i], Symbol: "native_operators::" + s, TrustReason: "Reviewed scalar lifetime counters; reset only with no live resources."})
	}
	b, err = cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeOperatorDirectory}})
	if err != nil {
		t.Fatal(err)
	}
	// Concrete operator templates use the existing explicit specialization catalog.
	var doc struct {
		Version   int `json:"version"`
		Libraries []struct {
			Name      string `json:"name"`
			Functions []any  `json:"functions"`
		} `json:"libraries"`
	}
	if err = json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	owner := kir.NativeObjectType("number.hpp", "native_operators::Number")
	doc.Libraries[0].Functions = append(doc.Libraries[0].Functions, map[string]any{"name": "TemplateCall", "parameters": []kir.Value{{Name: "self", Type: owner}, {Name: "a", Type: kir.TypeU64}, {Name: "b", Type: kir.TypeU64}}, "result": kir.TypeU64, "contract": kir.ForeignCPP{Header: "number.hpp", Symbol: "operator()", ObjectOperation: "const-method", ReceiverQualifier: "&", Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed nonescaping scalar operator specialization.", TemplateArguments: []kir.Type{kir.TypeU64}}})
	b, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

const nativeOperatorPrefix = `import cpp {Create,Read,Add,AddScalar,Negate,Equal,Valid,Call,Index,AddAssign,PreIncrement,PostIncrement,Complement,TemplateCall,Reset,Live,Created,Released,Moves} from "operators";
type Number=CppObject<"number.hpp","native_operators::Number">;
function Observe(n:Number):uint64{return Read(n);}
function Mutate(n:Number):void{PreIncrement(n);AddAssign(n,uint64(3));}
function Finish(n:Number):uint64{return Complement(n);}
`
const nativeOperatorWork = `
function Work(x:uint64,y:uint64):[11]uint64{
 let a=Create(x);const b=Create(y);const sum=Add(a,b);const neg=Negate(a);
 const v0=Observe(sum);const v1=AddScalar(a,uint64(7));const v2=Observe(neg);
 const v3=Call(a,uint64(9));const v4=Index(a,uint64(2));
 const v5=Equal(a,b)?uint64(1):uint64(0);const v6=Valid(a)?uint64(1):uint64(0);
 const v7=PostIncrement(a,int32(0));Mutate(a);const v8=Observe(a);const v9=Finish(sum);
 const v10=TemplateCall(a,uint64(10),uint64(11));
 return [v0,v1,v2,v3,v4,v5,v6,v7,v8,v9,v10];
}
function Evaluate(x:uint64,y:uint64):{values:[11]uint64,state:[4]uint64}{Reset();const values=Work(x,y);return {values:values,state:[Live(),Created(),Released(),Moves()]};}
function result():int64{const a=Create(uint64(20));const b=Create(uint64(22));return int64(Read(Add(a,b)));}
`

func handwrittenNativeOperators(x, y uint64) []uint64 {
	equal, valid := uint64(0), uint64(0)
	if x == y {
		equal = 1
	}
	if x != 0 {
		valid = 1
	}
	a := x
	before := a
	a++
	a++
	a += 3
	return []uint64{x + y, x + 7, 0 - x, x + 9, x ^ (2 * 17), equal, valid, before, a, ^(x + y), a + 21, 0, 4, 4}
}

package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const classDiscoverySource = `import cpp {Create,CreateFlag,Has,Read,MutableRead,Add,AddFlag,Marker,Reset,Live,Created,Released} from "objects";
type Counter=CppObject<"discovered_counter.hpp","discovered_objects::Counter">;
function Relay(c:Counter,n:uint64):Counter{Add(c,n);return c;}
function Values(x:uint64,y:uint64):[12]uint64{
 let a=Create(x);if(!Has(a)){return [0,0,0,0,0,0,0,0,0,0,0,0];}
 const first=Read(a);Add(a,y);const updated=Read(a);const mutable=MutableRead(a);
 let b=Relay(a,1);a=Create(x^y);const retained=Read(b);
 b=CreateFlag((x&1)!=0);AddFlag(b,(y&1)!=0);const flagValue=Read(b);
 {const scratch=Create(x+1);Read(scratch);}
 Create(y);
 return [first,updated,mutable,retained,Read(a),flagValue,Marker(),Live(),Created(),Released(),Has(a)?1:0,Has(b)?1:0];
}
function Evaluate(x:uint64,y:uint64):[16]uint64{
 if(!Reset()){return [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0];}
 const values=Values(x,y);
 return [...values,Live(),Created(),Released(),Created()==Released()?1:0];
}
function result():int64{return int64(Evaluate(20,21)[1])+1;}`

func classDiscoveryPlan() cppbindings.DiscoveryPlan {
	p := cppbindings.DiscoveryPlan{Version: 1, Library: "objects", Header: "discovered_counter.hpp"}
	for _, v := range []struct {
		name, symbol string
		borrow       bool
		sig          *cppbindings.DiscoverySignature
	}{
		{"Create", "Counter::Counter", true, &cppbindings.DiscoverySignature{Parameters: []kir.Type{kir.TypeU64}, Result: kir.TypeVoid}},
		{"CreateFlag", "Counter::Counter", true, &cppbindings.DiscoverySignature{Parameters: []kir.Type{kir.TypeBool}, Result: kir.TypeVoid}},
		{"Has", "Counter::has", true, nil},
		{"Read", "Counter::read", true, &cppbindings.DiscoverySignature{Result: kir.TypeU64, Receiver: "const"}},
		{"MutableRead", "Counter::read", true, &cppbindings.DiscoverySignature{Result: kir.TypeU64, Receiver: "mutable"}},
		{"Add", "Counter::add", true, &cppbindings.DiscoverySignature{Parameters: []kir.Type{kir.TypeU64}, Result: kir.TypeVoid}},
		{"AddFlag", "Counter::add", true, &cppbindings.DiscoverySignature{Parameters: []kir.Type{kir.TypeBool}, Result: kir.TypeVoid}},
		{"Marker", "Counter::marker", false, nil}, {"Reset", "reset", false, nil}, {"Live", "live_count", false, nil}, {"Created", "created_count", false, nil}, {"Released", "released_count", false, nil},
	} {
		p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: v.name, Symbol: "discovered_objects::" + v.symbol, NoEscape: v.borrow, Signature: v.sig, TrustReason: "Reviewed move-only counter uses checked nothrow storage, synchronous methods and no retained argument references."})
	}
	return p
}

func classDiscoveryCatalog(t *testing.T) string {
	t.Helper()
	checkClassDiscoveryKoichiro(t)
	p := classDiscoveryPlan()
	b, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{"testdata"}})
	if err != nil {
		t.Fatal(err)
	}
	again, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{"testdata"}})
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("unstable class catalog", err)
	}
	c, err := cppbindings.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	f, err := c.Resolve([]cppbindings.Import{{Library: p.Library, Names: []cppbindings.Selection{{Name: "Read"}, {Name: "MutableRead"}, {Name: "Create"}}}}, nil)
	if err != nil || f[0].Parameters[0].Ownership != kir.OwnershipBorrow || f[1].Parameters[0].Ownership != kir.OwnershipBorrowMut {
		t.Fatal("lost receiver ownership", err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkClassDiscoveryKoichiro(t *testing.T) {
	t.Helper()
	b, err := os.ReadFile("testdata/discovered_counter.hpp")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "counter.cpp")
	if err = os.WriteFile(path, []byte(strings.ReplaceAll(string(b), "#pragma once\n", "")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, path)
}

func classDiscoveryPlanJSON(t *testing.T) []byte {
	t.Helper()
	b, err := json.Marshal(classDiscoveryPlan())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

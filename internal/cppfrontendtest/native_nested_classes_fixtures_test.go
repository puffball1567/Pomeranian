package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const nativeNestedDirectory = "../../examples/native-nested-classes"

func nativeNestedCatalog(t *testing.T) string {
	t.Helper()
	header, err := os.ReadFile(nativeNestedDirectory + "/vault.hpp")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	unit := filepath.Join(d, "header.cpp")
	if err := os.WriteFile(unit, bytes.Replace(header, []byte("#pragma once\n"), nil, 1), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	raw, err := os.ReadFile(nativeNestedDirectory + "/selections.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for i, s := range []string{"reset", "live_count", "created_count", "released_count", "move_count"} {
		p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: []string{"Reset", "Live", "Created", "Released", "Moves"}[i], Symbol: "native_vault::" + s, TrustReason: "Reviewed scalar resource counters; reset is called only without live resources."})
	}
	raw, err = json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	plan := filepath.Join(d, "selections.json")
	if err := os.WriteFile(plan, raw, 0600); err != nil {
		t.Fatal(err)
	}
	var out, diagnostic bytes.Buffer
	if err := bindingcli.Run(context.Background(), []string{"-plan", plan, "-I", nativeNestedDirectory}, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	// Public alias selection and canonical selection must produce the same
	// ownership/type declarations, not an additional runtime adapter layer.
	for i := range p.Functions {
		s := &p.Functions[i]
		if strings.HasPrefix(s.Symbol, "vault_api::Item::") || strings.HasPrefix(s.Symbol, "vault_alias::Legacy::") {
			leaf := s.Symbol[strings.LastIndex(s.Symbol, "::")+2:]
			if strings.HasSuffix(s.Symbol, "::Item") {
				leaf = "Entry"
			}
			if s.Kind == "enum-member" {
				leaf = "State::" + leaf
			}
			s.Symbol = "native_vault::Vault::Entry::" + leaf
		} else if s.Name == "Set" {
			s.Symbol = "native_vault::Vault::Entry::set"
		} else if s.Name == "Token" {
			s.Symbol = "native_vault::Vault::Entry::Token::Token"
		} else if s.Name == "ReadToken" {
			s.Symbol = "native_vault::Vault::Entry::Token::read"
		}
	}
	canonical, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeNestedDirectory}})
	if err != nil || !bytes.Equal(out.Bytes(), canonical) {
		t.Fatal("alias and canonical catalogs differ", err)
	}
	path := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(path, out.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

const nativeNestedSource = `import cpp {Create,Read,Set,Make,Clone,Take,Same,Token,ReadToken,Ready,Reset,Live,Created,Released,Moves} from "vault";
type Entry=CppObject<"vault.hpp","native_vault::Vault::Entry">;
function Observe(entry:Entry):uint64{return Read(entry);}
function Forward(entry:Entry):uint64{return Take(entry);}
function Work(seed:uint64):{values:[9]uint64,identity:[2]boolean}{
 let a=Create(seed);const initial=Observe(a);
 Set(a,seed^uint64(11400714819323198485));const b=Make(seed+uint64(1));const c=Clone(a);
 const before=Read(a);const made=Read(b);const copied=Read(c);const identity=[Same(a,a),Same(a,c)];
 Set(a,seed+uint64(2));const token=Token(seed^uint64(3735928559));
 return {values:[initial,before,made,copied,Read(a),Read(c),Forward(b),ReadToken(token),uint64(enumValue(Ready()))],identity:identity};
}
function Evaluate(seed:uint64):{values:[9]uint64,identity:[2]boolean,state:[4]uint64}{Reset();const r=Work(seed);return {values:r.values,identity:r.identity,state:[Live(),Created(),Released(),Moves()]};}
function result():int64{return 42;}`

func handwrittenNativeNested(seed uint64) []uint64 {
	type entry struct{ value uint64 }
	a := &entry{seed}
	initial := a.value
	a.value = seed ^ uint64(11400714819323198485)
	b := &entry{seed + 1}
	c := &entry{a.value}
	before, made, copied := a.value, b.value, c.value
	same, distinct := uint64(0), uint64(0)
	if a == a {
		same = 1
	}
	if a == c {
		distinct = 1
	}
	a.value = seed + 2
	return []uint64{initial, before, made, copied, a.value, c.value, b.value, seed ^ uint64(3735928559), 7, same, distinct, 0, 3, 3}
}

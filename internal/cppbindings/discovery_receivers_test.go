package cppbindings

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const discoveryReceiverFixture = `#pragma once
#include <cstdint>
namespace receivers {
struct Owner {
 explicit Owner(std::int64_t) noexcept {}
 std::int64_t select() & noexcept {return 1;}
 std::int64_t select() const & noexcept {return 2;}
 std::int64_t select() && noexcept {return 3;}
 std::int64_t select() const && noexcept {return 4;}
 std::int64_t volatile_call() volatile & noexcept {return 5;}
 std::int64_t throwing() & {return 6;}
};
inline std::int64_t free() noexcept{return 7;}
}
`

func TestDiscoveryReceiverQualifiers(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "api.hpp"), []byte(discoveryReceiverFixture), 0600); err != nil {
		t.Fatal(err)
	}
	p := DiscoveryPlan{Version: 1, Library: "receivers", Header: "api.hpp"}
	for _, q := range []string{"&", "&&"} {
		for _, receiver := range []string{"mutable", "const"} {
			p.Functions = append(p.Functions, DiscoverySelection{Name: "Selected" + string(rune('A'+len(p.Functions))), Symbol: "receivers::Owner::select", NoEscape: true, TrustReason: "Reviewed synchronous scalar method without retention.", Signature: &DiscoverySignature{Result: kir.TypeI64, Receiver: receiver, ReceiverQualifier: q}})
		}
	}
	b, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	var selections []Selection
	for _, s := range p.Functions {
		selections = append(selections, Selection{Name: s.Name})
	}
	fs, err := c.Resolve([]Import{{Library: p.Library, Names: selections}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range fs {
		s := p.Functions[i].Signature
		want := kir.OwnershipBorrowMut
		if s.Receiver == "const" {
			want = kir.OwnershipBorrow
		}
		if s.ReceiverQualifier == "&&" {
			want = kir.OwnershipConsume
		}
		if f.ForeignCPP.ReceiverQualifier != s.ReceiverQualifier || f.Parameters[0].Ownership != want {
			t.Fatal("receiver discovery", i, f)
		}
	}
	prelude, err := c.Prelude()
	if err != nil || !strings.Contains(string(prelude), "receiverQualifier") {
		t.Fatal("prelude qualifier", err)
	}
	for _, s := range []DiscoverySelection{
		{Name: "Invalid", Symbol: "receivers::Owner::select", NoEscape: true, Signature: &DiscoverySignature{Result: kir.TypeI64, Receiver: "const"}},
		{Name: "Invalid", Symbol: "receivers::Owner::volatile_call", NoEscape: true},
		{Name: "Invalid", Symbol: "receivers::Owner::throwing", NoEscape: true},
		{Name: "Invalid", Symbol: "receivers::free", Signature: &DiscoverySignature{Result: kir.TypeI64, ReceiverQualifier: "&"}},
		{Name: "Invalid", Symbol: "receivers::Owner::Owner", NoEscape: true, Signature: &DiscoverySignature{Parameters: []kir.Type{kir.TypeI64}, Result: kir.TypeVoid, ReceiverQualifier: "&&"}},
	} {
		s.TrustReason = "Explicit invalid qualifier selection."
		q := p
		q.Functions = []DiscoverySelection{s}
		if data, err := Discover(context.Background(), q, DiscoveryOptions{IncludeDirs: []string{d}}); err == nil || len(data) != 0 {
			t.Fatal("invalid selection", s)
		}
	}
	for _, q := range []string{"lvalue", "const &", "& noexcept"} {
		p.Functions[0].Signature.ReceiverQualifier = q
		if err := validateDiscoveryPlan(p); err == nil {
			t.Fatal("invalid qualifier", q)
		}
	}
}

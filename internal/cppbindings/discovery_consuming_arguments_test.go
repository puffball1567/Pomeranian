package cppbindings

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

const discoveryConsumingFixture = `#pragma once
#include <cstdint>
#include <memory>
namespace model {
// @raii
class Parcel {
 std::unique_ptr<std::uint64_t> value;
public:
 explicit Parcel(std::uint64_t x) noexcept:value(std::make_unique<std::uint64_t>(x)){}
 Parcel(const Parcel&)=delete;Parcel& operator=(const Parcel&)=delete;
 Parcel(Parcel&&) noexcept=default;Parcel& operator=(Parcel&&) noexcept=default;
 std::uint64_t read() const & noexcept{return *value;}
};
using Rvalue=Parcel&&;
using ConstRvalue=const Parcel&&;
using Constant=const Parcel;
class Receiver {
public:
 explicit Receiver(Parcel) noexcept{}
 std::uint64_t accept(Parcel&& p) const & noexcept{return p.read();}
 std::uint64_t observe(const Parcel&& p) const & noexcept{return p.read();}
};
}
namespace api {
inline std::uint64_t value(model::Parcel p) noexcept{return p.read();}
inline std::uint64_t rvalue(model::Rvalue p) noexcept{return p.read();}
inline std::uint64_t const_rvalue(model::ConstRvalue p) noexcept{return p.read();}
inline std::uint64_t alias_const(model::Constant&& p) noexcept{return p.read();}
}
`

func TestDiscoveryConsumingArguments(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "api.hpp"), []byte(discoveryConsumingFixture), 0600); err != nil {
		t.Fatal(err)
	}
	p := DiscoveryPlan{Version: 1, Library: "consume", Header: "api.hpp"}
	symbols := []string{"api::value", "api::rvalue", "api::const_rvalue", "api::alias_const", "model::Receiver::Receiver", "model::Receiver::accept", "model::Receiver::observe"}
	for i, s := range symbols {
		p.Functions = append(p.Functions, DiscoverySelection{Name: "Selected" + string(rune('A'+i)), Symbol: s, NoEscape: true, TrustReason: "Reviewed owned arguments and synchronous rvalue references without retention."})
	}
	b, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	var names []Selection
	for _, s := range p.Functions {
		names = append(names, Selection{Name: s.Name})
	}
	fs, err := c.Resolve([]Import{{Library: p.Library, Names: names}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range fs {
		j := 0
		if i >= 5 {
			j = 1
		}
		want := []string{"value", "rvalue-ref", "const-rvalue-ref", "const-rvalue-ref", "value", "rvalue-ref", "const-rvalue-ref"}[i]
		if f.ForeignCPP.ParameterPassing[j] != want || f.Parameters[j].Ownership != kir.OwnershipConsume {
			t.Fatal("consuming discovery", i, f)
		}
	}
	q := p
	q.Functions = append([]DiscoverySelection{}, p.Functions[:1]...)
	q.Functions[0].NoEscape = false
	if data, err := Discover(context.Background(), q, DiscoveryOptions{IncludeDirs: []string{d}}); err == nil || len(data) != 0 {
		t.Fatal("missing noEscape accepted")
	}
}

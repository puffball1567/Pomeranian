package cppbindings

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

const discoveryObjectArgumentFixture = `#pragma once
#include <cstdint>
namespace model {
class Holder {
 std::uint64_t value;
public:
 explicit Holder(std::uint64_t x) noexcept:value(x){}
 Holder(const Holder&)=delete;Holder& operator=(const Holder&)=delete;
 Holder(Holder&&) noexcept=default;Holder& operator=(Holder&&) noexcept=default;
 std::uint64_t read() const & noexcept{return value;}
 void copy(const Holder& other) & noexcept{value=other.value;}
 void assign(Holder& other) const & noexcept{other.value=value;}
 Holder clone(const Holder& other) const & noexcept{return Holder(other.value);}
};
using ReadOnly=const Holder&;
using Mutable=Holder&;
using Constant=const Holder;
class Mirror {public:explicit Mirror(ReadOnly) noexcept{};};
}
namespace api {
inline std::uint64_t read(model::ReadOnly x) noexcept{return x.read();}
inline void copy(model::Mutable target,model::ReadOnly source) noexcept{target.copy(source);}
inline bool equal(model::Constant& x,const model::Holder& y) noexcept{return &x==&y;}
inline model::Holder clone(const model::Holder& x) noexcept{return model::Holder(x.read());}
inline void value(model::Holder) noexcept{}
inline void rvalue(model::Holder&&) noexcept{}
inline void volatile_ref(volatile model::Holder&) noexcept{}
inline void scalar_ref(std::uint64_t&) noexcept{}
}
`

func TestDiscoveryObjectArguments(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "api.hpp"), []byte(discoveryObjectArgumentFixture), 0600); err != nil {
		t.Fatal(err)
	}
	p := DiscoveryPlan{Version: 1, Library: "args", Header: "api.hpp"}
	symbols := []string{"api::read", "api::copy", "api::equal", "api::clone", "model::Holder::copy", "model::Holder::assign", "model::Holder::clone", "model::Mirror::Mirror", "api::value", "api::rvalue"}
	for i, s := range symbols {
		p.Functions = append(p.Functions, DiscoverySelection{Name: "Selected" + string(rune('A'+i)), Symbol: s, NoEscape: true, TrustReason: "Reviewed synchronous native references without retention."})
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
	owner := kir.NativeObjectType("api.hpp", "model::Holder")
	for i, f := range fs {
		start := 0
		if i >= 4 && i <= 6 {
			start = 1
		}
		for k := start; k < len(f.Parameters); k++ {
			q := f.Parameters[k]
			if q.Type != owner {
				t.Fatal("native reference identity", i, q)
			}
			want, _ := kir.NativeObjectArgumentOwnership(f.ForeignCPP.ParameterPassing[k])
			if q.Ownership != want {
				t.Fatal("native reference ownership", i, q)
			}
		}
	}
	if fs[0].ForeignCPP.ObjectOperation != "function" || fs[3].ForeignCPP.ObjectOperation != "factory" || fs[7].ForeignCPP.ObjectOperation != "constructor" {
		t.Fatal("native operation role", fs)
	}
	for _, symbol := range []string{"api::volatile_ref", "api::scalar_ref"} {
		q := p
		q.Functions = []DiscoverySelection{{Name: "Invalid", Symbol: symbol, NoEscape: true, TrustReason: "Explicit unsupported argument check."}}
		if data, err := Discover(context.Background(), q, DiscoveryOptions{IncludeDirs: []string{d}}); err == nil || len(data) != 0 {
			t.Fatal("invalid reference profile", symbol)
		}
	}
	q := p
	q.Functions = q.Functions[:1]
	q.Functions[0].NoEscape = false
	if data, err := Discover(context.Background(), q, DiscoveryOptions{IncludeDirs: []string{d}}); err == nil || len(data) != 0 {
		t.Fatal("missing noEscape accepted")
	}
}

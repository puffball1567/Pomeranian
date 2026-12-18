package cppbindings

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

const discoveryOwnerResultFixture = `#pragma once
#include <cstdint>
namespace model {
class Packet {
 std::uint64_t value;
public:
 explicit Packet(std::uint64_t x) noexcept:value(x){}
 Packet(const Packet&)=delete;Packet& operator=(const Packet&)=delete;
 Packet(Packet&&) noexcept=default;Packet& operator=(Packet&&) noexcept=default;
 Packet clone() const & noexcept{return Packet(value);}
 static Packet make(std::uint64_t x) noexcept{return Packet(x);}
 std::uint64_t read() const & noexcept{return value;}
 const Packet& reference() const & noexcept{return *this;}
 Packet* pointer() & noexcept{return this;}
};
using Local=Packet;
inline Local local(std::uint64_t x) noexcept{return Packet(x);}
}
namespace aliases {using Public=model::Packet;}
namespace api {
inline aliases::Public make(std::uint64_t x) noexcept{return model::Packet(x);}
inline const model::Packet qualified(std::uint64_t x) noexcept{return model::Packet(x);}
inline model::Packet throwing(std::uint64_t x){return model::Packet(x);}
inline std::uint64_t accepts(model::Packet) noexcept{return 1;}
}
`

func TestDiscoveryOwnerResults(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "api.hpp"), []byte(discoveryOwnerResultFixture), 0600); err != nil {
		t.Fatal(err)
	}
	owner := kir.NativeObjectType("api.hpp", "model::Packet")
	for _, symbols := range [][]string{{"api::make"}, {"model::local", "model::Packet::clone", "model::Packet::make", "model::Packet::read"}} {
		p := DiscoveryPlan{Version: 1, Library: "results", Header: "api.hpp"}
		for i, s := range symbols {
			p.Functions = append(p.Functions, DiscoverySelection{Name: []string{"First", "Second", "Third", "Fourth"}[i], Symbol: s, NoEscape: true, TrustReason: "Reviewed scalar inputs and independent automatic native results; no retention."})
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
			if symbols[i] == "model::Packet::read" {
				continue
			}
			if f.Result != owner {
				t.Fatal("native result identity", symbols[i], f.Result)
			}
			if len(symbols) == 1 || i == 0 || i == 2 {
				if f.ForeignCPP.ObjectOperation != "factory" {
					t.Fatal("missing factory", f)
				}
			} else if f.Parameters[0].Ownership != kir.OwnershipBorrow || f.ForeignCPP.ReceiverQualifier != "&" {
				t.Fatal("owner-result receiver", f)
			}
		}
	}
	for _, symbol := range []string{"api::qualified", "api::throwing", "model::Packet::reference", "model::Packet::pointer"} {
		p := DiscoveryPlan{Version: 1, Library: "results", Header: "api.hpp", Functions: []DiscoverySelection{{Name: "Invalid", Symbol: symbol, NoEscape: true, TrustReason: "Explicit unsupported result/signature selection."}}}
		if data, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}}); err == nil || len(data) != 0 {
			t.Fatal("unsupported native result", symbol)
		}
	}
	p := DiscoveryPlan{Version: 1, Library: "results", Header: "api.hpp", Functions: []DiscoverySelection{{Name: "Invalid", Symbol: "api::make", TrustReason: "Missing non-retention promise."}}}
	if data, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}}); err == nil || len(data) != 0 {
		t.Fatal("factory without noEscape")
	}
}

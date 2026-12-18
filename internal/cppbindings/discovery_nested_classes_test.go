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

const discoveryNestedFixture = `#pragma once
#include <cstdint>
namespace implementation {
struct Vault {
private:
 class Hidden {public:explicit Hidden(std::uint64_t) noexcept{};std::uint64_t read() const noexcept{return 0;}};
public:
 class Entry {
  using Number=std::uint64_t;
  Number value;
 public:
  explicit Entry(Number x) noexcept:value(x){}
  Entry(const Entry&)=delete;Entry& operator=(const Entry&)=delete;
  Entry(Entry&&) noexcept=default;Entry& operator=(Entry&&) noexcept=default;
  ~Entry() noexcept=default;
  Number read() const & noexcept{return value;}
  void set(Number x) & noexcept{value=x;}
  static Entry make(Number x) noexcept{return Entry(x);}
  static Number take(Entry x) noexcept{return x.value;}
  enum class State:std::uint8_t {Ready=7};
  struct Token {explicit Token(std::uint64_t x) noexcept:value(x){};std::uint64_t value;std::uint64_t read() const noexcept{return value;}};
 private: void hidden() noexcept{}
 };
 using Public=Entry;
 using Exposed=Hidden;
private:
 using Secret=Entry;
 class Locked {public:struct Open {explicit Open(std::uint64_t) noexcept{};std::uint64_t read() const noexcept{return 0;}};};
protected: struct Guarded {explicit Guarded(std::uint64_t) noexcept{};};
};
}
namespace facade {struct Entry {};using Item=::implementation::Vault::Entry;typedef Item Legacy;}
namespace exported {using Kit=::implementation::Vault;using Item=::facade::Legacy;using Token=Kit::Entry::Token;using HiddenView=::implementation::Vault::Exposed;}
`

func nestedDiscoverySelection(name, symbol string) DiscoverySelection {
	return DiscoverySelection{Name: name, Symbol: symbol, NoEscape: true, TrustReason: "Reviewed synchronous nonthrowing native value and ownership operations."}
}
func TestDiscoveryNestedClassesAndAliases(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "nested.hpp"), []byte(discoveryNestedFixture), 0600); err != nil {
		t.Fatal(err)
	}
	p := DiscoveryPlan{Version: 1, Library: "nested", Header: "nested.hpp", Functions: []DiscoverySelection{
		nestedDiscoverySelection("Create", "exported::Item::Item"),
		nestedDiscoverySelection("CanonicalCreate", "exported::Item::Entry"),
		nestedDiscoverySelection("Read", "exported::Item::read"),
		nestedDiscoverySelection("Set", "exported::Kit::Public::set"),
		nestedDiscoverySelection("Make", "exported::Item::make"),
		nestedDiscoverySelection("Take", "facade::Legacy::take"),
		nestedDiscoverySelection("Token", "exported::Token::Token"),
		nestedDiscoverySelection("ReadToken", "exported::Kit::Entry::Token::read"),
		{Kind: "enum-member", Name: "Ready", Symbol: "exported::Item::State::Ready", TrustReason: "Reviewed nested scoped enum."},
	}}
	raw, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
	if err != nil {
		t.Fatal(err)
	}
	again, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal("nondeterministic nested catalog", err)
	}
	catalog, err := Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	var names []Selection
	for _, s := range p.Functions {
		names = append(names, Selection{Name: s.Name})
	}
	f, err := catalog.Resolve([]Import{{Library: p.Library, Names: names}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	entry := kir.NativeObjectType("nested.hpp", "implementation::Vault::Entry")
	token := kir.NativeObjectType("nested.hpp", "implementation::Vault::Entry::Token")
	if f[0].Result != entry || f[1].Result != entry || f[2].Parameters[0].Type != entry || f[4].Result != entry || f[4].ForeignCPP.Symbol != "implementation::Vault::Entry::make" || f[5].Parameters[0].Ownership != kir.OwnershipConsume || f[6].Result != token || f[7].Parameters[0].Type != token {
		t.Fatal("nested alias identity", f)
	}
	if _, symbol, _, ok := kir.NativeEnumInfo(f[8].Result); !ok || symbol != "implementation::Vault::Entry::State" {
		t.Fatal("nested enum identity", f[8])
	}
}
func TestDiscoveryNestedClassAccess(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "nested.hpp"), []byte(discoveryNestedFixture), 0600); err != nil {
		t.Fatal(err)
	}
	for _, symbol := range []string{"implementation::Vault::Hidden::Hidden", "implementation::Vault::Exposed::Exposed", "implementation::Vault::Secret::read", "implementation::Vault::Locked::Open::Open", "implementation::Vault::Guarded::Guarded", "exported::Item::hidden", "exported::HiddenView::HiddenView", "exported::Kit::Secret::read"} {
		t.Run(symbol, func(t *testing.T) {
			p := DiscoveryPlan{Version: 1, Library: "nested", Header: "nested.hpp", Functions: []DiscoverySelection{nestedDiscoverySelection("Selected", symbol)}}
			out, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "not public") {
				t.Fatal("private declaration escaped", err)
			}
		})
	}
}

func TestDiscoveryAliasConstructorAmbiguity(t *testing.T) {
	d := t.TempDir()
	header := `#include <cstdint>
 namespace aliases {struct Original {explicit Original(std::uint64_t) noexcept{};static std::uint64_t Alias(std::uint64_t x) noexcept{return x;}};using Alias=Original;}`
	if err := os.WriteFile(filepath.Join(d, "api.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	p := DiscoveryPlan{Version: 1, Library: "aliases", Header: "api.hpp", Functions: []DiscoverySelection{nestedDiscoverySelection("Selected", "aliases::Alias::Alias")}}
	if out, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}}); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "overloaded") {
		t.Fatal("alias constructor silently wins over native member", err)
	}
	for _, ctor := range []bool{true, false} {
		s := nestedDiscoverySelection("Selected", "aliases::Alias::Alias")
		s.Signature = &DiscoverySignature{Parameters: []kir.Type{kir.TypeU64}, Result: kir.TypeU64}
		s.NoEscape = ctor
		if ctor {
			s.Signature.Result = kir.TypeVoid
		}
		p.Functions = []DiscoverySelection{s}
		raw, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
		if err != nil {
			t.Fatal(err)
		}
		c, err := Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		f, err := c.Resolve([]Import{{Library: p.Library, Names: []Selection{{Name: "Selected"}}}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if (f[0].ForeignCPP.ObjectOperation == "constructor") != ctor {
			t.Fatal("wrong alias overload", f)
		}
	}
}

func TestDiscoveryNestedEnumPrivateQualifier(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "nested.hpp"), []byte(discoveryNestedFixture), 0600); err != nil {
		t.Fatal(err)
	}
	p := DiscoveryPlan{Version: 1, Library: "nested", Header: "nested.hpp", Functions: []DiscoverySelection{{Kind: "enum-member", Name: "Ready", Symbol: "implementation::Vault::Secret::State::Ready", TrustReason: "Reviewed enum declaration; its qualifier remains private."}}}
	if out, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}}); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "not public") {
		t.Fatal("private alias exposed a nested enumerator", err)
	}
}

package cppbindings

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const discoveryEnumFixture = `#pragma once
#include <cstdint>
enum class Global : std::uint64_t { Low, High=UINT64_MAX };
using GlobalAlias=Global;
inline GlobalAlias global_echo(GlobalAlias x) noexcept {return x;}
namespace defs {
enum struct Signed : signed char;
enum class Signed : std::int8_t { Low=-128, High=127, Duplicate=127 };
enum struct Unsigned : std::uint64_t { Low, High=UINT64_MAX };
enum class Default { Low, High=42 };
using Local=Signed; using Read=const Local&;
inline Local echo(Local x) noexcept {return x;}
inline Local select(Local x) noexcept {return x;}
inline Local select(Read x) noexcept {return x;}
enum Plain : unsigned char { Item=1 };
enum Inferred { First=1 };
enum class Wide : char16_t { Item=1 };
enum class Flag : bool { Item=true };
enum class Custom : unsigned char { Item=1 };
inline bool operator==(Custom, Custom) noexcept {return true;}
class Host {
 enum class Private : unsigned char { Item=1 };
public:
 enum class Public : std::uint32_t { Item=42 };
 static Public echo(Public x) noexcept {return x;}
 Signed method(Signed x) noexcept {return x;}
};
inline Signed& ref(Signed& x) noexcept {return x;}
inline Signed mutable_ref(Signed& x) noexcept {return x;}
inline const Signed* pointer(const Signed* x) noexcept {return x;}
}
namespace api {using Foreign=defs::Local; inline Foreign echo(Foreign x) noexcept {return x;}}
namespace aliases {using First=defs::Signed; using Second=First;}
using Shadow=std::uint64_t;
namespace shadow {enum class Shadow : std::uint8_t { Item=42 }; inline Shadow echo(Shadow x) noexcept {return x;}}
namespace global_ref {enum class Global:std::uint8_t { Item=42 }; inline ::Global echo(::Global x) noexcept{return x;}}
`

func enumDiscoveryFixture(t *testing.T) DiscoveryOptions {
	t.Helper()
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "api.hpp"), []byte(discoveryEnumFixture), 0600); err != nil {
		t.Fatal(err)
	}
	return DiscoveryOptions{IncludeDirs: []string{d}}
}

func TestEnumDiscoveryNameLookup(t *testing.T) {
	o := enumDiscoveryFixture(t)
	p := discoveryTestPlan()
	p.Functions = []DiscoverySelection{{Name: "Local", Symbol: "shadow::echo", TrustReason: "Reviewed scoped copy."}, {Name: "Root", Symbol: "global_ref::echo", TrustReason: "Reviewed explicit global copy."}}
	b, err := Discover(context.Background(), p, o)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	f, err := c.Resolve([]Import{{Library: p.Library, Names: []Selection{{Name: "Local"}, {Name: "Root"}}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []kir.Type{kir.NativeEnumType(p.Header, "shadow::Shadow", kir.TypeU8), kir.NativeEnumType(p.Header, "Global", kir.TypeU64)} {
		if f[i].Result != want || f[i].Parameters[0].Type != want {
			t.Fatal("native lexical identity changed", f[i])
		}
	}
}

func enumSelection(name, symbol string) DiscoverySelection {
	return DiscoverySelection{Name: name, Symbol: symbol, Kind: "enum-member", TrustReason: "Reviewed named scoped enumerator."}
}

func TestClangEnumDiscovery(t *testing.T) {
	o := enumDiscoveryFixture(t)
	p := discoveryTestPlan()
	p.Functions = []DiscoverySelection{
		enumSelection("Low", "defs::Signed::Low"), enumSelection("High", "defs::Local::High"),
		enumSelection("Duplicate", "aliases::Second::Duplicate"), enumSelection("Wide", "defs::Unsigned::High"),
		enumSelection("Default", "defs::Default::High"), enumSelection("Global", "Global::High"),
		enumSelection("Public", "defs::Host::Public::Item"),
		{Name: "Echo", Symbol: "defs::echo", TrustReason: "Reviewed value copy."},
		{Name: "Cross", Symbol: "api::echo", TrustReason: "Reviewed aliased value copy."},
		{Name: "GlobalEcho", Symbol: "global_echo", TrustReason: "Reviewed global enum copy."},
		{Name: "StaticEcho", Symbol: "defs::Host::echo", TrustReason: "Reviewed static value copy."},
	}
	typ := kir.NativeEnumType(p.Header, "defs::Signed", kir.TypeI8)
	for _, mode := range []string{"value", "const-ref"} {
		s := DiscoverySelection{Name: "SelectValue", Symbol: "defs::select", TrustReason: "Reviewed synchronous copy without retention.", Signature: &DiscoverySignature{Parameters: []kir.Type{typ}, Result: typ, ParameterPassing: []string{mode}}}
		if mode == "const-ref" {
			s.Name = "SelectRef"
			s.NoEscape = true
		}
		p.Functions = append(p.Functions, s)
	}
	p.Functions = append(p.Functions, DiscoverySelection{Name: "HostMethod", Symbol: "defs::Host::method", Effects: "stateful", NoEscape: true, TrustReason: "Reviewed synchronous enum method without retention."})
	b, err := Discover(context.Background(), p, o)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Discover(context.Background(), p, o)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("enum catalog changed across queries", err)
	}
	c, err := Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	var names []Selection
	for _, s := range p.Functions {
		names = append(names, Selection{Name: s.Name})
	}
	f, err := c.Resolve([]Import{{Library: p.Library, Names: names}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if f[i].Result != typ || f[i].ForeignCPP.ResultPassing != "enum-member" || f[i].ForeignCPP.Effects != "pure" || !strings.HasPrefix(f[i].ForeignCPP.Symbol, "defs::Signed::") {
			t.Fatal("lost member identity", f[i])
		}
	}
	for _, i := range []int{7, 8, 11, 12} {
		if f[i].Result != typ || f[i].Parameters[0].Type != typ {
			t.Fatal("lost enum call identity", f[i])
		}
	}
	if f[12].ForeignCPP.ParameterPassing[0] != "const-ref" || !f[12].ForeignCPP.NoEscape {
		t.Fatal("lost reference contract")
	}
	if f[13].Result != typ || len(f[13].Parameters) != 2 || f[13].Parameters[0].Type != kir.NativeObjectType(p.Header, "defs::Host") || f[13].Parameters[1].Type != typ || f[13].ForeignCPP.ObjectOperation != "method" {
		t.Fatal("lost enum method on copyable native owner", f[13])
	}
	_, symbol, underlying, ok := kir.NativeEnumInfo(f[3].Result)
	if !ok || symbol != "defs::Unsigned" || underlying != kir.TypeU64 {
		t.Fatal("lost unsigned high-word representation")
	}
	_, symbol, underlying, ok = kir.NativeEnumInfo(f[4].Result)
	if !ok || symbol != "defs::Default" || underlying != kir.TypeI32 {
		t.Fatal("lost target-resolved default representation")
	}
}

func TestClangEnumDiscoveryRejections(t *testing.T) {
	o := enumDiscoveryFixture(t)
	for _, tc := range []struct {
		symbol, kind, word string
		borrow             bool
	}{
		{"defs::Inferred::First", "enum-member", "fixed underlying", false},
		{"defs::Wide::Item", "enum-member", "underlying", false},
		{"defs::Flag::Item", "enum-member", "underlying", false},
		{"defs::Host::Private::Item", "enum-member", "not public", false},
		{"defs::Signed::Missing", "enum-member", "member not found", false},
		{"defs::Custom::Item", "enum-member", "signature validation", false},
		{"defs::Signed::High", "", "declaration not found", false},
		{"defs::Signed", "enum-member", "enum declaration not found", false},
		{"defs::select", "", "overloaded", true},
		{"defs::ref", "", "reference results", true},
		{"defs::mutable_ref", "", "mutable", true},
		{"defs::pointer", "", "mapping", false},
	} {
		t.Run(tc.symbol+tc.kind, func(t *testing.T) {
			p := discoveryTestPlan()
			p.Functions = []DiscoverySelection{enumSelection("Valid", "defs::Signed::Low"), {Name: "Invalid", Symbol: tc.symbol, Kind: tc.kind, NoEscape: tc.borrow, TrustReason: "Explicit negative declaration check."}}
			out, err := Discover(context.Background(), p, o)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.word) {
				t.Fatalf("want %q; got %v", tc.word, err)
			}
		})
	}
}

func TestEnumDiscoveryPlanValidation(t *testing.T) {
	for _, change := range []func(*DiscoverySelection){
		func(s *DiscoverySelection) { s.Kind = "enum" }, func(s *DiscoverySelection) { s.NoEscape = true },
		func(s *DiscoverySelection) { s.Effects = "stateful" }, func(s *DiscoverySelection) { s.Signature = &DiscoverySignature{Result: kir.TypeI64} },
	} {
		p := discoveryTestPlan()
		s := enumSelection("High", "defs::Signed::High")
		change(&s)
		p.Functions = []DiscoverySelection{s}
		b, _ := json.Marshal(p)
		if _, err := DecodeDiscoveryPlan(bytes.NewReader(b)); err == nil {
			t.Fatal("invalid enum selection accepted", string(b))
		}
	}
}

func TestClangUnscopedEnumMember(t *testing.T) {
	p := discoveryTestPlan()
	p.Functions = []DiscoverySelection{enumSelection("Item", "defs::Plain::Item")}
	data, err := Discover(context.Background(), p, enumDiscoveryFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	f, err := catalog.Resolve([]Import{{Library: p.Library, Names: []Selection{{Name: "Item"}}}}, nil)
	if err != nil || len(f) != 1 || f[0].Result != kir.NativeUnscopedEnumType(p.Header, "defs::Plain", kir.TypeU8) {
		t.Fatalf("lost fixed-base enum identity: %v (%v)", f, err)
	}
}

package cppbindings

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const discoveryClassFixture = `#pragma once
#include <cstdint>
#include <memory>
namespace objects {
class Counter {
 std::uint64_t value;
public:
 using Number=std::uint64_t;
 explicit Counter(Number x) noexcept:value(x){}
 Counter(const Counter&)=delete; Counter& operator=(const Counter&)=delete;
 Counter(Counter&&) noexcept=default; Counter& operator=(Counter&&) noexcept=default;
 ~Counter() noexcept=default;
 Number read() const noexcept{return value;}
 Number read() noexcept{return value+1;}
 void add(Number n) noexcept{value+=n;}
 void add(bool n) noexcept{value+=n?2:0;}
 static Number maximum() noexcept{return 99;}
 double floating() const noexcept{return 1;}
 void borrowed(const Number&) noexcept{}
 void mutable_argument(Number&) noexcept{}
 void rvalue_argument(Number&&) noexcept{}
 void unsupported_rvalue(long double&&) noexcept{}
 void volatile_argument(const volatile Number&) noexcept{}
 const Number& reference_result() const noexcept{return value;}
 double* pointer_result() const noexcept{return nullptr;}
 void throwing(){}
 Number qualified() const & noexcept{return value;}
 template<class T>void generic(T) noexcept{}
protected: void protected_method() noexcept{}
private: void hidden() noexcept{}
};
class Copyable {public:explicit Copyable(std::uint64_t) noexcept{};};
class Immovable {public:explicit Immovable(std::uint64_t) noexcept{};Immovable(const Immovable&)=delete;Immovable(Immovable&&)=delete;};
struct Row {explicit Row(std::uint64_t) noexcept{};Row(const Row&)=delete;Row& operator=(const Row&)=delete;Row(Row&&) noexcept=default;Row& operator=(Row&&) noexcept=default;std::uint64_t read() const noexcept{return 4;}};
}
`

func TestClassDiscovery(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "api.hpp"), []byte(discoveryClassFixture), 0600); err != nil {
		t.Fatal(err)
	}
	selection := func(name, symbol string, borrow bool, sig *DiscoverySignature) DiscoverySelection {
		return DiscoverySelection{Name: name, Symbol: "objects::" + symbol, NoEscape: borrow, Signature: sig, TrustReason: "Reviewed scalar object operations do not retain arguments or throw."}
	}
	p := DiscoveryPlan{Version: 1, Header: "api.hpp", Library: "objects", Functions: []DiscoverySelection{
		selection("Create", "Counter::Counter", true, nil),
		selection("Read", "Counter::read", true, &DiscoverySignature{Result: kir.TypeU64, Receiver: "const"}),
		selection("MutableRead", "Counter::read", true, &DiscoverySignature{Result: kir.TypeU64, Receiver: "mutable"}),
		selection("Add", "Counter::add", true, &DiscoverySignature{Parameters: []kir.Type{kir.TypeU64}, Result: kir.TypeVoid, ParameterPassing: []string{"value"}}),
		selection("Maximum", "Counter::maximum", false, nil),
		selection("MakeRow", "Row::Row", true, &DiscoverySignature{Parameters: []kir.Type{kir.TypeU64}, Result: kir.TypeVoid}),
		selection("ReadRow", "Row::read", true, nil),
		selection("FloatRead", "Counter::floating", true, nil),
		selection("Borrowed", "Counter::borrowed", true, &DiscoverySignature{Parameters: []kir.Type{kir.TypeU64}, Result: kir.TypeVoid, ParameterPassing: []string{"const-ref"}}),
		selection("MakeCopyable", "Copyable::Copyable", true, nil),
		selection("Qualified", "Counter::qualified", true, nil),
		selection("Rvalue", "Counter::rvalue_argument", true, &DiscoverySignature{Parameters: []kir.Type{kir.TypeU64}, Result: kir.TypeVoid, ParameterPassing: []string{"rvalue-ref"}}),
	}}
	b, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
	if err != nil {
		t.Fatal(err)
	}
	again, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("class catalog is nondeterministic", err)
	}
	c, err := Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	f, err := c.Resolve([]Import{{Library: "objects", Names: []Selection{{Name: "Create"}, {Name: "Read"}, {Name: "MutableRead"}, {Name: "Add"}, {Name: "Maximum"}}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rvalue, err := c.Resolve([]Import{{Library: "objects", Names: []Selection{{Name: "Rvalue"}}}}, nil)
	if err != nil || len(rvalue) != 1 || rvalue[0].ForeignCPP.ParameterPassing[1] != "rvalue-ref" || rvalue[0].Parameters[1].Ownership == kir.OwnershipConsume {
		t.Fatal("scalar rvalue discovery lost", err)
	}
	owner := kir.NativeObjectType("api.hpp", "objects::Counter")
	if f[0].Result != owner || f[0].ForeignCPP.ObjectOperation != "constructor" || f[1].Parameters[0].Ownership != kir.OwnershipBorrow || f[2].Parameters[0].Ownership != kir.OwnershipBorrowMut || f[3].ForeignCPP.Symbol != "add" || f[4].ForeignCPP.ObjectOperation != "" {
		t.Fatal("class ownership/operation discovery lost", f)
	}
	for _, test := range []struct {
		s    DiscoverySelection
		word string
	}{
		{selection("Selected", "Counter::Counter", false, nil), "noEscape"},
		{selection("Selected", "Counter::read", true, nil), "overloaded"},
		{selection("Selected", "Counter::read", true, &DiscoverySignature{Result: kir.TypeU64}), "ambiguous"},
		{selection("Selected", "Counter::hidden", true, nil), "not public"},
		{selection("Selected", "Counter::protected_method", true, nil), "not public"},
		{selection("Selected", "Counter::pointer_result", true, nil), "mapping"},
		{selection("Selected", "Counter::mutable_argument", true, nil), "mutable"},
		{selection("Selected", "Counter::unsupported_rvalue", true, nil), "mapping"},
		{selection("Selected", "Counter::volatile_argument", true, nil), "unsupported native type"},
		{selection("Selected", "Counter::reference_result", true, nil), "lifetime"},
		{selection("Selected", "Counter::throwing", true, nil), "noexcept"},

		{selection("Selected", "Counter::generic", true, nil), "templates"},
		{selection("Selected", "Immovable::Immovable", true, nil), "signature validation"},
	} {
		t.Run(test.s.Symbol, func(t *testing.T) {
			q := p
			q.Functions = []DiscoverySelection{test.s}
			out, err := Discover(context.Background(), q, DiscoveryOptions{IncludeDirs: []string{d}})
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), test.word) {
				t.Fatalf("want %s, got %v", test.word, err)
			}
		})
	}
}

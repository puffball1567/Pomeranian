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

const discoveryFixture = `#pragma once
#include <cstdint>
namespace sample {
using Number=std::int64_t; using Read=const Number&;
Number add(Number,Read) noexcept;
Number add(Number x,Read y) noexcept {return x+y;}
bool choose(bool) noexcept;
std::int32_t choose(std::int32_t) noexcept;
Number reference(Number) noexcept;
Number reference(const Number&) noexcept;
extern "C" std::uint32_t c_entry(std::uint32_t);
void touch() noexcept;
int throws(int);
int* pointer(int*) noexcept;
int mutable_ref(int&) noexcept;
const Number& result_ref() noexcept;
int variable(int,...) noexcept;
consteval int immediate(int x) noexcept {return x;}
int deleted(int) noexcept = delete;
static int internal(int) noexcept;
template<class T>T generic(T) noexcept;
class Object {public: int method() noexcept;};
}
`

func discoveryTestPlan() DiscoveryPlan {
	return DiscoveryPlan{Version: 1, Library: "sample", Header: "api.hpp", Functions: []DiscoverySelection{{Name: "Add", Symbol: "sample::add", NoEscape: true, TrustReason: "Reviewed scalar reference is not retained."}}}
}

func TestClangDiscovery(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "api.hpp"), []byte(discoveryFixture), 0600); err != nil {
		t.Fatal(err)
	}
	p := discoveryTestPlan()
	for _, s := range []DiscoverySelection{
		{Name: "Boolean", Symbol: "sample::choose", Signature: &DiscoverySignature{Parameters: []kir.Type{kir.TypeBool}, Result: kir.TypeBool}},
		{Name: "Borrowed", Symbol: "sample::reference", NoEscape: true, Signature: &DiscoverySignature{Parameters: []kir.Type{kir.TypeI64}, Result: kir.TypeI64, ParameterPassing: []string{"const-ref"}}},
		{Name: "Touch", Symbol: "sample::touch"},
	} {
		s.TrustReason = "Reviewed value-only discovery fixture."
		p.Functions = append(p.Functions, s)
	}
	b, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
	if err != nil {
		t.Fatal(err)
	}
	again, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{d}})
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("nondeterministic catalog", err)
	}
	c, err := Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	f, err := c.Resolve([]Import{{Library: "sample", Names: []Selection{{Name: "Add"}, {Name: "Boolean"}, {Name: "Touch"}}}}, nil)
	if err != nil || len(f) != 3 {
		t.Fatal(err)
	}
	if f[0].Parameters[0].Type != kir.TypeI64 || f[0].ForeignCPP.ParameterPassing[1] != "const-ref" || f[0].ForeignCPP.Effects != "stateful" || f[2].Result != kir.TypeVoid {
		t.Fatal("lost discovered signature", f)
	}
	if !f[0].ForeignCPP.NoThrow {
		t.Fatal("lost discovered nonthrowing exception specification", f[0].ForeignCPP)
	}
	mixed := p
	mixed.Functions = append(append([]DiscoverySelection(nil), p.Functions...), DiscoverySelection{Name: "CEntry", Symbol: "sample::c_entry", TrustReason: "Reviewed scalar C linkage."})
	if out, err := Discover(context.Background(), mixed, DiscoveryOptions{IncludeDirs: []string{d}}); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "conflicting language linkage") {
		t.Fatal("mixed-linkage header catalog accepted", err)
	}
	for _, test := range []struct {
		symbol, word string
		borrow       bool
		signature    *DiscoverySignature
	}{
		{"choose", "overloaded", false, nil}, {"add", "noEscape", false, nil},
		{"pointer", "mapping", false, nil}, {"mutable_ref", "mutable", true, nil}, {"result_ref", "reference results", false, nil},
		{"variable", "variadic", false, nil}, {"internal", "internal-linkage", false, nil}, {"generic", "templates", false, nil}, {"Object::missing", "not found", false, nil},
		{"throws", "nonthrowing", false, nil}, {"immediate", "signature validation", false, nil}, {"deleted", "deleted", false, nil},
		{"reference", "ambiguous", true, &DiscoverySignature{Parameters: []kir.Type{kir.TypeI64}, Result: kir.TypeI64}},
	} {
		t.Run(test.symbol+test.word, func(t *testing.T) {
			q := discoveryTestPlan()
			q.Functions = []DiscoverySelection{{Name: "Selected", Symbol: "sample::" + test.symbol, NoEscape: test.borrow, Signature: test.signature, TrustReason: "Explicit test review."}}
			out, err := Discover(context.Background(), q, DiscoveryOptions{IncludeDirs: []string{d}})
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), test.word) {
				t.Fatalf("want %s, got %v", test.word, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if b, err := Discover(ctx, p, DiscoveryOptions{IncludeDirs: []string{d}}); err == nil || len(b) != 0 {
		t.Fatal("canceled discovery emitted catalog")
	}
	if b, err := Discover(context.Background(), p, DiscoveryOptions{IncludeDirs: []string{t.TempDir()}}); err == nil || len(b) != 0 {
		t.Fatal("missing header emitted catalog")
	}
}

func TestDiscoveryPlanValidation(t *testing.T) {
	p := discoveryTestPlan()
	b, _ := json.Marshal(p)
	if _, err := DecodeDiscoveryPlan(bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`{"version":1,"version":1}`, string(b) + "{}", strings.Replace(string(b), `"version":1`, `"version":2`, 1), strings.Replace(string(b), `"header":"api.hpp"`, `"header":"../api.hpp"`, 1), strings.Replace(string(b), `"library":"sample"`, `"unknown":true,"library":"sample"`, 1), strings.Replace(string(b), `Reviewed scalar reference is not retained.`, "", 1)} {
		if _, err := DecodeDiscoveryPlan(strings.NewReader(bad)); err == nil {
			t.Fatal("invalid plan accepted", bad)
		}
	}
}

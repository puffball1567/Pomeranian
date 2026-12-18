package cppbindings

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestAutomaticEnumSharedHeaders(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	ctx := context.Background()
	dir := filepath.Join("..", "cppfrontendtest", "testdata", "automatic_enum_headers")
	o := DiscoveryOptions{IncludeDirs: []string{dir}}
	headers := []AutomaticHeader{
		{Name: "model", Header: "model.hpp", Namespace: "model", TrustReason: "Reviewed enum API."},
		{Name: "facade", Header: "facade.hpp", Namespace: "facade", TrustReason: "Reviewed enum API."},
	}
	functions := []ImportRequest{{"model", "initial"}, {"facade", "next"}}
	want := kir.NativeEnumType("facade.hpp", "model::v1::Mode", kir.TypeU16)
	for i := 0; i < 2; i++ {
		catalog, err := WithAutomatic(ctx, nil, headers, functions, o)
		if err != nil {
			t.Fatal(err)
		}
		initial := catalog.libraries["model"]["initial"]
		next := catalog.libraries["facade"]["next"]
		if initial.Result != want || next.Result != want || next.Parameters[0].Type != want || initial.ForeignCPP.Header != "model.hpp" {
			t.Fatalf("enum signatures should share a type and retain their declaring contracts: %+v %+v", initial, next)
		}
		slices.Reverse(headers)
	}
	types := []ImportRequest{{"model", "Mode"}, {"facade", "Mode"}}
	typeCatalog, err := WithAutomatic(ctx, nil, headers, types, o)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(typeCatalog.Headers(), []string{"facade.hpp", "model.hpp"}) ||
		typeCatalog.enumTypes["model"]["Mode"].typ != want || typeCatalog.enumTypes["facade"]["Mode"].typ != want {
		t.Fatalf("type-only imports lost identity or original dependencies: %v", typeCatalog.Headers())
	}

	data, err := Discover(ctx, DiscoveryPlan{Version: 1, Library: "model", Header: "model.hpp",
		Functions: []DiscoverySelection{{Name: "initial", Symbol: "model::initial", TrustReason: "Reviewed enum API."}}}, o)
	if err != nil {
		t.Fatal(err)
	}
	explicit, err := Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	requests := append(functions, types...)
	catalog, err := WithAutomatic(ctx, explicit, headers, requests, o)
	if err != nil {
		t.Fatal(err)
	}
	want = kir.NativeEnumType("model.hpp", "model::v1::Mode", kir.TypeU16)
	if catalog.enumTypes["model"]["Mode"].typ != want || catalog.enumTypes["facade"]["Mode"].typ != want ||
		catalog.libraries["facade"]["next"].Result != want || explicit.libraries["model"]["initial"].Result != want {
		t.Fatal("sharing the enum changed the existing explicit contract")
	}
	if got := catalog.Headers(); !slices.Equal(got, []string{"facade.hpp", "model.hpp"}) {
		t.Fatalf("headers: %v", got)
	}
}

func TestAutomaticEnumForwardDeclaration(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	dir := filepath.Join("..", "cppfrontendtest", "testdata", "automatic_enum_forward")
	options := DiscoveryOptions{IncludeDirs: []string{dir}}
	headers := []AutomaticHeader{
		{Name: "wire", Header: "opaque.hpp", Namespace: "motion", TrustReason: "Reviewed enum API."},
		{Name: "playback", Header: "registry.hpp", Namespace: "playback", TrustReason: "Reviewed enum API."},
	}
	requests := []ImportRequest{{"wire", "State"}, {"playback", "advance"}}
	catalog, err := WithAutomatic(context.Background(), nil, headers, requests, options)
	if err != nil {
		t.Fatal(err)
	}
	binding := catalog.enumTypes["wire"]["State"]
	advance := catalog.libraries["playback"]["advance"]
	want := kir.NativeEnumType("registry.hpp", "motion::abi::State", kir.TypeU16)
	if binding.typ != want || binding.header != "opaque.hpp" || !slices.Equal(binding.members, []string{"Ready", "Running"}) ||
		advance.Result != want || advance.Parameters[0].Type != want {
		t.Fatalf("opaque enum did not acquire its definition: %+v, %+v", binding, advance)
	}
}

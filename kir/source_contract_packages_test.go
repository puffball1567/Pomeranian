package kir

import (
	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"strings"
	"testing"
)

func TestKoichiroContractPackageIsTiedToValidatedOwnershipOverlay(t *testing.T) {
	p := &koichirochecks.ContractPackage{Name: "box_api", Version: "1.2.0", Requires: []cppdefine.Definition{
		{Name: "BOX_ABI", Value: "7"}, {Name: "BOX_READY"},
	}}
	if got := p.CPPComment(); got != "// @contracts_for box_api { version: 1.2.0, requires: BOX_ABI=7 BOX_READY }" {
		t.Fatal(got)
	}
	m := Module{Functions: []Function{{Name: "One", KoichiroOwnershipOverlay: true, KoichiroContractPackage: p}}}
	if err := validateKoichiroContractPackages(m); err != nil || len(m.KoichiroContractPackages()) != 1 {
		t.Fatalf("lost package obligation: %v", err)
	}
	m.Functions = append(m.Functions, m.Functions[0])
	if err := validateKoichiroContractPackages(m); err == nil || !strings.Contains(err.Error(), "duplicate @contracts_for") {
		t.Fatalf("accepted ambiguous package identity: %v", err)
	}
	m.Functions = m.Functions[:1]
	m.Functions[0].KoichiroOwnershipOverlay = false
	if err := validateKoichiroContractPackages(m); err == nil || !strings.Contains(err.Error(), "requires a named @contract") {
		t.Fatalf("accepted a detached package: %v", err)
	}
}

package kir

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
)

func validateKoichiroContractPackages(m Module) error {
	seen := map[string]bool{}
	for _, f := range m.Functions {
		p := f.KoichiroContractPackage
		if p == nil {
			continue
		}
		if !f.KoichiroOwnershipOverlay {
			return fmt.Errorf("KIR function %s: @contracts_for requires a named @contract on the same function", f.Name)
		}
		if err := p.Validate(); err != nil {
			return fmt.Errorf("KIR function %s: %w", f.Name, err)
		}
		if seen[p.Name] {
			return fmt.Errorf("duplicate @contracts_for package %s", p.Name)
		}
		seen[p.Name] = true
	}
	return nil
}

// KoichiroContractPackages reports the declared build assumptions for the native unit.
func (m Module) KoichiroContractPackages() []koichirochecks.ContractPackage {
	var packages []koichirochecks.ContractPackage
	for _, f := range m.Functions {
		if f.KoichiroContractPackage != nil {
			packages = append(packages, *f.KoichiroContractPackage)
		}
	}
	return packages
}

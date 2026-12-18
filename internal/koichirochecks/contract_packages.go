package koichirochecks

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"regexp"
	"strings"
)

// ContractPackage describes the build assumptions of a named ownership contract.
type ContractPackage struct {
	Name     string                 `json:"name"`
	Version  string                 `json:"version"`
	Requires []cppdefine.Definition `json:"requires"`
}

var packageVersion = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.+-]*$`)

func (p ContractPackage) Validate() error {
	if !cppdefine.IsIdentifier(p.Name) || !packageVersion.MatchString(p.Version) || len(p.Requires) == 0 {
		return fmt.Errorf("@contracts_for requires a package name, a version and at least one build definition")
	}
	return cppdefine.Validate(p.Requires)
}

func (p ContractPackage) CPPComment() string {
	requirements := make([]string, len(p.Requires))
	for i, requirement := range p.Requires {
		requirements[i] = requirement.String()
	}
	return "// @contracts_for " + p.Name + " { version: " + p.Version + ", requires: " + strings.Join(requirements, " ") + " }"
}

package koichirogate

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type contractPackageReport struct {
	Name, VersionDeclared, File string
	Line                        int
	Requires                    []cppdefine.Definition
	Mismatched, Unverified      []string
	AppliesToThisBuild          *bool
}

func verifyContractPackages(o Options, reports []contractPackageReport) error {
	if len(o.ContractPackages) == 0 {
		return nil
	}
	if len(o.Files) != 1 {
		return fmt.Errorf("@contracts_for requires one generated C++ implementation")
	}
	path, err := filepath.Abs(o.Files[0])
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	definitions, err := buildDefinitions(o.ClangFlags)
	if err != nil {
		return err
	}
	for _, expected := range o.ContractPackages {
		found := false
		for _, report := range reports {
			file, err := filepath.Abs(report.File)
			if err != nil {
				return err
			}
			if file != path || report.Name != expected.Name {
				continue
			}
			if found || report.VersionDeclared != expected.Version || !slices.Equal(report.Requires, expected.Requires) ||
				report.Line < 1 || report.Line > len(lines) || lines[report.Line-1] != expected.CPPComment() ||
				report.AppliesToThisBuild == nil || !*report.AppliesToThisBuild ||
				report.Mismatched == nil || len(report.Mismatched) != 0 || report.Unverified == nil || len(report.Unverified) != 0 {
				return fmt.Errorf("Koichiro reported invalid build applicability for @contracts_for %s", expected.Name)
			}
			found = true
		}
		if !found {
			return fmt.Errorf("Koichiro omitted @contracts_for package %s", expected.Name)
		}
		for _, requirement := range expected.Requires {
			value, defined := definitions[requirement.Name]
			if !defined || (requirement.Value != "" && requirement.Value != value) {
				return fmt.Errorf("build flags do not satisfy @contracts_for %s requirement %s", expected.Name, requirement)
			}
		}
	}
	return nil
}

func buildDefinitions(flags []string) (map[string]string, error) {
	var values []string
	for _, flag := range flags {
		if value, ok := strings.CutPrefix(flag, "-D"); ok {
			values = append(values, value)
		}
	}
	parsed, err := cppdefine.Parse(values)
	if err != nil {
		return nil, err
	}
	definitions := make(map[string]string, len(parsed))
	for _, d := range parsed {
		value := d.Value
		if value == "" {
			value = "1"
		}
		definitions[d.Name] = value
	}
	return definitions, nil
}

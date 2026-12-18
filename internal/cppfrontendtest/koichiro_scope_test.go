package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"strings"
	"testing"
)

type koichiroCheckAxis = koichirogate.Axis
type koichiroFileScope = koichirogate.FileScope

func verifyKoichiroFrontendScope(files []string, scopes []koichiroFileScope) (string, error) {
	return koichirogate.ValidateScope(files, scopes)
}

func TestCPPFrontendKoichiroOwnershipScope(t *testing.T) {
	files := []string{"a.cpp", "b.cpp"}
	full := func() []koichiroFileScope {
		result := []koichiroFileScope{{File: "a.cpp", Functions: 2}, {File: "b.cpp"}}
		for i := range result {
			result[i].Axes = map[string]koichiroCheckAxis{}
			for _, axis := range []string{"ownership", "bounds", "initialisation"} {
				result[i].Axes[axis] = koichiroCheckAxis{Mode: "file", Checked: result[i].Functions}
			}
		}
		return result
	}
	if _, err := verifyKoichiroFrontendScope(files, nil); err == nil {
		t.Fatal("missing scope metadata accepted")
	}
	if summary, err := verifyKoichiroFrontendScope(files, full()); err != nil || !strings.Contains(summary, "2 units/2 reported") || !strings.Contains(summary, "ownership,bounds,initialisation") {
		t.Fatal("full frontend scope", summary, err)
	}
	for _, change := range []func([]koichiroFileScope) []koichiroFileScope{
		func(s []koichiroFileScope) []koichiroFileScope { return s[:1] },
		func(s []koichiroFileScope) []koichiroFileScope { return s[:0] },
		func(s []koichiroFileScope) []koichiroFileScope { s[1] = s[0]; return s },
		func(s []koichiroFileScope) []koichiroFileScope { s[0].File = "other.cpp"; return s },
		func(s []koichiroFileScope) []koichiroFileScope { s[0].Functions = -1; return s },
		func(s []koichiroFileScope) []koichiroFileScope { s[0].Axes = nil; return s },
		func(s []koichiroFileScope) []koichiroFileScope {
			s[0].Axes["ownership"] = koichiroCheckAxis{Mode: "functions", Checked: 1, Unchecked: []string{"second"}}
			return s
		},
		func(s []koichiroFileScope) []koichiroFileScope {
			s[0].Axes["ownership"] = koichiroCheckAxis{Mode: "file", Checked: 1}
			return s
		},
	} {
		if _, err := verifyKoichiroFrontendScope(files, change(full())); err == nil {
			t.Fatal("incomplete/forged frontend scope accepted")
		}
	}
	for _, axis := range []string{"ownership", "bounds", "initialisation"} {
		for _, invalid := range []koichiroCheckAxis{{Mode: "off"}, {Mode: "functions", Checked: 1}, {Mode: "file", Checked: 1}, {Mode: "file", Checked: 2, Unchecked: []string{"second"}}} {
			scopes := full()
			scopes[0].Axes[axis] = invalid
			if _, err := verifyKoichiroFrontendScope(files, scopes); err == nil {
				t.Fatal("missing mandatory axis accepted", axis, invalid)
			}
		}
	}
}

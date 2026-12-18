package kir

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/puffball1567/pomeranian/internal/koichirogate"
)

// CPPRefcountContract names the counter and its lifecycle operations in a
// checked native adapter. Counted pointers stay inside that adapter.
type CPPRefcountContract struct {
	Type    string `json:"type"`
	Count   string `json:"count"`
	Retain  string `json:"retain"`
	Release string `json:"release"`
	Destroy string `json:"destroy,omitempty"`
}

func (c CPPRefcountContract) validate(adapter string) error {
	if !isCIdentifier(c.Type) || !isCIdentifier(c.Count) ||
		!isCIdentifier(c.Retain) || !isCIdentifier(c.Release) ||
		(c.Destroy != "" && !isCIdentifier(c.Destroy)) {
		return fmt.Errorf("@refcounted requires simple native type, counter and function names")
	}
	seen := map[string]bool{adapter: true, c.Type: true}
	for _, helper := range []string{c.Retain, c.Release, c.Destroy} {
		if helper != "" && seen[helper] {
			return fmt.Errorf("@refcounted requires distinct lifecycle functions")
		}
		seen[helper] = true
	}
	return nil
}

func validateCPPRefcountBindings(functions []Function) error {
	type declaration struct {
		header string
		CPPRefcountContract
	}
	byType := make(map[string]declaration)
	for _, f := range functions {
		if f.CPPRefcounted == nil {
			continue
		}
		decl := declaration{f.ForeignCPP.Header, *f.CPPRefcounted}
		if previous, ok := byType[decl.Type]; ok && previous != decl {
			return fmt.Errorf("@refcounted type %s must have one contract and native header", decl.Type)
		}
		byType[decl.Type] = decl
	}
	return nil
}

func cppRefcountContracts(functions []Function) []CPPRefcountContract {
	seen := make(map[string]bool)
	var contracts []CPPRefcountContract
	for _, f := range functions {
		if c := f.CPPRefcounted; c != nil && !seen[c.Type] {
			contracts = append(contracts, *c)
			seen[c.Type] = true
		}
	}
	return contracts
}

var (
	cppRefcountDirective = regexp.MustCompile(`^@refcounted\b`)
	cppRefcountField     = regexp.MustCompile(`^(` + cppNativeFixedScalar +
		`|(?:unsigned\s+)?int|unsigned)\s+([A-Za-z_][A-Za-z_0-9]*)$`)
)

func cppRefcountRecord(code string, c CPPRefcountContract) ([]int, error) {
	record := regexp.MustCompile(`(?m)^[ \t]*(struct\s+` + regexp.QuoteMeta(c.Type) +
		`\s*\{([^{}]*)\}\s*;)`)
	matches := record.FindAllStringSubmatchIndex(code, -1)
	if len(matches) == 1 {
		match := matches[0]
		prefix := code[:match[2]]
		if strings.Count(prefix, "{") == strings.Count(prefix, "}") {
			fields := strings.Split(strings.TrimSpace(code[match[4]:match[5]]), ";")
			counter := 0
			for _, field := range fields[:len(fields)-1] {
				f := cppRefcountField.FindStringSubmatch(strings.TrimSpace(field))
				if f == nil {
					return nil, fmt.Errorf("@refcounted record %s requires plain scalar fields", c.Type)
				}
				if f[2] == c.Count && f[1] != "bool" {
					counter++
				}
			}
			if counter == 1 && fields[len(fields)-1] == "" {
				return match[2:4], nil
			}
		}
	}
	return nil, fmt.Errorf("@refcounted requires one top-level struct %s with integer counter %s", c.Type, c.Count)
}

func cppRefcountLeafCode(source string, contracts []CPPRefcountContract) (string, error) {
	if len(contracts) == 0 {
		return source, nil
	}
	code := maskCPPNativeTrivia(source)
	var records []cppTextEdit
	for _, c := range contracts {
		record, err := cppRefcountRecord(code, c)
		if err != nil {
			return "", err
		}
		records = append(records, cppTextEdit{record[0], record[1], "\n"})
	}
	return applyCPPTextEdits(source, records), nil
}

func cppRefcountSnapshot(source string, contracts []CPPRefcountContract) (string, error) {
	for _, token := range cppBorrowComments.FindAllString(source, -1) {
		if (strings.HasPrefix(token, "//") || strings.HasPrefix(token, "/*")) &&
			cppRefcountDirective.MatchString(strings.TrimSpace(token[2:])) {
			return "", fmt.Errorf("declare @refcounted at the Pomeranian import for this checked native header")
		}
	}
	code := maskCPPNativeTrivia(source)
	var edits []cppTextEdit
	for _, c := range contracts {
		record, err := cppRefcountRecord(code, c)
		if err != nil {
			return "", err
		}
		pointer := regexp.MustCompile(`^\s*` + regexp.QuoteMeta(c.Type) +
			`\s*\*\s*[A-Za-z_][A-Za-z_0-9]*\s*$`)
		for _, name := range []string{c.Retain, c.Release, c.Destroy} {
			if name == "" {
				continue
			}
			definition, err := findCPPNativeFunction(code, name)
			if err != nil {
				return "", err
			}
			if strings.Join(strings.Fields(definition.signature), " ") != "inline void" ||
				!pointer.MatchString(definition.parameters) {
				return "", fmt.Errorf("@refcounted function %s requires signature void(%s*) noexcept", name, c.Type)
			}
		}
		directive := fmt.Sprintf("// @refcounted %s { count: %s, retain: %s, release: %s", c.Type, c.Count, c.Retain, c.Release)
		if c.Destroy != "" {
			directive += ", destroy: " + c.Destroy
		}
		edits = append(edits, cppTextEdit{record[0], record[0], directive + " }\n"})
	}
	return applyCPPTextEdits(source, edits) + "\n" + koichirogate.ImplementationOptIns, nil
}

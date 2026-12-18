package kir

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"regexp"
	"strings"
)

func (m Module) KoichiroUnsafeReviewCount() int {
	type binding struct{ header, symbol string }
	seen := make(map[binding]bool)
	for _, f := range m.Functions {
		if f.CPPUnsafeRelease != "" {
			seen[binding{f.ForeignCPP.Header, f.ForeignCPP.Symbol}] = true
		}
	}
	return len(seen)
}

func hasCPPUnsafeReview(functions []Function) bool {
	for _, f := range functions {
		if f.CPPUnsafeRelease != "" {
			return true
		}
	}
	return false
}

var cppUnsafeDirective = regexp.MustCompile(`^@unsafe\b`)

func rejectNativeUnsafeVouches(source string) error {
	for _, token := range cppBorrowComments.FindAllString(source, -1) {
		if (strings.HasPrefix(token, "//") || strings.HasPrefix(token, "/*")) &&
			cppUnsafeDirective.MatchString(strings.TrimSpace(token[2:])) {
			return fmt.Errorf("verified native headers must declare @unsafe review at the Pomeranian import")
		}
	}
	return nil
}

type cppUnsafeReleaseSite struct {
	owner      string
	start, end int
}

func cppUnsafeReviewSnapshot(source string, functions []Function) (string, error) {
	sites, err := cppUnsafeReleaseSites(source, functions)
	if err != nil {
		return "", err
	}
	return annotateUnsafeReview(source, sites) + "\n// @koichiro file\n", nil
}

func annotateUnsafeReview(source string, sites []cppUnsafeReleaseSite) string {
	edits := make([]cppTextEdit, 0, len(sites))
	for _, site := range sites {
		edits = append(edits, cppTextEdit{site.end, site.end, " " + koichirochecks.UnsafeReviewMarker})
	}
	return applyCPPTextEdits(source, edits)
}

func cppUnsafeReleaseSites(source string, functions []Function) ([]cppUnsafeReleaseSite, error) {
	code := maskCPPNativeTrivia(source)
	seen := make(map[string]string)
	var sites []cppUnsafeReleaseSite
	for _, f := range functions {
		owner := f.CPPUnsafeRelease
		if owner == "" {
			continue
		}
		symbol := f.ForeignCPP.Symbol
		if previous, ok := seen[symbol]; ok {
			if previous != owner {
				return nil, fmt.Errorf("annotated imports of %s must agree on the @unsafe release", symbol)
			}
			continue
		}
		seen[symbol] = owner
		definition, err := findCPPNativeFunction(code, symbol)
		if err != nil {
			return nil, err
		}
		call := regexp.MustCompile(`(?m)^[ \t]*(?:std::)?free[ \t]*\([ \t]*` +
			regexp.QuoteMeta(owner) + `[ \t]*\)[ \t]*;`)
		matches := call.FindAllStringIndex(code[definition.body:definition.end], -1)
		if len(matches) != 1 {
			return nil, fmt.Errorf("@unsafe review on %s requires one direct free(%s) statement", symbol, owner)
		}
		sites = append(sites, cppUnsafeReleaseSite{owner, definition.body + matches[0][0], definition.body + matches[0][1]})
	}
	return sites, nil
}

package kir

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"regexp"
	"strconv"
	"strings"
)

// CPPReallocContract identifies the owner and a fresh native realloc result.
type CPPReallocContract struct {
	Owner  string `json:"owner"`
	Result string `json:"result"`
}

func (m Module) KoichiroReallocCount() int {
	type binding struct{ header, symbol string }
	seen := make(map[binding]bool)
	for _, f := range m.Functions {
		if f.CPPRealloc != nil {
			seen[binding{f.ForeignCPP.Header, f.ForeignCPP.Symbol}] = true
		}
	}
	return len(seen)
}

func hasCPPRealloc(functions []Function) bool {
	for _, f := range functions {
		if f.CPPRealloc != nil {
			return true
		}
	}
	return false
}

var cppReallocDirective = regexp.MustCompile(`^@realloc\b`)

func rejectNativeReallocVouches(source string) error {
	for _, token := range cppBorrowComments.FindAllString(source, -1) {
		if (strings.HasPrefix(token, "//") || strings.HasPrefix(token, "/*")) &&
			cppReallocDirective.MatchString(strings.TrimSpace(token[2:])) {
			return fmt.Errorf("verified native headers must declare @realloc at the Pomeranian import")
		}
	}
	return nil
}

type cppReallocTarget struct {
	owner                    string
	allocate, resize         int
	releaseStart, releaseEnd int
}

func cppReallocSnapshot(source string, functions []Function) (string, error) {
	targets, err := cppReallocTargets(source, functions)
	if err != nil {
		return "", err
	}
	edits := make([]cppTextEdit, 0, len(targets))
	for _, target := range targets {
		edits = append(edits, cppTextEdit{target.resize, target.resize, " " + koichirochecks.ReallocMarker})
	}
	return applyCPPTextEdits(source, edits) + "\n// @koichiro file\n", nil
}

func cppReallocTargets(source string, functions []Function) ([]cppReallocTarget, error) {
	selected := make(map[string]CPPReallocContract)
	for _, f := range functions {
		if f.CPPRealloc == nil {
			continue
		}
		symbol := f.ForeignCPP.Symbol
		if previous, ok := selected[symbol]; ok && previous != *f.CPPRealloc {
			return nil, fmt.Errorf("@realloc must agree for all annotated imports of %s", symbol)
		}
		selected[symbol] = *f.CPPRealloc
	}
	code := maskCPPNativeTrivia(source)
	var targets []cppReallocTarget
	seen := make(map[string]bool)
	for _, match := range cppNativeDefinition.FindAllStringSubmatchIndex(code, -1) {
		symbol := code[match[2]:match[3]]
		contract, ok := selected[symbol]
		if !ok {
			continue
		}
		start := match[1]
		end := cppNativeBodyEnd(code, start-1)
		if seen[symbol] || end < 0 {
			return nil, fmt.Errorf("@realloc requires one complete inline noexcept definition of %s", symbol)
		}
		seen[symbol] = true
		target, err := cppReallocTargetInBody(code[start:end], start, contract)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", symbol, err)
		}
		targets = append(targets, target)
	}
	if len(targets) != len(selected) {
		return nil, fmt.Errorf("@realloc requires a named inline noexcept definition")
	}
	return targets, nil
}

func cppReallocTargetInBody(body string, offset int, contract CPPReallocContract) (cppReallocTarget, error) {
	const byteType = `(?:unsigned[ \t]+char|char|std::uint8_t)`
	pointer := byteType + `[ \t]*\*[ \t]*`
	prefix := func(name string) string {
		return `(?m)^[ \t]*` + pointer + regexp.QuoteMeta(name) +
			`[ \t]*=[ \t]*\([ \t]*` + pointer + `\)[ \t]*(?:std::)?`
	}
	old := regexp.QuoteMeta(contract.Owner)
	allocation := regexp.MustCompile(prefix(contract.Owner) + `malloc[ \t]*\([ \t]*([0-9]+)[ \t]*\)[ \t]*;`)
	resize := regexp.MustCompile(prefix(contract.Result) + `realloc[ \t]*\([ \t]*` + old +
		`[ \t]*,[ \t]*([0-9]+)[ \t]*\)[ \t]*;`)
	free := regexp.MustCompile(`(?m)^[ \t]*(?:std::)?free[ \t]*\([ \t]*` + old + `[ \t]*\)[ \t]*;`)
	allocs := allocation.FindAllStringSubmatchIndex(body, -1)
	resizes := resize.FindAllStringSubmatchIndex(body, -1)
	frees := free.FindAllStringIndex(body, -1)
	if len(allocs) != 1 || len(resizes) != 1 || len(frees) != 1 ||
		allocs[0][1] > resizes[0][0] || resizes[0][1] > frees[0][0] {
		return cppReallocTarget{}, fmt.Errorf("@realloc requires a local malloc owner %s, a fresh result %s and one later free(%s)",
			contract.Owner, contract.Result, contract.Owner)
	}
	for _, operand := range [][]int{allocs[0], resizes[0]} {
		literal := body[operand[2]:operand[3]]
		size, err := strconv.ParseUint(literal, 10, 31)
		if err != nil || size == 0 || literal[0] == '0' {
			return cppReallocTarget{}, fmt.Errorf("@realloc requires positive decimal byte counts fitting a signed 32-bit integer")
		}
	}
	return cppReallocTarget{owner: contract.Owner, allocate: offset + allocs[0][0], resize: offset + resizes[0][1],
		releaseStart: offset + frees[0][0], releaseEnd: offset + frees[0][1]}, nil
}

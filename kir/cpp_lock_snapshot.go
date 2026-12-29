package kir

import (
	"fmt"
	"regexp"
	"strings"
)

func hasCPPLocks(functions []Function) bool {
	for _, f := range functions {
		if f.CPPLocks != nil {
			return true
		}
	}
	return false
}

type cppLockTarget struct {
	contract *CPPLockContract
	symbol   string
	edits    []cppTextEdit
	reverse  []cppTextEdit
	shared   cppTextEdit
	guard    []cppTextEdit
	accesses map[int]bool
	instance string
}

var cppLockDirective = regexp.MustCompile(`^@(?:lock_class|lock_order|guarded_by|acquires|requires_lock|releases)\b`)

func cppLockSnapshot(source string, functions []Function) (string, error) {
	for _, token := range cppBorrowComments.FindAllString(source, -1) {
		if (strings.HasPrefix(token, "//") || strings.HasPrefix(token, "/*")) &&
			cppLockDirective.MatchString(strings.TrimSpace(token[2:])) {
			return "", fmt.Errorf("declare the Koichiro lock annotations at the C++ import or in its native header")
		}
	}
	targets, err := cppLockTargets(source, functions)
	if err != nil {
		return "", err
	}
	var edits []cppTextEdit
	for _, target := range targets {
		edits = append(edits, target.edits...)
	}
	handoffs, err := cppHandoffTargets(source, functions)
	if err != nil {
		return "", err
	}
	for _, handoff := range handoffs {
		edits = append(edits, handoff.edits...)
	}
	source = applyCPPTextEdits(source, edits) + "\n// @threadsafe file\n"
	for _, order := range cppLockOrders(functions) {
		source += order.Directive() + "\n"
	}
	return source, nil
}

func cppLockTargets(source string, functions []Function) ([]cppLockTarget, error) {
	selected := make(map[string]*CPPLockContract)
	for _, f := range functions {
		if f.CPPLocks != nil {
			selected[f.ForeignCPP.Symbol] = f.CPPLocks
		}
	}
	code := maskCPPNativeTrivia(source)
	var targets []cppLockTarget
	seen := make(map[string]bool)
	for _, match := range cppNativeDefinition.FindAllStringSubmatchIndex(code, -1) {
		symbol := code[match[2]:match[3]]
		contract := selected[symbol]
		if contract == nil {
			continue
		}
		start := match[1]
		end := cppNativeBodyEnd(code, start-1)
		if seen[symbol] || end < 0 {
			return nil, fmt.Errorf("Koichiro lock annotations require one complete native definition of %s", symbol)
		}
		seen[symbol] = true
		target := cppLockTarget{contract: contract, symbol: symbol}
		body := code[start:end]
		if err := target.resolveOrder(body, start); err != nil {
			return nil, fmt.Errorf("%s: %w", symbol, err)
		}
		if err := target.resolveGuard(body, start, source); err != nil {
			return nil, fmt.Errorf("%s: %w", symbol, err)
		}
		targets = append(targets, target)
	}
	if len(targets) != len(selected) {
		return nil, fmt.Errorf("Koichiro lock annotations require a named inline noexcept native definition")
	}
	return targets, nil
}

func (target *cppLockTarget) resolveOrder(body string, offset int) error {
	for _, class := range target.contract.Classes {
		mutex := regexp.QuoteMeta(class.Mutex)
		decl := regexp.MustCompile(`\bpthread_mutex_t[ \t]+` + mutex + `[ \t]*=[ \t]*PTHREAD_MUTEX_INITIALIZER[ \t]*;`)
		matches := decl.FindAllStringIndex(body, -1)
		if len(matches) != 1 {
			return fmt.Errorf("@lock_class requires one initialized pthread_mutex_t variable %s", class.Mutex)
		}
		start := offset + matches[0][0]
		target.edits = append(target.edits, cppTextEdit{start, start, "/* @lock_class(" + class.Name + ") */ "})
		calls := cppLockCalls(body, "lock", mutex)
		if len(calls) != 1 {
			return fmt.Errorf("@lock_class requires one direct acquire of %s", class.Mutex)
		}
		target.reverse = append(target.reverse, cppTextEdit{offset + calls[0][2], offset + calls[0][3], class.Mutex})
	}
	if len(target.reverse) == 2 {
		target.reverse[0].text, target.reverse[1].text = target.reverse[1].text, target.reverse[0].text
	}
	return nil
}

func (target *cppLockTarget) resolveGuard(body string, offset int, source string) error {
	g := target.contract.Guarded
	if g == nil {
		return nil
	}
	record := regexp.QuoteMeta(g.Record)
	definition := regexp.MustCompile(`\bstruct\s+` + record + `\s*\{([^{}]*)\}\s*;`)
	structs := definition.FindAllStringSubmatchIndex(body, -1)
	if len(structs) != 1 {
		return fmt.Errorf("@guarded_by requires one local struct %s", g.Record)
	}
	members := body[structs[0][2]:structs[0][3]]
	mutex := regexp.MustCompile(`\bpthread_mutex_t[ \t]+` + regexp.QuoteMeta(g.Mutex) + `[ \t]*;`)
	field := regexp.MustCompile(`\b` + cppNativeFixedScalar + `[ \t]+` + regexp.QuoteMeta(g.Field) + `[ \t]*;`)
	fields := field.FindAllStringIndex(members, -1)
	if len(mutex.FindAllStringIndex(members, -1)) != 1 || len(fields) != 1 {
		return fmt.Errorf("@guarded_by requires scalar field %s and sibling pthread_mutex_t %s", g.Field, g.Mutex)
	}
	start := offset + structs[0][2] + fields[0][0]
	target.edits = append(target.edits, cppTextEdit{start, start, "/* @guarded_by(" + g.Mutex + ") */ "})
	object := regexp.MustCompile(`\b` + record + `[ \t]+([A-Za-z_][A-Za-z_0-9]*)[ \t]*\{`)
	instances := object.FindAllStringSubmatchIndex(body, -1)
	if len(instances) != 1 {
		return fmt.Errorf("@guarded_by requires one directly initialized local %s instance", g.Record)
	}
	target.instance = body[instances[0][2]:instances[0][3]]
	// Automatic storage is initially thread-local in Koichiro. Check the
	// explicit guard contract on a separate shared-storage copy as well.
	at := offset + instances[0][0]
	target.shared = cppTextEdit{at, at, "static "}
	initializer := regexp.MustCompile(`\b` + record + `[ \t]+` + regexp.QuoteMeta(target.instance) +
		`[ \t]*\{\s*PTHREAD_MUTEX_INITIALIZER\s*[,}]`)
	if !mutex.MatchString(strings.TrimSpace(strings.SplitN(members, ";", 2)[0])+";") || !initializer.MatchString(body) {
		return fmt.Errorf("@guarded_by requires the first field %s to use PTHREAD_MUTEX_INITIALIZER", g.Mutex)
	}
	member := regexp.QuoteMeta(target.instance) + `[ \t]*\.[ \t]*`
	for _, op := range []string{"lock", "unlock"} {
		calls := cppLockCalls(body, op, member+regexp.QuoteMeta(g.Mutex))
		if len(calls) != 1 {
			return fmt.Errorf("@guarded_by requires one direct pthread_mutex_%s of %s.%s", op, target.instance, g.Mutex)
		}
		target.guard = append(target.guard, cppTextEdit{offset + calls[0][0], offset + calls[0][1], "(void)0;"})
	}
	target.accesses = make(map[int]bool)
	for _, access := range regexp.MustCompile(`\b`+member+regexp.QuoteMeta(g.Field)+`\b`).FindAllStringIndex(body, -1) {
		target.accesses[strings.Count(source[:offset+access[0]], "\n")+1] = true
	}
	if len(target.accesses) == 0 {
		return fmt.Errorf("@guarded_by requires a direct access to %s.%s", target.instance, g.Field)
	}
	return nil
}

func cppLockCalls(body, operation, operand string) [][]int {
	pattern := regexp.MustCompile(`(?m)^[ \t]*pthread_mutex_` + operation +
		`[ \t]*\([ \t]*&[ \t]*(` + operand + `)[ \t]*\)[ \t]*;`)
	return pattern.FindAllStringSubmatchIndex(body, -1)
}

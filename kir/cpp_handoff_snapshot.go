package kir

import (
	"fmt"
	"regexp"
	"strings"
)

// A hand-off header may declare one data-only record whose first member is
// the POSIX mutex passed to its private helpers.
var cppHandoffRecord = regexp.MustCompile(`(?m)^[ \t]*struct\s+([A-Za-z_][A-Za-z_0-9]*)\s*\{\s*pthread_mutex_t\s+([A-Za-z_][A-Za-z_0-9]*)\s*;(?:\s*` +
	cppNativeFixedScalar + `\s+[A-Za-z_][A-Za-z_0-9]*\s*;)+\s*\}\s*;`)

func cppHandoffRecordMatch(code string) ([]int, error) {
	var record []int
	for _, match := range cppHandoffRecord.FindAllStringSubmatchIndex(code, -1) {
		before := code[:match[0]]
		if strings.Count(before, "{") != strings.Count(before, "}") {
			continue
		}
		if record != nil {
			return nil, fmt.Errorf("Koichiro lock hand-off requires one native mutex record per header")
		}
		record = match
	}
	if record == nil {
		return nil, fmt.Errorf("Koichiro lock hand-off requires a native record with a first pthread_mutex_t field and scalar fields")
	}
	return record, nil
}

type cppHandoffDefinition struct {
	start, body, end int
	parameters       string
}

type cppHandoffControl struct {
	name, code, operand string
	firstLine, lastLine int
	edits               []cppTextEdit
}

type cppHandoffTarget struct {
	edits    []cppTextEdit
	controls []cppHandoffControl
}

func cppHandoffTargets(source string, functions []Function) ([]cppHandoffTarget, error) {
	if !hasCPPLockHandoff(functions) {
		return nil, nil
	}
	code := maskCPPNativeTrivia(source)
	record, err := cppHandoffRecordMatch(code)
	if err != nil {
		return nil, err
	}
	name, field := code[record[2]:record[3]], code[record[4]:record[5]]
	// A hand-off record has a single mutex and scalar payload fields.
	// Bind the payload to that mutex once, even for several entry points.
	payload := regexp.MustCompile(`\b` + cppNativeFixedScalar + `\s+[A-Za-z_][A-Za-z_0-9]*\s*;`)
	var guards []cppTextEdit
	for _, member := range payload.FindAllStringIndex(code[record[5]:record[1]], -1) {
		at := record[5] + member[0]
		guards = append(guards, cppTextEdit{at, at, "/* @guarded_by(" + field + ") */ "})
	}
	definitions := make(map[string][]cppHandoffDefinition)
	for _, match := range cppNativeDefinition.FindAllStringSubmatchIndex(code, -1) {
		symbol := code[match[2]:match[3]]
		end := cppNativeBodyEnd(code, match[1]-1)
		definitions[symbol] = append(definitions[symbol], cppHandoffDefinition{
			start: match[0], body: match[1], end: end, parameters: code[match[4]:match[5]],
		})
	}
	var targets []cppHandoffTarget
	seen := make(map[string]bool)
	for _, f := range functions {
		if f.CPPLocks == nil || f.CPPLocks.Handoff == nil || seen[f.ForeignCPP.Symbol] {
			continue
		}
		symbol := f.ForeignCPP.Symbol
		seen[symbol] = true
		target, err := cppHandoffTargetFor(code, source, definitions, symbol, name, field, *f.CPPLocks.Handoff)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", symbol, err)
		}
		if len(targets) == 0 {
			target.edits = append(target.edits, guards...)
		}
		targets = append(targets, target)
	}
	return targets, nil
}

func cppHandoffTargetFor(code, source string, definitions map[string][]cppHandoffDefinition, symbol, record, field string, h CPPLockHandoff) (cppHandoffTarget, error) {
	var target cppHandoffTarget
	if len(definitions[symbol]) != 1 || definitions[symbol][0].end < 0 {
		return target, fmt.Errorf("lock hand-off requires one inline noexcept adapter definition")
	}
	recordPattern := regexp.QuoteMeta(record)
	line := func(offset int) int { return strings.Count(source[:offset], "\n") + 1 }
	for i, helper := range h.helpers() {
		operator := [3]string{"acquires", "requires_lock", "releases"}[i]
		parameter, member, _ := strings.Cut(helper.Lock, "->")
		defs := definitions[helper.Helper]
		if len(defs) != 1 || defs[0].end < 0 || member != field {
			return target, fmt.Errorf("@%s requires one inline noexcept helper %s on mutex field %s", operator, helper.Helper, field)
		}
		def := defs[0]
		pointer := recordPattern
		if operator == "requires_lock" {
			pointer = `(?:const\s+)?` + pointer + `(?:\s+const)?`
		}
		signature := regexp.MustCompile(`^\s*` + pointer + `\s*\*\s*` + regexp.QuoteMeta(parameter) + `\s*$`)
		if !signature.MatchString(def.parameters) {
			return target, fmt.Errorf("@%s helper %s requires one %s pointer parameter named %s", operator, helper.Helper, record, parameter)
		}
		startLine := strings.LastIndexByte(source[:def.start], '\n') + 1
		if strings.TrimSpace(code[startLine:def.start]) != "" {
			return target, fmt.Errorf("@%s helper %s must begin on its own line", operator, helper.Helper)
		}
		prefix := "/* @" + operator + "(" + helper.Lock + ") */ "
		target.edits = append(target.edits, cppTextEdit{def.start, def.start, prefix})
		if operator == "requires_lock" {
			continue
		}
		op, diagnostic := "lock", "LOCK_NOT_ACQUIRED"
		if operator == "releases" {
			op, diagnostic = "unlock", "LOCK_LEAKED"
		}
		memberPath := regexp.QuoteMeta(parameter) + `[ \t]*->[ \t]*` + regexp.QuoteMeta(field)
		calls := cppLockCalls(code[def.body:def.end], op, memberPath)
		if len(calls) != 1 {
			return target, fmt.Errorf("@%s helper %s requires one direct pthread_mutex_%s of %s", operator, helper.Helper, op, helper.Lock)
		}
		target.controls = append(target.controls, cppHandoffControl{
			name: operator, code: diagnostic, operand: "@" + operator + "(" + helper.Lock + ")",
			firstLine: line(def.body), lastLine: line(def.end),
			edits: []cppTextEdit{{def.body + calls[0][0], def.body + calls[0][1], "(void)" + parameter + ";"}},
		})
	}
	def := definitions[symbol][0]
	body := code[def.body:def.end]
	ident := `([A-Za-z_][A-Za-z_0-9]*)`
	instance := regexp.MustCompile(`\b`+recordPattern+`\s+`+ident+`\s*\{\s*PTHREAD_MUTEX_INITIALIZER\s*,[^{};]*\}\s*;`).FindAllStringSubmatch(body, -1)
	if len(instance) != 1 {
		return target, fmt.Errorf("lock hand-off requires one local %s initialized with PTHREAD_MUTEX_INITIALIZER", record)
	}
	alias := regexp.MustCompile(`\b`+recordPattern+`\s*\*\s*const\s+`+ident+`\s*=\s*&\s*`+regexp.QuoteMeta(instance[0][1])+`\s*;`).FindAllStringSubmatch(body, -1)
	if len(alias) != 1 {
		return target, fmt.Errorf("lock hand-off requires one const native pointer to %s", instance[0][1])
	}
	var edits []cppTextEdit
	held := cppHandoffControl{name: "requires-lock", code: "REQUIRED_LOCK_NOT_HELD",
		operand: "@requires_lock(" + alias[0][1] + "->" + field + ")"}
	for i, helper := range h.helpers() {
		call := `\b` + regexp.QuoteMeta(helper.Helper) + `[ \t]*\([ \t]*` + regexp.QuoteMeta(alias[0][1]) + `[ \t]*\)`
		if i != 1 {
			call = `(?m)^[ \t]*` + call + `[ \t]*;`
		}
		calls := regexp.MustCompile(call).FindAllStringIndex(body, -1)
		if len(calls) != 1 {
			return target, fmt.Errorf("lock hand-off requires one direct %s call with %s", helper.Helper, alias[0][1])
		}
		start, end := def.body+calls[0][0], def.body+calls[0][1]
		if i == 1 {
			held.firstLine, held.lastLine = line(start), line(start)
		} else {
			edits = append(edits, cppTextEdit{start, end, "(void)0;"})
		}
	}
	held.edits = edits
	target.controls = append(target.controls, held)
	return target, nil
}

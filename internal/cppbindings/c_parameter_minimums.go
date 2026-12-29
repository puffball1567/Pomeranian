package cppbindings

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

// The JSON AST carries the adjusted parameter type. Clang's C declaration
// printer retains the spelled dimensions and folds integer constant bounds.
func (g *cGenerator) cParameterMinimums(name string, declarations []cNode, arity int) ([]uint64, error) {
	counts := map[int]int{}
	var hasPointer bool
	for _, declaration := range declarations {
		params := cParameters(declaration)
		counts[len(params)]++
		for _, parameter := range params {
			hasPointer = hasPointer || strings.Contains(parameter.Type.Qual+parameter.Type.Desugared, "*")
		}
	}
	if g.declarationContext == nil || !hasPointer {
		return nil, nil
	}
	options := g.declarationOptions
	args, err := discoveryClangArgs(options)
	if err != nil {
		return nil, err
	}
	printer := slices.Index(args, "-ast-dump=json")
	args[1], args[2], args[printer] = "c", "-std="+g.config.standard(), "-ast-print"
	args = slices.Insert(args, printer+1, "-Xclang", "-ast-dump-filter="+name)
	clang := options.Clang
	if clang == "" {
		clang = "clang++"
	}
	ctx, cancel := context.WithCancel(g.declarationContext)
	defer cancel()
	out := discoveryBuffer{limit: maxCASTBytes, cancel: cancel}
	diagnostic := discoveryBuffer{limit: 64 * 1024}
	command := exec.CommandContext(ctx, clang, args...)
	command.Stdin, command.Stdout, command.Stderr = strings.NewReader(cInclude(g.config)), &out, &diagnostic
	if err := command.Run(); err != nil {
		if out.exceeded {
			return nil, fmt.Errorf("printed C declarations for %s exceed 256 MiB", name)
		}
		return nil, fmt.Errorf("Clang could not print C declarations for %s: %w\n%s", name, err, diagnostic.String())
	}
	return cPrintedMinimums(name, out.String(), counts, arity)
}

func cPrintedMinimums(name, printed string, counts map[int]int, arity int) ([]uint64, error) {
	minimums := make([]uint64, arity)
	for _, block := range strings.Split("\n"+printed, "\nPrinting ") {
		header, text, _ := strings.Cut(block, "\n")
		if header != name+":" {
			continue
		}
		params, ok := cPrintedParameters(name, text)
		if !ok {
			continue
		}
		counts[len(params)]--
		if len(params) == arity {
			for i, parameter := range params {
				minimum, err := cPrintedMinimum(parameter)
				if err != nil {
					return nil, fmt.Errorf("C function %s parameter %d: %w", name, i+1, err)
				}
				minimums[i] = max(minimums[i], minimum)
			}
		}
	}
	for _, count := range counts {
		if count != 0 {
			return nil, fmt.Errorf("printed C declarations for %s do not match the AST", name)
		}
	}
	return minimums, nil
}

func cPrintedParameters(name, printed string) ([][]string, bool) {
	tokens := cDeclaratorTokens(printed)
	outerDepth := 0
	for i := 0; i+1 < len(tokens); i++ {
		if outerDepth != 0 || tokens[i] != name || tokens[i+1] != "(" {
			outerDepth += cDeclaratorNesting(tokens[i])
			continue
		}
		var parameters [][]string
		depth, start := 0, i+2
		for j := start; j < len(tokens); j++ {
			token := tokens[j]
			if depth == 0 && (token == "," || token == ")") {
				if j > start && !(start == i+2 && j == start+1 && tokens[start] == "void") {
					parameters = append(parameters, tokens[start:j])
				}
				if token == ")" {
					if len(parameters) != 0 && slices.Equal(parameters[len(parameters)-1], []string{".", ".", "."}) {
						parameters = parameters[:len(parameters)-1]
					}
					return parameters, true
				}
				start = j + 1
			}
			depth += cDeclaratorNesting(token)
		}
		return nil, false
	}
	return nil, false
}

func cPrintedMinimum(parameter []string) (uint64, error) {
	depth := 0
	for i, token := range parameter {
		if depth == 0 && token == "[" {
			end := slices.Index(parameter[i+1:], "]")
			if end < 0 {
				return 0, fmt.Errorf("invalid printed C array parameter")
			}
			bound := parameter[i+1 : i+1+end]
			if !slices.Contains(bound, "static") {
				return 0, nil
			}
			minimum := slices.DeleteFunc(slices.Clone(bound), func(token string) bool {
				return token == "static" || token == "const" || token == "volatile" || token == "restrict"
			})
			if len(minimum) == 1 {
				if value, err := strconv.ParseUint(minimum[0], 10, 31); err == nil && value > 0 {
					return value, nil
				}
			}
			return 0, fmt.Errorf("static C array parameter requires a positive constant minimum extent within the array type limit")
		}
		depth += cDeclaratorNesting(token)
	}
	return 0, nil
}

func cDeclaratorNesting(token string) int {
	switch token {
	case "(", "[", "{":
		return 1
	case ")", "]", "}":
		return -1
	default:
		return 0
	}
}

func cDeclaratorTokens(source string) []string {
	var tokens []string
	isWord := func(c byte) bool {
		return c == '_' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
	}
	for i := 0; i < len(source); {
		start, c := i, source[i]
		i++
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			continue
		case c == '"' || c == '\'':
			for i < len(source) {
				i++
				if source[i-1] == c {
					break
				}
				if source[i-1] == '\\' && i < len(source) {
					i++
				}
			}
		case isWord(c):
			for i < len(source) && isWord(source[i]) {
				i++
			}
		}
		tokens = append(tokens, source[start:i])
	}
	return tokens
}

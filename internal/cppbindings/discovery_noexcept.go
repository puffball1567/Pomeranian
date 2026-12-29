package cppbindings

import "strings"

func discoveryComputedNoexcept(q string) bool {
	_, suffix, err := discoveryFunctionShape(q)
	if err != nil {
		return false
	}
	i := strings.Index(suffix, "noexcept(")
	return i >= 0 && computedNoexceptSuffix(suffix[i:])
}

// Recognize only the extent of a computed exception specification. Clang
// determines the value when it checks the generated native adapter.
func computedNoexceptSuffix(suffix string) bool {
	const name = "noexcept"
	if !strings.HasPrefix(suffix, name+"(") || suffix == "noexcept(false)" || suffix == "noexcept(0)" {
		return false
	}
	end := discoveryClosingParen(suffix, len(name))
	return end > len(name)+1 && end == len(suffix)-1
}

// Clang's type spelling can contain nested expressions with quoted delimiters.
func discoveryClosingParen(spelling string, open int) int {
	depth := 0
	var quote byte
	for i := open; i < len(spelling); i++ {
		char := spelling[i]
		if quote != 0 {
			if char == '\\' {
				i++
			} else if char == quote {
				quote = 0
			}
			continue
		}
		switch char {
		case '\'', '"':
			quote = char
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

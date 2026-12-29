package kir

// A comparison consumes the element immediately. Keep the normal value
// read for temporary arrays and when later evaluation may mutate the array.
func cppBorrowStringElement(e Expression, i int) bool {
	switch e.Op {
	case "string-equal", "string-not-equal", "string-less", "string-less-equal", "string-greater", "string-greater-equal":
		arg := e.Arguments[i]
		return arg.Op == "array-index" && arg.Type == TypeString &&
			arg.Arguments[0].Op == "variable" && isArray(arg.Arguments[0].Type) &&
			cppReadOnlyOperand(arg.Arguments[1]) && cppStringOperandBinding(e, i) == "const auto&"
	}
	return false
}

// String operators stage their operands in source order. A borrowed operand is
// valid only while subsequent operand evaluation cannot modify its storage.
// Unknown operations and all calls retain snapshots, independent of declared
// foreign effects: that metadata is not an aliasing or purity proof.
func cppStringOperandBinding(e Expression, index int) string {
	if e.Arguments[index].Type != TypeString {
		return "const auto"
	}
	for _, later := range e.Arguments[index+1:] {
		if !cppReadOnlyOperand(later) {
			return "const auto"
		}
	}
	return "const auto&"
}

func cppReadOnlyOperand(e Expression) bool {
	if ownedArrayMutation(e.Op) {
		return false
	}
	if integerAlignmentMode(e.Op) >= 0 {
		for _, arg := range e.Arguments {
			if !cppReadOnlyOperand(arg) {
				return false
			}
		}
		return true
	}
	if integerNumberTheoryMode(e.Op) >= 0 {
		for _, arg := range e.Arguments {
			if !cppReadOnlyOperand(arg) {
				return false
			}
		}
		return true
	}
	if integerConversionOperation(e.Op) {
		return len(e.Arguments) == 1 && cppReadOnlyOperand(e.Arguments[0])
	}
	if integerSafeMode(e.Op) >= 0 {
		for _, arg := range e.Arguments {
			if !cppReadOnlyOperand(arg) {
				return false
			}
		}
		return true
	}
	switch e.Op {
	case "constant", "variable", "string-literal", "function-ref", "function-nil",
		"record-field", "array-index", "array-len", "string-len", "string-index", "string-slice",
		"string-concat", "string-less", "string-less-equal", "string-greater", "string-greater-equal",
		"string-equal", "string-not-equal", "string-find", "string-find-last", "string-includes",
		"string-prefix", "string-suffix", "string-replace", "string-replace-all",
		"string-trim-ascii", "string-trim-ascii-start", "string-trim-ascii-end", "string-split", "string-split-n", "string-join",
		"string-lower-ascii", "string-upper-ascii", "string-strip-prefix", "string-strip-suffix", "string-cut", "string-cut-last",
		"sequence-at", "sequence-read", "sequence-at-or", "sequence-read-or", "sequence-with", "sequence-write",
		"sequence-keys", "sequence-values", "sequence-entries", "map-get-or":
	case "string-utf8-valid", "string-utf8-count", "string-utf8-decode", "string-utf8-encode":
	case "string-utf8-at", "string-utf8-slice":
	case "string-utf8-index-of", "string-utf8-last-index-of":
	case "string-utf8-split", "string-utf8-split-n":
	case "string-utf8-replace", "string-utf8-replace-all":
	case "string-hex-encode", "string-hex-decode":
	case "string-base64-encode", "string-base64-decode", "string-base64-encode-url", "string-base64-decode-url":
	case "array-new", "dynamic-new", "dynamic-concat":
		if isOwnedArray(e.Type) {
			return false
		}
	case "select":
		// Both possible branches and the condition must be readonly.
		if len(e.Arguments) != 3 || !nativeAggregateScalar(e.Type) {
			return false
		}
	case "binary", "unary", "convert":
		// Do not infer purity for overloaded native/generic operators.
		if !isRuntimeType(e.Type) && e.Type != TypeConstInt && e.Type != TypeConstBool {
			return false
		}
		for _, arg := range e.Arguments {
			if !isRuntimeType(arg.Type) && arg.Type != TypeConstInt && arg.Type != TypeConstBool {
				return false
			}
		}
	default:
		return false
	}
	for _, arg := range e.Arguments {
		if !cppReadOnlyOperand(arg) {
			return false
		}
	}
	return true
}

func cppStringStagesOperands(op string) bool {
	if isTextProcessing(op) || isTextTransform(op) || isTextHex(op) || isTextBase64(op) || isTextUTF8(op) || isTextSizing(op) {
		return true
	}
	if isStringSearch(op) {
		return true
	}
	switch op {
	case "string-from-integer", "string-parse-integer":
		return true
	case "string-less", "string-less-equal", "string-greater", "string-greater-equal",
		"string-equal", "string-not-equal", "string-concat", "string-len", "string-index",
		"string-slice", "string-replace", "string-replace-all":
		return true
	}
	return false
}

package kir

import (
	"fmt"
	"strings"
)

func emitCPPExpression(expression Expression, bindings map[string]string, functions map[string]Function) (string, error) {
	return emitCPPExpressionWithEffects(expression, bindings, functions, foreignStatefulFunctions(functions))
}

func emitCPPExpressionWithEffects(expression Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	return emitCPPSubexpression(expression, bindings, functions, effects, false)
}

func emitCPPSubexpression(expression Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool, bitwiseChain bool) (string, error) {
	if target := cppImmediateStringCall(expression); target != "" {
		for _, p := range functions[target].Parameters {
			if p.Type == TypeString && p.Ownership == OwnershipBorrow {
				expression = Expression{Op: "call", Target: target, Type: expression.Type, Arguments: expression.Arguments[1:]}
				break
			}
		}
	}
	expression = cppTextExpression(expression, functions)
	if borrowedArrayAlgorithm(expression.Op) {
		return emitCPPBorrowedArray(expression, bindings, functions, effects)
	}
	if expression.SnapshotArguments {
		return emitCPPSnapshotOwnerCall(expression, bindings, functions, effects)
	}
	if expression.Op == "call" && (functions[expression.Target].Throws ||
		functions[expression.Target].hasStorageParameters() && (needsCPPSequencing(expression, effects) ||
			cppCallSelectsStorage(expression, functions[expression.Target]))) {
		return emitCPPCallArguments(expression, bindings, functions, effects)
	}
	if expression.Op == "optional-call" {
		return emitCPPOptionalCall(expression, bindings, functions, effects)
	}
	if expression.Op == "native-struct-new" {
		return emitCPPNativeStructInitializer(expression, func(arg Expression) (string, error) {
			return emitCPPExpressionWithEffects(arg, bindings, functions, effects)
		})
	}
	if nativeStructOperation(expression.Op) {
		return emitCPPNativeStructPath(expression, false, func(arg Expression) (string, error) {
			return emitCPPExpressionWithEffects(arg, bindings, functions, effects)
		})
	}
	if needsCPPStableOwnerCallArguments(expression, functions, effects) || (!cppForwardScalarCall(expression, functions) && needsCPPCallArguments(expression)) {
		return emitCPPCallArguments(expression, bindings, functions, effects)
	}
	if expression.Op == "array-index" || expression.Op == "record-field" {
		if base, path, mixed := valueReadPath(expression); mixed {
			return emitCPPMixedRead(expression, base, path, bindings, functions, effects)
		}
	}
	if (expression.Op == "array-index" || expression.Op == "array-len") && expression.Arguments[0].Op == "array-index" {
		return emitCPPNestedArrayRead(expression, bindings, functions, effects)
	}
	// A read of the same native scalar twice is reflexive and has no effects.
	// Avoid warning-producing x < x / x == x output, without folding calls,
	// ownership-bearing values or generic comparisons with unknown semantics.
	if expression.Op == "binary" && len(expression.Arguments) == 2 {
		left, right := expression.Arguments[0], expression.Arguments[1]
		if left.Op == "variable" && right.Op == "variable" && left.Name == right.Name && left.Type == right.Type && (left.Type == TypeBool || isRuntimeInteger(left.Type) || isNativeEnum(left.Type)) {
			// Preserve a syntactic use so a local read only by this comparison
			// does not become an unused-variable warning after normalization.
			use := "(static_cast<void>(" + bindings[left.Name] + "), "
			switch expression.Operator {
			case "==", "<=", ">=":
				return use + "true)", nil
			case "!=", "<", ">":
				return use + "false)", nil
			}
		}
	}
	expression = fuseCPPConcat(expression)
	arguments := make([]string, len(expression.Arguments))
	for index := range expression.Arguments {
		value, err := emitCPPCallOperand(expression, index, bindings, functions, effects)
		if err != nil {
			return "", err
		}
		arguments[index] = value
	}
	if expression.Op == "binary" && orderedOwnerValue(expression, functions) {
		return emitCPPOrderedOwnerValue(expression, arguments)
	}
	if needsCPPSequencing(expression, effects) {
		var body strings.Builder
		body.WriteString("([&]() noexcept -> " + cppType(expression.Type) + " { ")
		for i, value := range arguments {
			if !cppValueSequenceArgument(expression.Arguments[i]) {
				return "", fmt.Errorf("C++ stateful sequencing requires scalar argument trees")
			}
			arguments[i] = fmt.Sprintf("kir_arg%d", i)
			binding := "auto"
			if expression.Op == "binary" && (expression.Operator == "==" || expression.Operator == "!=") &&
				isArray(expression.Arguments[i].Type) && cppCanBorrowArrayInput(expression, i) {
				binding = "const auto&"
			}
			fmt.Fprintf(&body, "%s %s = %s; ", binding, arguments[i], value)
		}
		value, err := emitCPPExpressionOperation(expression, bindings, functions, arguments)
		if err != nil {
			return "", err
		}
		body.WriteString("return " + value + "; }())")
		return body.String(), nil
	}
	if bitwiseChain {
		return cppBitwiseInfix(expression.Operator, arguments[0], arguments[1]), nil
	}
	return emitCPPExpressionOperation(expression, bindings, functions, arguments)
}

func emitCPPExpressionOperation(expression Expression, bindings map[string]string, functions map[string]Function, arguments []string) (string, error) {
	if atomicOperation(expression.Op) {
		return emitCPPAtomic(expression, arguments), nil
	}
	if mmioOperation(expression.Op) {
		return emitCPPMMIO(expression, arguments), nil
	}
	if taggedUnionOperation(expression.Op) {
		return emitCPPTaggedUnion(expression, arguments[0]), nil
	}
	if nativeUnionOperation(expression.Op) {
		return emitCPPNativeUnion(expression, arguments), nil
	}
	switch expression.Op {
	case "console-write":
		return "kir_console_write(" + strings.Join(arguments, ", ") + ")", nil
	case "console-write-values":
		return emitCPPConsoleValues(expression, arguments), nil
	case "console-flush":
		return "(std::fflush(" + arguments[0] + " ? stderr : stdout) == 0)", nil
	case "console-read-byte":
		return "kir_console_read_byte<" + cppType(expression.Type) + ">()", nil
	case "console-read-line":
		return "kir_console_read_line<" + cppType(expression.Type) + ">(" + arguments[0] + ")", nil
	case "console-read-bytes":
		return "kir_console_read_bytes<" + cppType(expression.Type) + ">(" + arguments[0] + ")", nil
	case "console-read-all-bytes", "console-read-all-text":
		return "kir_console_read_all<" + cppType(expression.Type) + ", " + cppType(consoleReadAllValue(expression.Op)) + ">(" + arguments[0] + ")", nil
	case "console-write-bytes":
		// The result contains only the status and byte count. Materialize its
		// value type explicitly so the input buffer remains a call-local borrow.
		result := cppType(expression.Type)
		return result + "{kir_console_write_bytes<" + result + ">(" + strings.Join(arguments, ", ") + ")}", nil
	case "enum-or", "enum-and", "enum-xor", "enum-not", "enum-without", "enum-has-all", "enum-has-any":
		return emitCPPNativeEnumFlags(expression, arguments), nil
	case "enum-value", "enum-from-value":
		return "static_cast<" + cppType(expression.Type) + ">(" + arguments[0] + ")", nil
	case "enum-member":
		return cppNativeEnumMemberValue(expression), nil
	case "channel-new", "channel-nil", "channel-has", "channel-send", "channel-receive", "channel-close":
		return emitCPPChannel(expression, arguments), nil
	case "task-start", "task-nil", "task-has", "task-join":
		return emitCPPTask(expression, arguments), nil
	case "shared-new", "shared-nil", "shared-has", "shared-read", "shared-equal", "weak-new", "weak-nil", "weak-read", "weak-equal":
		return emitCPPSharedBox(expression, arguments), nil
	case "complex-new", "complex-real", "complex-imag":
		return emitCPPComplex(expression, arguments), nil
	case "cpp-span-new", "cpp-span-read", "cpp-span-write", "cpp-span-size", "std-vector-member":
		return emitCPPNativeView(expression, arguments), nil
	case "bounded-new", "bounded-has", "bounded-read", "bounded-write":
		return cppBoundedBoxOperation(expression, arguments), nil
	case "ref-new", "ref-nil", "ref-has", "ref-read", "ref-equal":
		return emitCPPScalarReference(expression, arguments), nil
	case "map-new", "map-len", "map-get", "map-get-or", "map-pick", "map-omit", "map-set", "map-delete", "map-take", "map-clear", "map-has", "map-keys", "map-values", "map-from-arrays", "map-merge", "map-entries", "map-pairs", "map-from-entries", "map-from-pairs":
		return emitCPPMap(expression, arguments), nil
	case "map-insert-if-absent", "map-replace", "map-exchange":
		return emitCPPMapCheckedWrite(expression, arguments), nil
	case "map-filter", "map-partition":
		return emitCPPMapPredicate(expression, arguments), nil
	case "dynamic-insert", "dynamic-insert-all":
		return emitCPPDynamicInsert(expression, arguments), nil
	case "dynamic-extract-range", "dynamic-erase-range":
		return emitCPPDynamicRemoveRange(expression, arguments), nil
	case "dynamic-replace-range", "dynamic-exchange-range":
		return emitCPPDynamicReplaceRange(expression, arguments), nil
	case "array-chunks", "array-windows":
		return emitCPPArraySegments(expression, arguments), nil
	case "array-zip", "array-zip-exact", "array-unzip":
		return emitCPPArrayZip(expression, arguments), nil
	case "array-distinct", "array-union", "array-intersection", "array-difference":
		return emitCPPArraySetOperation(expression, arguments), nil
	case "dynamic-box-clone", "dynamic-box-clone-range", "dynamic-box-to-values", "dynamic-box-extract-if", "dynamic-box-remove-if", "dynamic-box-splice", "dynamic-box-extract-range", "dynamic-box-erase-range", "dynamic-box-rotate-at", "dynamic-box-fill", "dynamic-box-copy-within", "dynamic-box-reverse", "dynamic-box-equal", "dynamic-box-starts-with", "dynamic-box-ends-with", "dynamic-box-index-of", "dynamic-box-last-index-of", "dynamic-box-includes", "dynamic-box-at", "dynamic-box-find", "dynamic-box-find-last", "dynamic-box-find-or", "dynamic-box-find-last-or", "dynamic-box-for-each", "dynamic-box-map", "dynamic-box-flat-map", "dynamic-box-reduce", "dynamic-box-reduce-right", "dynamic-box-find-index", "dynamic-box-find-last-index", "dynamic-box-some", "dynamic-box-every", "dynamic-box-sort", "dynamic-box-sort-by", "dynamic-box-transform", "dynamic-box-retain", "dynamic-box-count-if", "dynamic-box-push", "dynamic-box-insert", "dynamic-box-transfer-range", "dynamic-box-read", "dynamic-box-write", "dynamic-box-replace", "dynamic-box-pop", "dynamic-box-shift", "dynamic-box-remove", "dynamic-box-swap", "dynamic-box-move", "dynamic-box-clear", "dynamic-box-truncate", "dynamic-box-transfer", "dynamic-box-transfer-all", "dynamic-box-exchange", "dynamic-box-swap-storage", "dynamic-box-empty", "dynamic-box-reserve", "dynamic-box-capacity":
		return emitCPPOwnedArray(expression, arguments), nil
	case "dynamic-new", "dynamic-len", "dynamic-append", "dynamic-concat", "dynamic-read", "dynamic-write", "dynamic-reversed", "dynamic-sorted", "dynamic-slice", "dynamic-index-of", "dynamic-last-index-of", "dynamic-includes", "dynamic-pop", "dynamic-shift", "dynamic-remove", "dynamic-splice":
		return emitCPPDynamicArray(expression, arguments), nil
	case "tuple-length", "tuple-to-array":
		return emitCPPTupleSequence(expression, arguments), nil
	case "tuple-slice", "tuple-reversed", "tuple-with":
		return emitCPPTupleTransform(expression, arguments), nil
	case "tuple-concat":
		return emitCPPTupleConcat(expression, arguments), nil
	case "record-merge":
		return emitCPPRecordMerge(expression, arguments), nil
	case "select":
		return emitSelect(expression, arguments, true), nil
	case "record-new", "record-field":
		return emitRecordExpression(expression, arguments, true), nil
	case "array-new", "array-index", "array-len":
		return emitCPPArray(expression, arguments), nil
	case "array-read", "array-write":
		return emitCPPCheckedArrayAccess(expression, arguments), nil
	case "owned-new":
		element, _ := ownedScalarElement(expression.Type)
		return cppType(expression.Type) + "(" + cppCoerce(element, expression.Arguments[0].Type, arguments[0]) + ")", nil
	case "owned-read":
		return "(" + arguments[0] + ").read()", nil
	case "owned-write":
		element, _ := ownedScalarElement(expression.Arguments[0].Type)
		rhs := expression.Arguments[1]
		value := cppCoerce(element, rhs.Type, arguments[1])
		if element == TypeString && rhs.Op == "variable" {
			// write takes its own copy. Keep the original usable after the call.
			value = "std::string(" + value + ")"
		}
		return "(" + arguments[0] + ").write(" + value + ")", nil
	case "constant":
		if isFloating(expression.Type) {
			return cppFloatingLiteral(expression.Type, expression.Value), nil
		}
		if isBoolean(expression.Type) {
			return expression.Value, nil
		}
		return cppIntegerLiteral(expression.Value), nil
	case "variable":
		return bindings[expression.Name], nil
	case "array-index-of", "array-last-index-of", "array-includes-value":
		return emitCPPArrayValueSearch(expression, arguments), nil
	case "sequence-at", "sequence-read", "sequence-at-or", "sequence-read-or":
		return emitCPPSequenceAccess(expression, arguments), nil
	case "sequence-with", "sequence-write":
		return emitCPPSequenceWrite(expression, arguments), nil
	case "sequence-keys", "sequence-values", "sequence-entries":
		return emitCPPSequenceSnapshot(expression, arguments), nil
	case "string-utf8-valid", "string-utf8-count", "string-utf8-decode", "string-utf8-encode",
		"string-utf8-at", "string-utf8-slice", "string-utf8-index-of", "string-utf8-last-index-of",
		"string-utf8-split", "string-utf8-split-n", "string-utf8-replace", "string-utf8-replace-all":
		return emitCPPTextUTF8(expression, arguments), nil
	case "string-hex-encode", "string-hex-decode":
		return emitCPPTextHex(expression, arguments), nil
	case "string-base64-encode", "string-base64-decode", "string-base64-encode-url", "string-base64-decode-url":
		return emitCPPTextBase64(expression, arguments), nil
	case "string-repeat-bytes", "string-pad-start-bytes", "string-pad-end-bytes":
		return emitCPPTextSizing(expression, arguments), nil
	case "string-lower-ascii", "string-upper-ascii", "string-strip-prefix", "string-strip-suffix", "string-cut", "string-cut-last":
		return emitCPPTextTransform(expression, arguments), nil
	case "string-trim-ascii", "string-trim-ascii-start", "string-trim-ascii-end", "string-split", "string-split-n", "string-join":
		return emitCPPTextProcessing(expression, arguments), nil
	case "string-find-last":
		return emitCPPString(expression, arguments), nil
	case "string-from-integer", "string-parse-integer":
		return emitCPPStringInteger(expression, arguments), nil
	case "string-less", "string-less-equal", "string-greater", "string-greater-equal", "string-includes", "string-replace", "string-replace-all", "string-from-bytes", "string-to-bytes", "string-literal", "string-concat", "string-len", "string-index", "string-slice", "string-find", "string-prefix", "string-suffix", "string-equal", "string-not-equal":
		return emitCPPString(expression, arguments), nil
	case "convert":
		return cppCoerce(expression.Type, expression.Arguments[0].Type, arguments[0]), nil
	case "unary":
		typed := cppCoerce(expression.Type, expression.Arguments[0].Type, arguments[0])
		if isComplex(expression.Type) {
			if expression.Operator == "+" {
				return typed, nil
			}
			return "kir_complex_neg(" + typed + ")", nil
		}
		if isFloating(expression.Type) {
			return "(" + expression.Operator + "(" + typed + "))", nil
		}
		switch expression.Operator {
		case "+":
			return typed, nil
		case "-":
			return cppIntegerNegation(expression.Type, typed), nil
		case "~":
			return cppBitwiseNot(expression.Type, typed), nil
		case "!":
			return "(!" + arguments[0] + ")", nil
		}
	case "binary":
		return emitCPPBinary(expression, arguments)
	case "function-nil", "function-isnil":
		return emitFunctionNil(expression, arguments, true), nil
	case "function-coalesce":
		return emitFunctionCoalesce(expression, arguments, true), nil
	case "minmax":
		return emitMinMax(expression, arguments, true), nil
	case "float-classify":
		return emitCPPFloatingClassification(expression, arguments[0]), nil
	case "float-neighbor":
		return emitCPPFloatingNeighbor(expression, arguments), nil
	case "float-math":
		return emitCPPFloatingMath(expression, arguments[0]), nil
	case "float-to-integer":
		return emitCPPFloatingInteger(expression, arguments[0]), nil
	case "integer-compare", "integer-in-range":
		return emitCPPIntegerComparison(expression, arguments), nil
	case "integer-convert-checked", "integer-convert-saturating":
		return emitCPPIntegerConversion(expression, arguments[0]), nil
	case "integer-midpoint", "integer-try-gcd", "integer-try-lcm":
		return emitCPPIntegerNumberTheory(expression, arguments), nil
	case "integer-bit-ceil-checked", "integer-align-up", "integer-align-down", "integer-is-aligned":
		if nativeEnumBitOperand(expression) {
			return emitCPPNativeEnumBits(expression, arguments), nil
		}
		return emitCPPIntegerAlignment(expression, arguments), nil
	case "bit-count":
		if nativeEnumBitOperand(expression) {
			return emitCPPNativeEnumBits(expression, arguments), nil
		}
		return emitCPPBitCount(expression, arguments), nil
	case "bit-transform":
		if nativeEnumBitOperand(expression) {
			return emitCPPNativeEnumBits(expression, arguments), nil
		}
		return emitCPPBitTransform(expression, arguments), nil
	case "bit-shape":
		if nativeEnumBitOperand(expression) {
			return emitCPPNativeEnumBits(expression, arguments), nil
		}
		return emitCPPBitShape(expression, arguments), nil
	case "array-concat":
		return emitCPPArrayConcat(expression, arguments), nil
	case "array-reversed", "array-with":
		return emitCPPArrayCopy(expression, arguments), nil
	case "array-fill-range", "array-copy-within":
		return emitCPPArrayRangeEdit(expression, arguments), nil
	case "array-sorted":
		return emitCPPArraySort(expression, arguments), nil
	case "array-flat":
		return emitCPPArrayFlat(expression, arguments[0]), nil
	case "array-repeat", "array-slice":
		return emitCPPArrayBuild(expression, arguments), nil
	case "array-splice":
		return emitCPPArraySplice(expression, arguments), nil
	case "bit-cast":
		return emitCPPBitCast(expression, arguments[0]), nil
	case "static-assert":
		return emitCPPStaticAssertion(arguments[0]), nil
	case "runtime-assert":
		return "([&]() noexcept -> bool { if (!(" + arguments[0] + ")) kir_trap(); return true; }())", nil
	case "checked-add", "checked-sub", "checked-mul", "saturating-add", "saturating-sub", "saturating-mul":
		return emitCPPOverflow(expression, arguments), nil
	case "integer-try-div", "integer-try-rem", "integer-try-neg", "integer-try-abs", "integer-saturating-neg", "integer-saturating-abs":
		return emitCPPIntegerSafe(expression, arguments), nil
	case "bytes-encode-le", "bytes-encode-be", "bytes-decode-le", "bytes-decode-be":
		return emitCPPByteOrder(expression, arguments[0]), nil
	case "layout-size", "layout-align", "layout-offset":
		return emitCPPLayoutQuery(expression), nil
	case "array-flatMap", "array-filter", "array-partition", "array-groupBy", "array-distinctBy", "array-map", "array-reduce", "array-reduceRight", "array-every", "array-some", "array-findIndex", "array-findLastIndex", "array-countIf", "array-forEach", "array-toSortedBy", "array-toSorted", "array-find", "array-findLast", "array-findOr", "array-findLastOr":
		return emitCPPArrayAlgorithm(expression, arguments), nil
	case "function-ref":
		if len(expression.TypeArguments) != 0 {
			return emitCPPGenericFunctionReference(expression, functions[expression.Target]), nil
		}
		return "&" + functions[expression.Target].Symbol, nil
	case "indirect-call":
		return emitIndirectCall(expression, arguments, true), nil
	case "call":
		callee := functions[expression.Target]
		substitutions := make(map[string]Type, len(expression.TypeArguments))
		for index, typ := range expression.TypeArguments {
			substitutions[callee.TypeParameters[index].Name] = typ
		}
		for index := range arguments {
			parameter := callee.Parameters[index]
			target := substituteType(parameter.Type, substitutions)
			operand := expression.Arguments[index]
			arguments[index] = cppCoerce(target, operand.Type, arguments[index])
			if parameter.cppPointerAlias() {
				arguments[index] = "&(" + arguments[index] + ")"
			} else if parameter.cppRValueAlias() {
				// A named T&& parameter is itself an lvalue inside the callee.
				// Apply the category conversion only at the actual call.
				arguments[index] = "static_cast<" + cppAliasParameterType(parameter) + ">(" + arguments[index] + ")"
			} else if !callee.writableCBuffer(index) && !callee.lentCBuffer(index) && parameter.CPPAlias == "" && (parameter.Ownership == "" || parameter.Ownership == OwnershipValue) &&
				operand.Op == "variable" && cppHeapStorageValue(target) && !isMoveOnly(target) {
				// Spell out the independent parameter copy so Koichiro sees
				// the value passed to the callee, even after a self-edit move.
				arguments[index] = cppType(target) + "(" + arguments[index] + ")"
			}
			if parameter.Ownership == OwnershipConsume && isOwnershipBearing(target) &&
				(operand.Op == "variable" || operand.Op == "record-field" && isOwnedScalar(operand.Type)) {
				arguments[index] = "std::move(" + arguments[index] + ")"
			}
		}
		name := callee.Symbol
		if len(expression.TypeArguments) != 0 {
			types := make([]string, len(expression.TypeArguments))
			for index, typ := range expression.TypeArguments {
				types[index] = cppType(typ)
			}
			name += "<" + strings.Join(types, ", ") + ">"
		}
		return name + "(" + strings.Join(arguments, ", ") + ")", nil
	case "intrinsic":
		if expression.Intrinsic == CPPMoveIntrinsic {
			return "std::move(" + arguments[0] + ")", nil
		}
	}
	return "", fmt.Errorf("emit C++ expression operation %s", expression.Op)
}

func cppParameterType(parameter Value) string {
	return cppParameterTypeWithName(parameter, "")
}

func cppParameterTypeWithName(parameter Value, typ string) string {
	if parameter.CPPAlias != "" {
		return cppAliasParameterType(parameter)
	}
	if typ == "" {
		typ = cppType(parameter.Type)
	}
	switch parameter.Ownership {
	case OwnershipBorrow:
		return "const " + typ + "&"
	case OwnershipBorrowMut:
		return typ + "&"
	default:
		// Value and consume are both owned values in the callee. Consume is
		// distinguished at call sites, which move the last owner into it.
		return typ
	}
}

func emitCPPBinary(expression Expression, arguments []string) (string, error) {
	operator := expression.Operator
	if operator == "&&" || operator == "||" {
		return "(" + arguments[0] + " " + operator + " " + arguments[1] + ")", nil
	}
	if operator == "==" || operator == "!=" || operator == "<" || operator == "<=" || operator == ">" || operator == ">=" {
		typ := commonOperandType(expression.Arguments[0].Type, expression.Arguments[1].Type)
		left := cppCoerce(typ, expression.Arguments[0].Type, arguments[0])
		right := cppCoerce(typ, expression.Arguments[1].Type, arguments[1])
		if isFloating(typ) {
			helpers := map[string]string{"==": "equal", "!=": "not_equal", "<": "less", "<=": "less_equal", ">": "greater", ">=": "greater_equal"}
			return "kir_float_" + helpers[operator] + "<" + cppType(typ) + ">(" + left + ", " + right + ")", nil
		}
		return "(" + left + " " + operator + " " + right + ")", nil
	}
	left := cppCoerce(expression.Type, expression.Arguments[0].Type, arguments[0])
	if operator == "<<" || operator == ">>" {
		return cppIntegerShift(expression, left, arguments[1]), nil
	}
	right := cppCoerce(expression.Type, expression.Arguments[1].Type, arguments[1])
	if isComplex(expression.Type) {
		helpers := map[string]string{"+": "add", "-": "sub", "*": "mul", "/": "div"}
		return "kir_complex_" + helpers[operator] + "(" + left + ", " + right + ")", nil
	}
	if isFloating(expression.Type) {
		helpers := map[string]string{"+": "add", "-": "sub", "*": "mul", "/": "div"}
		return "kir_float_" + helpers[operator] + "<" + cppType(expression.Type) + ">(" + left + ", " + right + ")", nil
	}
	switch operator {
	case "/", "%":
		if cppSafeDivisor(expression.Type, expression.Arguments[1]) {
			return cppIntegerDivision(expression, left, right), nil
		}
	case "+", "-", "*":
		if isRuntimeInteger(expression.Type) {
			return cppWrappingBinary(expression.Type, operator, left, right), nil
		}
	case "&", "|", "^", "&^":
		return cppBitwiseBinary(expression.Type, operator, left, right), nil
	}
	helpers := map[string]string{"+": "kir_add", "-": "kir_sub", "*": "kir_mul", "/": "kir_div", "%": "kir_rem"}
	helper, exists := helpers[operator]
	if !exists {
		return "", fmt.Errorf("emit C++ binary operator %s", operator)
	}
	typeArguments := cppType(expression.Type)
	if expression.GoFixedWidth {
		typeArguments += ", true"
	}
	return helper + "<" + typeArguments + ">(" + left + ", " + right + ")", nil
}

func cppCoerce(target, source Type, value string) string {
	if target == source || target == TypeBool && source == TypeConstBool {
		return value
	}
	if isRuntimeInteger(target) && isRuntimeInteger(source) || contractInteger(target) && source == TypeConstInt {
		// C++20 defines the same modular conversion for fixed-width integers.
		// A direct cast also keeps literals visible in Koichiro argument contracts.
		return "static_cast<" + cppType(target) + ">(" + value + ")"
	}
	if isFloating(target) {
		return "kir_float_cast<" + cppType(target) + ">(" + value + ")"
	}
	if isRuntimeInteger(target) && isFloating(source) {
		return "kir_float_integer<" + cppType(target) + ">(" + value + ")"
	}
	if _, parameter := parameterTypeName(target); parameter {
		return "kir_numeric_cast<" + cppType(target) + ">(" + value + ")"
	}
	return "kir_cast<" + cppType(target) + ">(" + value + ")"
}

func cppType(typ Type) string {
	if isNativeStruct(typ) {
		return cppNativeStructName(typ)
	}
	if isNativeUnion(typ) {
		return cppNativeUnionName(typ)
	}
	if first, second, ok := TaggedUnionInfo(typ); ok {
		return "kir_tagged_union<" + cppType(first) + ", " + cppType(second) + ">"
	}
	if _, symbol, _, ok := NativeEnumInfo(typ); ok {
		return symbol
	}
	if element, ok := channelElement(typ); ok {
		return "std::shared_ptr<kir_channel_state<" + cppType(element) + ">>"
	}
	if element, ok := sharedAtomicElement(typ); ok {
		return "std::shared_ptr<std::atomic<" + cppType(element) + ">>"
	}
	if element, ok := taskElement(typ); ok {
		return "std::shared_future<" + cppType(element) + ">"
	}
	if element, ok := sharedBoxElement(typ); ok {
		return "std::shared_ptr<const " + cppType(element) + ">"
	}
	if element, ok := weakBoxElement(typ); ok {
		return "std::weak_ptr<const " + cppType(element) + ">"
	}
	if isComplex(typ) {
		return "kir_complex<" + cppType(complexComponent(typ)) + ">"
	}
	if element, ok := boundedBoxElement(typ); ok {
		return "kir_bounded_box<" + cppType(element) + ">"
	}
	if isNativeSpan(typ) {
		return cppNativeSpanType(typ)
	}
	if isNativeObject(typ) {
		return "kir_native_owner<" + cppNativeObjectName(typ) + ">"
	}
	if k, v, ok := MapInfo(typ); ok {
		if isNativeEnum(k) {
			return "std::unordered_map<" + cppType(k) + ", " + cppType(v) + ", kir_enum_map_hash<" + cppType(k) + ">, kir_enum_map_equal<" + cppType(k) + ">>"
		}
		return "std::unordered_map<" + cppType(k) + ", " + cppType(v) + ">"
	}
	if element, ok := DynamicArrayInfo(typ); ok {
		return "std::vector<" + cppType(element) + ">"
	}
	if isFunctionValue(typ) {
		return functionValueType(typ, true)
	}
	if isRecord(typ) {
		return cppRecordName(typ)
	}
	if length, element, ok := ArrayInfo(typ); ok {
		return fmt.Sprintf("std::array<%s, %d>", cppType(element), length)
	}
	if typ == TypeVoid {
		return "void"
	}
	if element, ok := ownedScalarElement(typ); ok {
		return "kir_owned_scalar<" + cppType(element) + ">"
	}
	if element, ok := scalarRefElement(typ); ok {
		return "kir_scalar_ref<" + cppType(element) + ">"
	}
	if name, ok := parameterTypeName(typ); ok {
		return name
	}
	switch typ {
	case TypeF32:
		return "float"
	case TypeF64:
		return "double"
	case TypeString:
		return "std::string"
	case TypeBool:
		return "bool"
	case TypeI8:
		return "std::int8_t"
	case TypeI16:
		return "std::int16_t"
	case TypeI32:
		return "std::int32_t"
	case TypeI64:
		return "std::int64_t"
	case TypeU8:
		return "std::uint8_t"
	case TypeU16:
		return "std::uint16_t"
	case TypeU32:
		return "std::uint32_t"
	case TypeU64:
		return "std::uint64_t"
	default:
		return string(typ)
	}
}

func isCIdentifier(value string) bool {
	if value == "" || !isIdentifierStart(value[0]) {
		return false
	}
	for index := 1; index < len(value); index++ {
		if !isIdentifierStart(value[index]) && (value[index] < '0' || value[index] > '9') {
			return false
		}
	}
	return true
}

func isIdentifierStart(value byte) bool {
	return value == '_' || value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z'
}

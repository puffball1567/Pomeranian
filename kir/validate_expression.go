package kir

import (
	"fmt"
)

func validateExpression(function Function, expression Expression, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic) error {
	if expression.GoFixedWidth {
		if expression.Op != "binary" || !isRuntimeInteger(expression.Type) {
			return fmt.Errorf("Go fixed-width semantics require a concrete integer binary expression")
		}
		switch expression.Operator {
		case "<<", ">>", "/", "%":
		default:
			return fmt.Errorf("Go fixed-width semantics are unsupported for operator %s", expression.Operator)
		}
	}
	if expression.Target != "" && expression.Op != "call" && functions[expression.Target].hasStorageParameters() {
		return fmt.Errorf("native alias parameters require a direct call")
	}
	if expression.SnapshotArguments && !snapshotOwnerCall(expression, functions) {
		return fmt.Errorf("argument snapshots require a stable or fresh nonconsuming owning-record receiver and independent values or fresh owners")
	}
	if len(expression.Fields) != 0 && expression.Op != "record-new" && expression.Op != "native-struct-new" {
		return fmt.Errorf("expression field order requires record-new")
	}
	if !validValueType(expression.Type, functionTypeParameters(function)) && !(expression.Type == TypeVoid && (expression.Op == "call" || expression.Op == "indirect-call" || expression.Op == "optional-call" || expression.Op == "array-forEach" || expression.Op == "borrowed-array-forEach" || expression.Op == "dynamic-box-for-each" || expression.Op == "dynamic-box-swap-storage" || expression.Op == "owned-write" || atomicVoidOperation(expression.Op) || expression.Op == "mmio-write" || expression.Op == "native-union-write" || nativeStructWrite(expression.Op) || nativeViewOperation(expression.Op))) {
		return fmt.Errorf("expression type %s is unsupported", expression.Type)
	}
	for _, argument := range expression.Arguments {
		if argument.Type == TypeVoid {
			return fmt.Errorf("void call cannot be used as an argument or operand")
		}
		if expression.Op == "native-struct-new" && argument.Op == "native-struct-array-init" {
			err := validateNativeStructArrayLiteral(argument, func(item Expression) error {
				return validateExpression(function, item, scope, functions, intrinsics)
			})
			if err != nil {
				return err
			}
			continue
		}
		if err := validateExpression(function, argument, scope, functions, intrinsics); err != nil {
			return err
		}
	}
	if borrowedArrayAlgorithm(expression.Op) {
		return validateBorrowedArrayAlgorithm(function, expression, functions)
	}
	if atomicOperation(expression.Op) {
		return validateAtomicOperation(expression)
	}
	if mmioOperation(expression.Op) {
		return validateMMIOOperation(expression)
	}
	if taggedUnionOperation(expression.Op) {
		return validateTaggedUnion(expression)
	}
	if nativeUnionOperation(expression.Op) {
		return validateNativeUnionExpression(expression)
	}
	if nativeStructOperation(expression.Op) {
		return validateNativeStructExpression(expression)
	}
	switch expression.Op {
	case "enum-member":
		return validateNativeEnumMemberValue(expression)
	case "enum-or", "enum-and", "enum-xor", "enum-not", "enum-without", "enum-has-all", "enum-has-any":
		return validateNativeEnumFlags(expression)
	case "enum-value", "enum-from-value":
		return validateNativeEnumExpression(expression)
	case "array-read", "array-write":
		return validateCheckedArrayAccess(function, expression)
	case "dynamic-insert", "dynamic-insert-all":
		return validateDynamicInsert(function, expression)
	case "dynamic-extract-range", "dynamic-erase-range":
		return validateDynamicRemoveRange(function, expression)
	case "dynamic-replace-range", "dynamic-exchange-range":
		return validateDynamicReplaceRange(function, expression)
	case "array-chunks", "array-windows":
		return validateArraySegments(function, expression)
	case "array-zip", "array-zip-exact", "array-unzip":
		return validateArrayZip(function, expression)
	case "array-distinct", "array-union", "array-intersection", "array-difference":
		return validateArraySetOperation(function, expression)
	case "dynamic-reversed", "dynamic-sorted", "dynamic-slice", "dynamic-index-of", "dynamic-last-index-of", "dynamic-includes", "dynamic-pop", "dynamic-shift", "dynamic-remove", "dynamic-splice":
		return validateDynamicCollectionForFunction(function, expression)
	case "float-neighbor":
		return validateFloatingNeighbor(function, expression)
	case "float-math":
		return validateFunctionFloatingMath(function, expression)
	case "float-to-integer":
		return validateFunctionFloatingInteger(function, expression)
	case "integer-compare", "integer-in-range":
		return validateIntegerComparison(function, expression)
	case "integer-convert-checked", "integer-convert-saturating":
		return validateIntegerConversion(function, expression)
	case "integer-midpoint", "integer-try-gcd", "integer-try-lcm":
		return validateIntegerNumberTheory(function, expression)
	case "integer-bit-ceil-checked", "integer-align-up", "integer-align-down", "integer-is-aligned":
		return validateIntegerAlignment(function, expression)
	case "float-classify":
		return validateFunctionFloatingClassification(function, expression)
	case "channel-new", "channel-nil", "channel-has", "channel-send", "channel-receive", "channel-close":
		return validateChannelExpression(expression)
	case "task-start", "task-nil", "task-has", "task-join":
		return validateTaskExpression(expression)
	case "shared-new", "shared-nil", "shared-has", "shared-read", "shared-equal", "weak-new", "weak-nil", "weak-read", "weak-equal":
		return validateSharedBox(expression)
	case "complex-new", "complex-real", "complex-imag":
		return validateComplexExpression(expression)
	case "cpp-span-new", "cpp-span-read", "cpp-span-write", "cpp-span-size", "std-vector-member":
		return validateNativeViewExpression(expression)
	case "bounded-new", "bounded-has", "bounded-read", "bounded-write":
		return validateBoundedBoxExpression(expression)
	case "ref-new", "ref-nil", "ref-has", "ref-read", "ref-equal":
		return validateScalarReference(expression)
	case "map-new", "map-len", "map-get", "map-get-or", "map-pick", "map-omit", "map-set", "map-delete", "map-take", "map-clear", "map-has", "map-keys", "map-values", "map-from-arrays", "map-merge", "map-entries", "map-pairs", "map-from-entries", "map-from-pairs", "map-insert-if-absent", "map-replace", "map-exchange":
		return validateMap(expression)
	case "map-filter", "map-partition":
		return validateMapPredicate(function, expression)
	case "dynamic-concat":
		return validateDynamicConcatForFunction(function, expression)
	case "dynamic-box-clone", "dynamic-box-clone-range", "dynamic-box-to-values", "dynamic-box-extract-if", "dynamic-box-remove-if", "dynamic-box-splice", "dynamic-box-extract-range", "dynamic-box-erase-range", "dynamic-box-rotate-at", "dynamic-box-fill", "dynamic-box-copy-within", "dynamic-box-reverse", "dynamic-box-equal", "dynamic-box-starts-with", "dynamic-box-ends-with", "dynamic-box-index-of", "dynamic-box-last-index-of", "dynamic-box-includes", "dynamic-box-at", "dynamic-box-find", "dynamic-box-find-last", "dynamic-box-find-or", "dynamic-box-find-last-or", "dynamic-box-for-each", "dynamic-box-map", "dynamic-box-flat-map", "dynamic-box-reduce", "dynamic-box-reduce-right", "dynamic-box-find-index", "dynamic-box-find-last-index", "dynamic-box-some", "dynamic-box-every", "dynamic-box-sort", "dynamic-box-sort-by", "dynamic-box-transform", "dynamic-box-retain", "dynamic-box-count-if", "dynamic-box-push", "dynamic-box-insert", "dynamic-box-transfer-range", "dynamic-box-read", "dynamic-box-write", "dynamic-box-replace", "dynamic-box-pop", "dynamic-box-shift", "dynamic-box-remove", "dynamic-box-swap", "dynamic-box-move", "dynamic-box-clear", "dynamic-box-truncate", "dynamic-box-transfer", "dynamic-box-transfer-all", "dynamic-box-exchange", "dynamic-box-swap-storage", "dynamic-box-empty", "dynamic-box-reserve", "dynamic-box-capacity":
		return validateOwnedArrayAccessForFunction(function, expression)
	case "dynamic-new", "dynamic-len", "dynamic-append", "dynamic-read", "dynamic-write":
		return validateDynamicArray(expression)
	case "tuple-length", "tuple-to-array":
		return validateTupleSequence(function, expression)
	case "tuple-slice", "tuple-reversed", "tuple-with":
		return validateTupleTransform(function, expression)
	case "tuple-concat":
		return validateTupleConcat(function, expression)
	case "record-merge":
		return validateRecordMerge(expression)
	case "array-index-of", "array-last-index-of", "array-includes-value":
		return validateArrayValueSearch(expression)
	case "sequence-at", "sequence-read", "sequence-at-or", "sequence-read-or":
		return validateSequenceAccess(function, expression)
	case "sequence-with", "sequence-write":
		return validateSequenceWrite(function, expression)
	case "sequence-keys", "sequence-values", "sequence-entries":
		return validateSequenceSnapshot(function, expression)
	case "string-utf8-valid", "string-utf8-count", "string-utf8-decode", "string-utf8-encode",
		"string-utf8-at", "string-utf8-slice", "string-utf8-index-of", "string-utf8-last-index-of",
		"string-utf8-split", "string-utf8-split-n", "string-utf8-replace", "string-utf8-replace-all":
		return validateTextUTF8(expression)
	case "string-hex-encode", "string-hex-decode":
		return validateTextHex(expression)
	case "string-base64-encode", "string-base64-decode", "string-base64-encode-url", "string-base64-decode-url":
		return validateTextBase64(expression)
	case "string-repeat-bytes", "string-pad-start-bytes", "string-pad-end-bytes":
		return validateTextSizing(expression)
	case "string-lower-ascii", "string-upper-ascii", "string-strip-prefix", "string-strip-suffix", "string-cut", "string-cut-last":
		return validateTextTransform(expression)
	case "string-trim-ascii", "string-trim-ascii-start", "string-trim-ascii-end", "string-split", "string-split-n", "string-join":
		return validateTextProcessing(expression)
	case "string-find-last":
		return validateStringExpression(expression)
	case "string-less", "string-less-equal", "string-greater", "string-greater-equal":
		return validateStringExpression(expression)
	case "string-from-integer", "string-parse-integer":
		return validateFunctionStringInteger(function, expression)
	case "console-write", "console-write-values", "console-flush", "console-read-byte", "console-read-line", "console-read-bytes", "console-read-all-bytes", "console-read-all-text", "console-write-bytes":
		return validateFunctionConsoleOperation(function, expression)
	case "string-includes", "string-replace", "string-replace-all":
		return validateStringExpression(expression)
	case "string-from-bytes", "string-to-bytes", "string-literal", "string-concat", "string-len", "string-index", "string-slice", "string-find", "string-prefix", "string-suffix", "string-equal", "string-not-equal":
		return validateStringExpression(expression)
	case "array-reversed", "array-with":
		return validateArrayCopy(expression)
	case "array-fill-range", "array-copy-within":
		return validateArrayRangeEdit(function, expression)
	case "array-sorted":
		return validateArraySortForFunction(function, expression)
	case "array-flat":
		return validateArrayFlatForFunction(function, expression)
	case "saturating-add", "saturating-sub", "saturating-mul":
		return validateFunctionSaturatingArithmetic(function, expression)
	case "checked-add", "checked-sub", "checked-mul":
		return validateFunctionCheckedArithmetic(function, expression)
	case "integer-try-div", "integer-try-rem", "integer-try-neg", "integer-try-abs", "integer-saturating-neg", "integer-saturating-abs":
		return validateIntegerSafe(function, expression)
	case "runtime-assert":
		return validateRuntimeAssertion(expression)
	case "static-assert":
		return validateStaticAssertion(expression)
	case "bytes-encode-le", "bytes-encode-be", "bytes-decode-le", "bytes-decode-be":
		return validateByteOrder(expression)
	case "bit-cast":
		return validateBitCast(expression)
	case "layout-size", "layout-align", "layout-offset":
		return validateFunctionLayoutQuery(function, expression)
	case "array-flatMap", "array-filter", "array-partition", "array-groupBy", "array-distinctBy", "array-map", "array-reduce", "array-reduceRight", "array-every", "array-some", "array-findIndex", "array-findLastIndex", "array-countIf", "array-forEach", "array-toSortedBy", "array-toSorted", "array-find", "array-findLast", "array-findOr", "array-findLastOr":
		return validateArrayAlgorithmForFunction(function, expression)
	case "array-repeat", "array-slice":
		return validateArrayBuild(expression)
	case "array-splice":
		return validateArraySplice(expression)
	case "array-concat":
		return validateArrayConcat(expression)
	case "bit-shape":
		return validateFunctionBitShape(function, expression)
	case "bit-transform":
		return validateFunctionBitTransform(function, expression)
	case "bit-count":
		return validateFunctionBitCount(function, expression)
	case "optional-call":
		return validateOptionalCall(expression, functions)
	case "function-coalesce":
		return validateFunctionCoalesce(expression)
	case "select":
		return validateFunctionSelect(function, expression)
	case "minmax":
		return validateFunctionMinMax(function, expression)
	case "function-nil", "function-isnil":
		return validateFunctionNil(expression)
	case "function-ref", "indirect-call":
		return validateFunctionValueForFunction(function, expression, functions)
	case "record-new", "record-field":
		return validateRecordExpression(expression)
	case "array-new", "array-index", "array-len":
		return validateArrayExpression(expression)
	case "constant":
		if len(expression.Arguments) != 0 {
			return fmt.Errorf("constant has arguments")
		}
		if isFloating(expression.Type) {
			_, err := floatingConstant(expression.Type, expression.Value)
			return err
		}
		if expression.Type == TypeConstBool || expression.Type == TypeBool {
			if expression.Value != "true" && expression.Value != "false" {
				return fmt.Errorf("boolean constant %s is invalid", expression.Value)
			}
			return nil
		}
		if err := validateIntegerConstant(expression.Type, expression.Value); err != nil {
			return err
		}
	case "variable":
		if len(expression.Arguments) != 0 {
			return fmt.Errorf("variable expression cannot contain arguments")
		}
		if typ, exists := scope[expression.Name]; !exists || typ != expression.Type {
			return fmt.Errorf("variable %s of type %s is not in scope", expression.Name, expression.Type)
		}
	case "convert":
		return validateFunctionNumericConversion(function, expression)
	case "unary":
		if len(expression.Arguments) != 1 || !validUnaryForFunction(function, expression.Operator, expression.Type, expression.Arguments[0].Type) {
			return fmt.Errorf("unary %s is invalid for %s", expression.Operator, expression.Type)
		}
	case "binary":
		if len(expression.Arguments) != 2 || isMoveOnly(expression.Arguments[0].Type) || isMoveOnly(expression.Arguments[1].Type) || !validBinaryForFunction(function, expression) {
			return fmt.Errorf("binary %s is invalid for %s", expression.Operator, expression.Type)
		}
	case "call":
		callee, exists := functions[expression.Target]
		if !exists || len(callee.Parameters) != len(expression.Arguments) || len(callee.TypeParameters) != len(expression.TypeArguments) {
			return fmt.Errorf("call target %s has an incompatible signature", expression.Target)
		}
		substitutions := make(map[string]Type, len(expression.TypeArguments))
		for index, argument := range expression.TypeArguments {
			if typeUses(argument, isSharedAtomic) {
				return fmt.Errorf("Atomic generic specialization is not connected")
			}
			if isChannel(argument) {
				return fmt.Errorf("Channel generic specialization is not connected")
			}
			if isTask(argument) {
				return fmt.Errorf("Task generic specialization is not connected")
			}
			if isSharedHandle(argument) {
				return fmt.Errorf("shared/weak generic specialization is not connected")
			}
			if isBoundedBox(argument) {
				return fmt.Errorf("bounded Box generic specialization requires an ownership signature")
			}
			if isNativeObject(argument) {
				return fmt.Errorf("native owner generic specialization requires an ownership signature")
			}
			if isScalarRef(argument) {
				return fmt.Errorf("reference generic specialization requires a lifetime signature")
			}
			if isOwnedRecord(argument) {
				return fmt.Errorf("owning record generic specialization is not yet supported")
			}
			if isOwnedScalar(argument) {
				return fmt.Errorf("owned scalar generic specialization is not yet supported")
			}
			if !validFunctionType(argument, functionTypeParameters(function)) {
				return fmt.Errorf("call target %s type argument %d is invalid", expression.Target, index)
			}
			constraint := callee.TypeParameters[index].Constraint
			if constraint != "any" && !satisfiesTypeParameterConstraint(function, argument, constraint) {
				return fmt.Errorf("call target %s type argument %d does not satisfy %s constraint", expression.Target, index, constraint)
			}
			substitutions[callee.TypeParameters[index].Name] = argument
		}
		if substituteType(callee.Result, substitutions) != expression.Type {
			return fmt.Errorf("call target %s result type is incompatible", expression.Target)
		}
		for index, argument := range expression.Arguments {
			parameter := callee.Parameters[index]
			if callee.writableCBuffer(index) && (argument.Op != "variable" || argument.Type != parameter.Type) {
				return fmt.Errorf("writable C buffer requires an array variable of the exact type")
			}
			if parameter.CPPAlias != "" && parameter.cppArgumentTemporaryRoot(&argument) == nil {
				if _, ok := cppAliasRoot(argument); !ok || argument.Type != parameter.Type {
					return fmt.Errorf("native alias parameter %s requires exact storage", parameter.Name)
				}
			}
			if !assignable(substituteType(parameter.Type, substitutions), argument.Type) {
				return fmt.Errorf("call target %s argument %d is incompatible", expression.Target, index)
			}
			if _, bounded := callee.ParameterMinimums[parameter.Name]; bounded {
				switch argument.Op {
				case "constant":
					if err := validateIntegerConstant(parameter.Type, argument.Value); err != nil {
						return fmt.Errorf("call target %s argument %d: %w", expression.Target, index, err)
					}
				case "variable":
					// Koichiro checks the argument's bound. Emission isolates reads of
					// reassigned bindings from earlier facts.
				default:
					return fmt.Errorf("call target %s argument %d: @invariant requires a fitting integer literal or a guarded binding", expression.Target, index)
				}
			}
		}
	case "owned-new":
		element, ok := ownedScalarElement(expression.Type)
		if !ok || len(expression.Arguments) != 1 || !assignable(element, expression.Arguments[0].Type) {
			return fmt.Errorf("owned-new requires a matching scalar payload")
		}
		if expression.Arguments[0].Op == "constant" && isRuntimeInteger(element) {
			if err := validateIntegerConstant(element, expression.Arguments[0].Value); err != nil {
				return err
			}
		}
	case "owned-read":
		if len(expression.Arguments) != 1 {
			return fmt.Errorf("owned-read requires one owner")
		}
		element, ok := ownedScalarElement(expression.Arguments[0].Type)
		if !ok || element != expression.Type {
			return fmt.Errorf("owned-read result must match scalar payload")
		}
	case "owned-write":
		return validateOwnedWrite(expression)
	case "intrinsic":
		if _, exists := intrinsics[expression.Intrinsic]; !exists {
			return fmt.Errorf("intrinsic %s is not declared by the module", expression.Intrinsic)
		}
		if expression.Intrinsic != CPPMoveIntrinsic || len(expression.Arguments) != 1 || expression.Arguments[0].Type != expression.Type || !validFunctionType(expression.Type, functionTypeParameters(function)) {
			return fmt.Errorf("intrinsic %s has an incompatible signature", expression.Intrinsic)
		}
	default:
		return fmt.Errorf("expression operation %s is unsupported", expression.Op)
	}
	return nil
}

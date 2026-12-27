package kir

import (
	"fmt"
	"maps"
)

// The result means that this block cannot fall through. Outside any loop the
// admitted terminators are return and trap; within loops it may also be a jump.
// A loop consumes its body's termination and always keeps a possible exit.
func validateStatements(function Function, statements []Statement, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic, requireReturn, inLoop, inSwitch bool) (bool, error) {
	return validateStatementBlock(function, statements, scope, functions, intrinsics, requireReturn, inLoop, inSwitch, cppScalarFlow{})
}

func validateStatementBlock(function Function, statements []Statement, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic, requireReturn, inLoop, inSwitch bool, inherited cppScalarFlow) (bool, error) {
	if requireReturn && len(statements) == 0 {
		return false, fmt.Errorf("KIR function %s has an empty body", function.Name)
	}
	flow := inherited
	flow.live = maps.Clone(inherited.live)
	terminated := false
	for index, statement := range statements {
		context := fmt.Sprintf("KIR function %s statement %d", function.Name, index)
		if statement.Destructor && (index == 0 || !validLocalDestructor(statements[index-1], statement, functions)) {
			return false, fmt.Errorf("%s: destructor requires a fresh scalar record and its matching cleanup", context)
		}
		if statement.CPPAlias != "" {
			if err := validateCPPLocalAlias(statement); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
		}
		if statement.ReadOnly && statement.Op != "declare" {
			return false, fmt.Errorf("%s readOnly requires a declaration", context)
		}
		if statement.MaintainsInvariant && statement.Op != "assign" {
			return false, fmt.Errorf("%s @maintains requires a simple assignment", context)
		}
		if statement.KoichiroCopy && !validKoichiroBoxCopy(statement) {
			return false, fmt.Errorf("%s @copy requires a Box declaration initialized from a matching Box", context)
		}
		if statement.KoichiroMem && !validKoichiroBoxMem(statement) {
			return false, fmt.Errorf("%s @mem requires a declaration initialized with box(...)", context)
		}
		if statement.KoichiroEscapes && (!validKoichiroBoxAllocation(statement) || statement.KoichiroMem || statement.KoichiroAllocator) {
			return false, fmt.Errorf("%s @escapes requires a single local declaration initialized with box(...)", context)
		}
		if statement.KoichiroAllocator && (!validKoichiroBoxAllocation(statement) || statement.KoichiroMem) {
			return false, fmt.Errorf("%s @allocator requires a declaration initialized with box(...)", context)
		}
		if statement.KoichiroMove && !validKoichiroBoxMove(statement) {
			return false, fmt.Errorf("%s @move requires a matching Box variable distinct from its destination", context)
		}
		if statement.KoichiroAdopts && (statement.KoichiroGotoFinally || !validFreshBoxInsertion(statement, "dynamic-box-push", 2)) {
			return false, fmt.Errorf("%s @adopts requires a push of a freshly constructed Box", context)
		}
		if statement.KoichiroGotoFinally && !validFreshBoxInsertion(statement, "dynamic-box-insert", 3) {
			return false, fmt.Errorf("%s @goto_finally requires an indexed insertion of a freshly constructed Box", context)
		}
		if statement.KoichiroGotoNoreturn && !validKoichiroTerminal(statement) {
			return false, fmt.Errorf("%s @goto_noreturn requires trap() or a standalone assert(...)", context)
		}
		if statement.KoichiroVariant {
			if _, ok := koichiroVariantPayload(statement); !ok {
				return false, fmt.Errorf("%s @variant requires a single local declaration initialized by a scalar Array read", context)
			}
		}
		if statement.KoichiroArena || statement.KoichiroArenaAlloc {
			if _, ok := koichiroArrayArenaPayload(statement); !ok {
				return false, fmt.Errorf("%s Koichiro arena annotations require one numeric Array literal declaration", context)
			}
		}
		if len(statement.Post) != 0 && statement.Op != "for" {
			return false, fmt.Errorf("%s: post requires a for loop", context)
		}
		if err := validateLoopBodyStart(statement); err != nil {
			return false, fmt.Errorf("%s: %w", context, err)
		}
		if len(statement.Path) != 0 && statement.Op != "value-set" && statement.Op != "value-update" {
			return false, fmt.Errorf("%s mixed path requires a value write", context)
		}
		if len(statement.Fields) != 0 && statement.Op != "record-set" {
			return false, fmt.Errorf("%s field path requires record-set", context)
		}
		if terminated {
			return false, fmt.Errorf("%s follows return or loop jump", context)
		}
		if statement.Op != "try" && statement.Op != "block" && statement.Op != "while" && statement.Op != "for" && len(statement.Body) != 0 {
			return false, fmt.Errorf("%s has a block body on a non-block operation", context)
		}
		if statement.Op != "switch" && len(statement.Cases) != 0 {
			return false, fmt.Errorf("%s cases require a switch", context)
		}
		if (statement.Index != nil || len(statement.Indices) != 0) && statement.Op != "array-set" && statement.Op != "array-update" {
			return false, fmt.Errorf("%s index requires an array write", context)
		}
		if statement.Operator != "" && statement.Op != "array-update" && statement.Op != "value-update" {
			return false, fmt.Errorf("%s operator requires array-update", context)
		}
		if err := flow.check(statement, functions); err != nil {
			return false, fmt.Errorf("%s: %w", context, err)
		}
		switch statement.Op {
		case "cpp-delete":
			delete(scope, statement.Name)
			delete(flow.live, statement.Name)
		case "defer":
			if err := validateDeferredCall(function, statement, scope, functions, intrinsics); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
		case "throw":
			if statement.Name != "" || statement.Type != "" || statement.Value == nil || statement.Value.Type != TypeI64 || statement.Condition != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return false, fmt.Errorf("%s throw requires one int64 error code", context)
			}
			if err := validateExpression(function, *statement.Value, scope, functions, intrinsics); err != nil {
				return false, err
			}
			terminated = true
		case "try":
			var err error
			terminated, err = validateTry(function, statement, scope, functions, intrinsics, inLoop, inSwitch)
			if err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
		case "trap":
			if err := validateTrap(statement); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
			terminated = true
		case "value-set", "value-update":
			if err := validateValueWrite(function, statement, scope, functions, intrinsics); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
		case "record-set":
			if err := validateRecordSet(function, statement, scope, functions, intrinsics); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
		case "array-set", "array-update":
			if err := validateArraySet(function, statement, scope, functions, intrinsics); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
		case "switch":
			var err error
			terminated, err = validateSwitch(function, statement, scope, functions, intrinsics, inLoop)
			if err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
		case "break", "continue":
			if !inLoop && !(statement.Op == "break" && inSwitch) {
				return false, fmt.Errorf("%s %s requires an enclosing loop", context, statement.Op)
			}
			if statement.Name != "" || statement.Type != "" || statement.Value != nil || statement.Condition != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return false, fmt.Errorf("%s loop jump contains unrelated fields", context)
			}
			terminated = true
		case "while", "for":
			if statement.Name != "" || statement.Type != "" || statement.Value != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return false, fmt.Errorf("%s %s contains unrelated fields", context, statement.Op)
			}
			if statement.Condition == nil || !isBoolean(statement.Condition.Type) {
				return false, fmt.Errorf("%s %s condition must be boolean", context, statement.Op)
			}
			entry := flow.enterLoop()
			if len(statement.Post) != 0 {
				if err := validateForPost(function, statement.Post, scope, functions, intrinsics, entry); err != nil {
					return false, fmt.Errorf("%s for update: %w", context, err)
				}
			}
			if err := validateLoopValues(function, statement, borrowedControlValueType); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
			if err := validateExpression(function, *statement.Condition, scope, functions, intrinsics); err != nil {
				return false, fmt.Errorf("%s condition: %w", context, err)
			}
			bodyScope := copyScope(scope)
			stops, err := validateStatementBlock(function, statement.Body, bodyScope, functions, intrinsics, false, true, false, entry)
			if err != nil {
				return false, err
			}
			if !stops {
				if err := entry.loopEntry.checkBackedge(bodyScope); err != nil {
					return false, fmt.Errorf("%s: %w", context, err)
				}
			}
			// Conservatively require a return after the loop: the condition
			// may be false initially, even when every body path returns.
		case "discard":
			if statement.Name != "" || statement.Type != "" || statement.Value == nil || statement.Condition != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return false, fmt.Errorf("%s has invalid discard", context)
			}
			if err := validateDiscardOwner(*statement.Value); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
			if err := validateDiscardContract(*statement.Value, functions); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
			_, parameter := parameterTypeName(statement.Value.Type)
			copyableParameter := parameter && genericCopyValueType(function, statement.Value.Type)
			if !copyableParameter && statement.Value.Type != TypeString && !isNativeEnum(statement.Value.Type) && !isNativeStruct(statement.Value.Type) && !isRuntimeType(statement.Value.Type) && !isComplex(statement.Value.Type) && !synchronizedCapability(statement.Value.Type) && !isSharedHandle(statement.Value.Type) && !isTask(statement.Value.Type) && !isOwnedScalar(statement.Value.Type) && !isNativeObject(statement.Value.Type) && !isBoundedBox(statement.Value.Type) && !isScalarRef(statement.Value.Type) && !isDynamicArray(statement.Value.Type) && !isMap(statement.Value.Type) && !isArray(statement.Value.Type) && !isRecord(statement.Value.Type) && !isFunctionValue(statement.Value.Type) && !(statement.Value.Type == TypeVoid && (statement.Value.Op == "call" || statement.Value.Op == "indirect-call" || statement.Value.Op == "optional-call" || statement.Value.Op == "array-forEach" || statement.Value.Op == "borrowed-array-forEach" || statement.Value.Op == "dynamic-box-for-each" || statement.Value.Op == "dynamic-box-swap-storage" || statement.Value.Op == "owned-write" || atomicVoidOperation(statement.Value.Op) || statement.Value.Op == "mmio-write" || statement.Value.Op == "native-union-write" || nativeStructWrite(statement.Value.Op) || nativeViewOperation(statement.Value.Op))) {
				return false, fmt.Errorf("%s discard requires a concrete scalar or void call", context)
			}
			if err := validateExpression(function, *statement.Value, scope, functions, intrinsics); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
		case "block":
			if statement.Name != "" || statement.Type != "" || statement.Value != nil || statement.Condition != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return false, fmt.Errorf("%s block contains unrelated fields", context)
			}
			var err error
			inner := copyScope(scope)
			terminated, err = validateStatementBlock(function, statement.Body, inner, functions, intrinsics, false, inLoop, inSwitch, flow)
			if err == nil {
				err = flow.live.join(scope, inner, nil, terminated, true)
			}
			if err != nil {
				return false, err
			}
		case "declare":
			if isScalarRef(statement.Type) && (statement.Value == nil || !statement.ReadOnly) {
				return false, fmt.Errorf("%s Ref locals require initialized read-only bindings", context)
			}
			if statement.Condition != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return false, fmt.Errorf("%s declaration contains control-flow fields", context)
			}
			if statement.Name == "" || !validFunctionType(statement.Type, functionTypeParameters(function)) {
				return false, fmt.Errorf("%s has invalid declaration", context)
			}
			if isMoveOnly(statement.Type) && statement.Value == nil {
				return false, fmt.Errorf("%s owner requires initialization", context)
			}
			if _, exists := scope[statement.Name]; exists || inherited.live[statement.Name] || flow.loopEntry[statement.Name] {
				return false, fmt.Errorf("%s redeclares %s", context, statement.Name)
			}
			if statement.Value != nil {
				if err := validateExpression(function, *statement.Value, scope, functions, intrinsics); err != nil {
					return false, fmt.Errorf("%s: %w", context, err)
				}
				if !assignable(statement.Type, statement.Value.Type) {
					return false, fmt.Errorf("%s cannot initialize %s from %s", context, statement.Type, statement.Value.Type)
				}
			}
			scope[statement.Name] = statement.Type
			if statement.CPPAlias == cppScalarNew {
				if function.Throws {
					return false, fmt.Errorf("%s: new requires a nonthrowing function", context)
				}
				if flow.live == nil {
					flow.live = make(cppScalarOwners)
				}
				flow.live[statement.Name] = true
			}
		case "assign":
			if isScalarRef(statement.Type) {
				return false, fmt.Errorf("%s Ref rebinding requires lifetime joins and is not supported", context)
			}
			if statement.Condition != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return false, fmt.Errorf("%s assignment contains control-flow fields", context)
			}
			target, exists := scope[statement.Name]
			if !exists || statement.Value == nil || statement.Type != target {
				return false, fmt.Errorf("%s has invalid assignment target %s", context, statement.Name)
			}
			if err := validateExpression(function, *statement.Value, scope, functions, intrinsics); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
			if !assignable(target, statement.Value.Type) {
				return false, fmt.Errorf("%s cannot assign %s to %s", context, statement.Value.Type, target)
			}
			if statement.MaintainsInvariant {
				if err := validateMaintainedAssignment(function, statement); err != nil {
					return false, fmt.Errorf("%s: %w", context, err)
				}
			}
		case "if":
			if statement.Name != "" || statement.Type != "" || statement.Value != nil {
				return false, fmt.Errorf("%s conditional contains scalar fields", context)
			}
			if statement.Condition == nil || !isBoolean(statement.Condition.Type) {
				return false, fmt.Errorf("%s condition must be boolean", context)
			}
			if err := validateExpression(function, *statement.Condition, scope, functions, intrinsics); err != nil {
				return false, fmt.Errorf("%s condition: %w", context, err)
			}
			left, right := copyScope(scope), copyScope(scope)
			thenStop, err := validateStatementBlock(function, statement.Then, left, functions, intrinsics, false, inLoop, inSwitch, flow)
			if err != nil {
				return false, err
			}
			elseStop, err := validateStatementBlock(function, statement.Else, right, functions, intrinsics, false, inLoop, inSwitch, flow)
			if err != nil {
				return false, err
			}
			if err := flow.live.join(scope, left, right, thenStop, elseStop); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
			terminated = thenStop && elseStop
		case "return":
			if statement.Name != "" || statement.Type != "" || statement.Condition != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return false, fmt.Errorf("%s return contains unrelated fields", context)
			}
			if function.Result == TypeVoid {
				if index != len(statements)-1 || statement.Value != nil {
					return false, fmt.Errorf("%s void return must be final without a value", context)
				}
				terminated = true
				continue
			}
			if index != len(statements)-1 || statement.Value == nil {
				return false, fmt.Errorf("%s return must be final and contain a value", context)
			}
			if err := validateExpression(function, *statement.Value, scope, functions, intrinsics); err != nil {
				return false, fmt.Errorf("%s: %w", context, err)
			}
			if !assignable(function.Result, statement.Value.Type) {
				return false, fmt.Errorf("%s cannot return %s as %s", context, statement.Value.Type, function.Result)
			}
			terminated = true
		default:
			return false, fmt.Errorf("%s operation %s is unsupported", context, statement.Op)
		}
	}
	for name := range flow.live {
		if !inherited.live[name] {
			return false, fmt.Errorf("KIR function %s: missing delete for new scalar %s", function.Name, name)
		}
	}
	if requireReturn && !terminated {
		return false, fmt.Errorf("KIR function %s lacks a final return", function.Name)
	}
	return terminated, nil
}

// Without a function's constraint context, keep conservative loop validation.
func validateScalarLoop(statement Statement) error {
	return validateFunctionScalarLoop(Function{}, statement)
}

func validateFunctionScalarLoop(function Function, statement Statement) error {
	return validateLoopValues(function, statement, scalarLoopValueType)
}

func validateLoopValues(function Function, statement Statement, valueType func(Function, Type) bool) error {
	return validateControlValues(function, statement, valueType, statement.Op)
}

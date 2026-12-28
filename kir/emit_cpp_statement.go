package kir

import (
	"fmt"
	"maps"
	"strings"
)

func emitCPPStatements(function Function, statements []Statement, bindings map[string]string, bindingTypes map[string]Type, functions map[string]Function, localIndex *int, indent int, foreignEffects map[string]bool, proof cppContractProof) (string, error) {
	return emitCPPStatementBlock(function, statements, bindings, bindingTypes, functions, localIndex, indent, foreignEffects, proof, nil)
}

func emitCPPStatementBlock(function Function, statements []Statement, bindings map[string]string, bindingTypes map[string]Type, functions map[string]Function, localIndex *int, indent int, foreignEffects map[string]bool, proof cppContractProof, rawOwners cppAllocations) (string, error) {
	statements = cppFoldSequenceFallback(function, statements)
	statements = cppFoldStringCopyAppend(statements)
	if !proof.equalityGuards {
		statements = cppFoldTerminalBoxMove(statements)
	}
	var output strings.Builder
	padding := strings.Repeat("  ", indent)
	var forInit string
	projectionMoves := cppProjectionMoves(statements)
	reads := cppContractReads(bindings, bindingTypes, proof.writes)
	for statementIndex, statement := range statements {
		writeCPPSourceLine(&output, function.SourceFile, statement.SourceLine, statement.SourceColumn)
		if statement.Op == "assign" || statement.Op == "record-set" || statement.Op == "value-set" {
			update, err := emitCPPStagedAppend(statement, function, bindings, reads, functions, foreignEffects, padding)
			if err == nil && update == "" {
				update, err = emitCPPDynamicWriteAssignment(statement, function, bindings, reads, functions, foreignEffects, padding)
			}
			if err != nil {
				return "", err
			}
			if update != "" {
				output.WriteString(update)
				continue
			}
		}
		switch statement.Op {
		case "defer":
			code, err := emitCPPDeferredCall(statement, reads, functions, localIndex, indent, foreignEffects)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "throw":
			value, err := emitCPPExpressionWithEffects(*statement.Value, reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + "throw kir_source_error{" + value + "};\n")
		case "try":
			code, err := emitCPPTry(function, statement, bindings, bindingTypes, functions, localIndex, indent, foreignEffects, proof)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "trap":
			if statement.KoichiroGotoNoreturn {
				output.WriteString(emitCPPKoichiroTerminal(function.Symbol, localIndex, padding))
			} else {
				output.WriteString(padding + "kir_trap();\n")
			}
		case "value-set", "value-update":
			code, err := emitCPPValueWrite(statement, reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + code + "\n")
		case "record-set":
			path, typ, _ := recordPath(statement.Type, statement.Fields)
			value, err := emitCPPExpressionWithEffects(*statement.Value, reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			if isOwnedRecord(statement.Type) && (isOwnedScalar(typ) || isOwnedArray(typ)) {
				output.WriteString(padding + emitCPPOwnedFieldReplacement(bindings[statement.Name]+path, typ, *statement.Value, value) + "\n")
				continue
			}
			output.WriteString(padding + bindings[statement.Name] + path + " = " + cppCoerce(typ, statement.Value.Type, value) + ";\n")
		case "array-update":
			code, err := emitCPPArrayUpdate(statement, reads, functions, foreignEffects, padding)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "array-set":
			code, err := emitCPPArraySet(statement, reads, functions, foreignEffects, padding)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "switch":
			code, err := emitCPPSwitch(function, statement, bindings, bindingTypes, functions, localIndex, indent, foreignEffects, proof)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "break", "continue":
			output.WriteString(padding + statement.Op + ";\n")
		case "while", "for":
			condition, err := emitCPPExpressionWithEffects(proof.guard(*statement.Condition), reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			body, err := emitCPPStatementBlock(function, statement.Body, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1, foreignEffects, proof, maps.Clone(rawOwners))
			if err != nil {
				return "", err
			}
			condition = cppControlCondition(*statement.Condition, condition)
			if statement.Op == "for" {
				post, err := emitCPPForPost(function, statement.Post, bindings, bindingTypes, reads, functions, localIndex, indent, foreignEffects, proof)
				if err != nil {
					return "", err
				}
				output.WriteString(padding + "for (" + forInit + "; " + condition + "; " + post + ") {\n" + body + padding + "}\n")
			} else if statement.KoichiroGotoBackward {
				output.WriteString(cppKoichiroBackwardLoop(padding, condition, body))
			} else {
				output.WriteString(padding + "while (" + condition + ") {\n" + body + padding + "}\n")
			}
		case "discard":
			if statement.KoichiroGotoNoreturn {
				condition, err := emitCPPExpressionWithEffects(statement.Value.Arguments[0], reads, functions, foreignEffects)
				if err != nil {
					return "", err
				}
				output.WriteString(padding + "if (!(" + condition + ")) {\n")
				output.WriteString(emitCPPKoichiroTerminal(function.Symbol, localIndex, padding+"  "))
				output.WriteString(padding + "}\n")
				continue
			}
			value, err := emitCPPStatementValue(statement, *statement.Value, reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			if statement.Value.Op == "native-union-write" || nativeStructWrite(statement.Value.Op) {
				output.WriteString(padding + value + ";\n")
			} else {
				output.WriteString(padding + "(void)(" + value + ");\n")
			}
		case "block":
			body, err := emitCPPStatementBlock(function, statement.Body, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1, foreignEffects, proof, rawOwners)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + "{\n" + body + padding + "}\n")
		case "cpp-delete":
			owner, ok := rawOwners[statement.Name]
			if !ok {
				return "", fmt.Errorf("missing native allocation for delete %s", statement.Name)
			}
			output.WriteString(padding + "delete " + owner.name + ";\n")
			delete(rawOwners, statement.Name)
		case "declare":
			name := fmt.Sprintf("l%d", *localIndex)
			*localIndex++
			if statement.CPPAlias == cppScalarNew {
				initial, err := emitCPPStatementValue(statement, *statement.Value, reads, functions, foreignEffects)
				if err != nil {
					return "", err
				}
				typ := cppType(statement.Type)
				rawOwners.writeNew(&output, padding, typ, name, initial)
				if rawOwners == nil {
					rawOwners = make(cppAllocations)
				}
				rawOwners[statement.Name] = cppAllocation{name: name, ordinal: *localIndex}
				bindings[statement.Name] = "(*" + name + ")"
				bindingTypes[statement.Name] = statement.Type
				reads[statement.Name] = bindings[statement.Name]
				continue
			}
			if statement.CPPAlias != "" {
				prefix, storage, err := emitCPPLocalStorage(statement, name, padding, bindings, functions, foreignEffects)
				if err != nil {
					return "", err
				}
				declaration, lvalue := emitCPPLocalAlias(statement, name, storage)
				output.WriteString(prefix + padding + "[[maybe_unused]] " + declaration + "\n")
				bindings[statement.Name] = lvalue
				bindingTypes[statement.Name] = statement.Type
				reads[statement.Name] = lvalue
				continue
			}
			bindings[statement.Name] = name
			bindingTypes[statement.Name] = statement.Type
			reads[statement.Name] = cppContractRead(name, statement.Type, proof.writes[statement.Name])
			if fields, ok := NativeUnionFields(statement.Type); ok &&
				(statement.Value == nil || statement.Value.Op == "native-union-value-init" ||
					statement.Value.Op == "native-union-new") {
				output.WriteString(padding + "[[maybe_unused]] " + cppType(statement.Type) + " " + name + ";\n")
				if statement.Value == nil {
					continue
				}
				// Start the scalar member's lifetime directly. Aggregate initialization
				// may clear padding with memset, including for named over-aligned values.
				member, value := fields[0].Name, "0"
				if statement.Value.Op == "native-union-new" {
					member = statement.Value.Name
					var err error
					value, err = emitCPPStatementValue(statement, statement.Value.Arguments[0], reads, functions, foreignEffects)
					if err != nil {
						return "", err
					}
				} else if fields[0].Type == TypeBool {
					value = "false"
				} else if isNativeEnum(fields[0].Type) {
					value = cppType(fields[0].Type) + "{}"
				}
				output.WriteString(padding + name + "." + member + " = " + value + ";\n")
				continue
			}
			value := cppType(statement.Type) + "(0)"
			if isArray(statement.Type) || isRecord(statement.Type) {
				value = cppType(statement.Type) + "{}"
			}
			if statement.Value != nil {
				initializer := *statement.Value
				if statement.KoichiroCopy {
					initializer = initializer.Arguments[0].Arguments[0]
				}
				if statement.KoichiroMem || statement.KoichiroAllocator || statement.KoichiroEscapes {
					initializer = initializer.Arguments[0]
				}
				var generated string
				// An arena declaration must reach emitCPPStatementValue even if
				// the same literal could otherwise initialize a vector directly.
				if !statement.KoichiroArena && !statement.KoichiroArenaAlloc &&
					initializer.Type == statement.Type && !(statementIndex == 0 && cppScopedForInitializer(statements)) {
					if !function.Throws && cppScalarVectorLiteral(initializer) {
						var err error
						generated, err = cppVectorLocal(initializer, reads, functions, foreignEffects)
						if err != nil {
							return "", err
						}
					} else if cppDirectOverflow(initializer) {
						var err error
						generated, err = cppOverflowLocal(&output, padding, name, initializer, reads, functions, foreignEffects)
						if err != nil {
							return "", err
						}
					} else {
						generated = cppIntegerLocal(&output, padding, name, initializer, bindings, reads)
					}
				}
				if generated == "" {
					var err error
					generated, err = emitCPPStatementValue(statement, initializer, reads, functions, foreignEffects)
					if err != nil {
						return "", err
					}
				}
				if statement.KoichiroCopy {
					generated = "(" + generated + ").kir_checked_box_copy()"
				}
				if statement.KoichiroMem || statement.KoichiroAllocator || statement.KoichiroEscapes {
					element, _ := ownedScalarElement(statement.Type)
					payload := cppCoerce(element, initializer.Type, generated)
					factory := cppType(statement.Type) + "::kir_checked_box_allocate"
					switch {
					case statement.KoichiroAllocator:
						factory = cppType(statement.Type) + "::kir_checked_box_family"
					case statement.KoichiroEscapes:
						factory = "kir_box_from_escape_" + boxAdoptionID(element)
					}
					generated = factory + "(" + payload + ")"
				}
				if projectionMoves[statementIndex] {
					generated = "std::move(" + generated + ")"
				}
				value = cppCoerce(statement.Type, statement.Value.Type, generated)
				if isMoveOnly(statement.Type) && statement.Value.Op == "variable" {
					value = "std::move(" + value + ")"
				}
			}
			// Source bindings (including destructured loop elements) may be
			// intentionally unused. Preserve initialization and RAII lifetime;
			// make that intent explicit, as for generated function parameters.
			if len(statement.KoichiroCalls) != 0 {
				output.WriteString(padding + cppCallTargetsComment(statement.KoichiroCalls) + "\n")
			}
			declarationType := cppType(statement.Type)
			if statement.ReadOnly && isNativeStruct(statement.Type) {
				declarationType = "const " + declarationType
			}
			declaration := "[[maybe_unused]] " + declarationType + " " + name + " = " + value
			if statementIndex == 0 && cppScopedForInitializer(statements) {
				forInit = declaration
				continue
			}
			output.WriteString(padding + declaration + ";")
			if statement.KoichiroMove {
				output.WriteString(" // @move")
			}
			output.WriteByte('\n')
		case "assign":
			assignment, err := emitCPPAssignment(statement, function, bindings, bindingTypes, reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + assignment + ";")
			if statement.MaintainsInvariant {
				output.WriteString(" // @maintains")
			}
			if statement.KoichiroMove {
				output.WriteString(" // @move")
			}
			output.WriteByte('\n')
		case "if":
			condition, err := emitCPPExpressionWithEffects(proof.guard(*statement.Condition), reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			condition = cppControlCondition(*statement.Condition, condition)
			output.WriteString(padding + "if (" + condition + ") {\n")
			left := maps.Clone(rawOwners)
			thenBody, err := emitCPPStatementBlock(function, statement.Then, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1, foreignEffects, proof, left)
			if err != nil {
				return "", err
			}
			output.WriteString(thenBody)
			output.WriteString(padding + "}")
			if len(statement.Else) != 0 {
				output.WriteString(" else {\n")
				right := maps.Clone(rawOwners)
				elseBody, err := emitCPPStatementBlock(function, statement.Else, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1, foreignEffects, proof, right)
				if err != nil {
					return "", err
				}
				rawOwners.merge(statement, left, right)
				output.WriteString(elseBody)
				output.WriteString(padding + "}")
			}
			output.WriteByte('\n')
		case "return":
			if statement.Value == nil {
				output.WriteString(padding + "return;\n")
				continue
			}
			result := cppReturnSpread(cppTextExpression(*statement.Value, functions), function)
			update, err := emitCPPReturnSpreadUpdate(result, function, reads, functions, foreignEffects, padding)
			if err != nil {
				return "", err
			}
			if update != "" {
				output.WriteString(update)
				continue
			}
			returnBindings := cppReturnValueBindings(result, function, reads)
			returnBindings = cppTextReturnBindings(result, function, returnBindings)
			value, err := emitCPPExpressionWithEffects(result, returnBindings, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			value = cppCoerce(function.Result, statement.Value.Type, value)
			if cppAggregateAliasResult(function, result) {
				value = cppType(function.Result) + "{" + value + "}"
			}
			var resultLocal string
			if function.KoichiroOwnsResult && statement.Value.Op != "variable" {
				// Koichiro tracks the named RAII result through the return.
				resultLocal = "kir_owned_result"
			} else if result.Op == "record-new" && cppHeapStorageValue(result.Type) && !isMoveOnly(result.Type) {
				// Clang 14 can fail during constant evaluation of a return
				// expression containing nested container constructors.
				// Keep the entire construction in a single initializer.
				resultLocal = "kir_record_result"
			}
			if resultLocal != "" {
				name := fmt.Sprintf("%s_%d", resultLocal, *localIndex)
				*localIndex++
				output.WriteString(padding + cppType(function.Result) + " " + name + " = " + value + ";\n")
				value = name
			}
			output.WriteString(padding + "return " + value + ";\n")
		}
	}
	if output.Len() != 0 {
		writeCPPSourceLine(&output, function.SourceFile, 0, 0)
	}
	return output.String(), nil
}

package kir

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"slices"
	"strings"
)

// EmitCPP emits the native C++20 lowering of a checked KIR module. Functions
// marked ExportC retain a stable C ABI while internal calls remain ordinary
// C++ calls.
func EmitCPP(module Module) ([]byte, error) {
	if module.Library {
		artifact, err := EmitLibrary(module, BackendCPP, module.Name)
		return artifact.Source, err
	}
	code, err := emitCPPModule(module, false)
	if err != nil {
		return nil, err
	}
	return appendSourceKoichiroChecks(module, code)
}

func emitCPPModule(module Module, freestanding bool) ([]byte, error) {
	return emitOwnedCPPModule(InferOwnership(module), freestanding)
}

// Library wrappers and their private functions must use the same parameter modes.
func emitOwnedCPPModule(module Module, freestanding bool) ([]byte, error) {
	if err := Validate(module); err != nil {
		return nil, err
	}
	if err := validateTarget(module, BackendCPP); err != nil {
		return nil, err
	}
	if !freestanding && module.UsesMMIO() {
		return nil, fmt.Errorf("MMIO requires a checked freestanding object build")
	}
	module = cppBorrowReadOnlyRecords(module)
	module = cppBorrowReadOnlyStrings(module)
	functions := functionMap(module)
	foreignEffects := foreignStatefulFunctions(functions)
	verifiedHeaders, err := cppVerifiedHeaderSnapshots(module)
	if err != nil {
		return nil, err
	}
	headerCode := func(header string) string {
		if adapter, ok := module.NativeAdapters[header]; ok {
			return "// Generated C adapter: " + header + "\n" + adapter + "\n"
		}
		if snapshot, ok := verifiedHeaders[header]; ok {
			return "// Frozen Koichiro-checked header: " + header + "\n" + snapshot + "\n"
		}
		return "#include \"" + header + "\"\n"
	}
	var output strings.Builder
	output.WriteString(koichirochecks.TerminalMacroGuard)
	output.WriteString(cppPrelude)
	if module.hasKoichiroStatement(func(s Statement) bool { return s.CPPAlias == cppScalarNew }) {
		if freestanding {
			return nil, fmt.Errorf("scalar new requires hosted C++")
		}
		output.WriteString("#include <new>\n#include <exception>\n")
	}
	output.WriteString(cppBooleanBitCastGuard(module))
	if moduleUsesType(module, isTaggedUnion) {
		output.WriteString(cppTaggedUnionCarrier)
	}
	if module.UsesMMIO() {
		output.WriteString(emitCPPMMIODeclarations(module))
	}
	if module.UsesAtomics() {
		output.WriteString(cppAtomicPrelude)
	}
	if moduleUsesType(module, isSharedAtomic) {
		output.WriteString(cppSharedAtomicPrelude)
	}
	constraints := cppConstraintsForModule(module)
	recordTypes := moduleRecordTypes(module)
	if constraints.integer || constraints.numeric || constraints.ordered || constraints.comparable || len(recordTypes) != 0 {
		output.WriteString(cppScalarConstraintPrelude)
	}
	if moduleUsesBorrowedArrayAlgorithms(module) {
		output.WriteString("#include <functional>\n")
	}
	output.WriteString(cppNativeEnumHeaders(module, headerCode))
	alignment, conversion := moduleUsesIntegerAlignment(module), moduleUsesIntegerConversion(module)
	overflow := moduleUsesOverflowArithmetic(module)
	if alignment || conversion || overflow {
		output.WriteString(cppIntegerLimitsPrelude)
	}
	if alignment {
		output.WriteString(cppIntegerAlignmentPrelude)
	}
	output.WriteString(cppNumberTheorySupport(module))
	if conversion {
		output.WriteString(cppIntegerConversionPrelude)
	}
	if moduleUsesIntegerSafe(module) {
		output.WriteString(cppIntegerSafePrelude)
	}
	if overflow {
		output.WriteString(cppOverflowPrelude)
	}
	if constraints.ordered {
		output.WriteString(cppOrderedConstraint(module))
	}
	if moduleUsesDeferredCalls(module) {
		output.WriteString(cppDeferredCallPrelude)
	}
	if moduleUsesSourceErrors(module) {
		output.WriteString(cppSourceErrorPrelude)
	}
	if moduleCallsThrowingNative(module) {
		output.WriteString(cppNativeExceptionPrelude)
	}
	if moduleUsesType(module, isChannel) {
		output.WriteString(cppChannelPrelude)
	}
	if moduleUsesType(module, isTask) {
		output.WriteString(cppTaskPrelude)
	}
	if moduleUsesBoundedBoxes(module) {
		output.WriteString(cppBoundedBoxPrelude(*module.BoxSlots))
	}
	usesFloating := moduleUsesFloating(module) || constraints.numeric
	if usesFloating {
		output.WriteString(cppFloatingPrelude)
		output.WriteString(cppFloatingIntegerPrelude)
	}
	if usesFloating || moduleUsesGenericMinMax(module) {
		output.WriteString(cppFloatingMinMaxPrelude)
	}
	if constraints.numeric {
		output.WriteString(cppNumericConstraintPrelude)
	}
	complexValues := moduleUsesType(module, isComplex)
	if complexValues {
		output.WriteString(cppComplexPrelude)
	}
	if usesNativeViews(module) {
		output.WriteString(cppNativeViewPrelude)
	}
	console := consoleUsage(module)
	if len(console) != 0 {
		output.WriteString("#include <cstdio>\n")
	}
	if console["console-write-values"] {
		output.WriteString(cppConsoleValuesPrelude)
	}
	if console["console-read-byte"] {
		output.WriteString(cppConsoleReadBytePrelude)
	}
	stringsUsed := moduleUsesStrings(module)
	if stringsUsed {
		output.WriteString(cppStringPrelude)
		if console["console-write"] {
			output.WriteString(cppConsolePrelude)
		}
		if console["console-read-line"] {
			output.WriteString(cppConsoleReadLinePrelude)
		}
		textProcessing := moduleUsesTextProcessing(module)
		utf8, utf8Split := textUTF8Usage(module)
		output.WriteString(cppReplacementHelpers(module, functions, utf8))
		if textProcessing || utf8Split {
			output.WriteString(cppTextSplitPrelude)
		}
		if textProcessing {
			output.WriteString(cppTextProcessingPrelude)
		}
		if moduleUsesTextTransforms(module) {
			output.WriteString(cppTextTransformsPrelude)
		}
		if utf8 {
			output.WriteString(cppTextUTF8Prelude)
		}
		if utf8Split {
			output.WriteString(cppTextUTF8SplitPrelude)
		}
		if moduleUsesTextHex(module) {
			output.WriteString(cppTextHexPrelude)
		}
		if moduleUsesTextBase64(module) {
			output.WriteString(cppTextBase64Prelude)
		}
		if moduleUsesTextSizing(module) {
			output.WriteString(cppTextSizingPrelude)
		}
		output.WriteString(cppStringIntegerPrelude)
	}
	output.WriteString(cppPointerWidthContract(module.PointerBits))
	output.WriteString(cppDataModelContract(module.DataModel))
	arrays := moduleUsesArrays(module)
	if arrays {
		output.WriteString(cppArrayPrelude)
		output.WriteString(cppFixedArrayAccess(freestanding))
	}
	if moduleUsesSequenceAccess(module) {
		output.WriteString(cppSequenceAccessPrelude)
	}
	if moduleUsesSequenceSnapshots(module) {
		output.WriteString(cppSequenceSnapshotPrelude)
	}
	if moduleUsesMaps(module) {
		output.WriteString(cppMapPrelude)
	}
	dynamicArrays := moduleUsesDynamicArrays(module)
	arrayRangeEdit := moduleUsesArrayRangeEdit(module)
	if dynamicArrays || arrayRangeEdit {
		output.WriteString(cppArrayRangeBoundsPrelude)
	}
	if arrayRangeEdit {
		output.WriteString(cppArrayRangeEditPrelude)
	}
	if dynamicArrays {
		output.WriteString(cppDynamicArrayPrelude)
		output.WriteString(cppDynamicCollectionPrelude)
	}
	readAll := console["console-read-all-bytes"] || console["console-read-all-text"]
	if console["console-read-bytes"] || readAll {
		output.WriteString(cppConsoleFillBytesPrelude)
	}
	if console["console-read-bytes"] {
		output.WriteString(cppConsoleReadBytesPrelude)
	}
	if readAll {
		output.WriteString(cppConsoleReadAllPrelude)
	}
	if console["console-write-bytes"] {
		output.WriteString(cppConsoleWriteBytesPrelude)
	}
	if dynamicArrays && moduleUsesArraySegments(module) {
		output.WriteString(cppArraySegmentsPrelude)
	}
	if dynamicArrays && moduleUsesArraySets(module) {
		output.WriteString("#include <unordered_set>\n")
	}
	adoptionTypes := module.koichiroBoxAdoptionTypes()
	finallyTypes := module.koichiroBoxFinallyTypes()
	escapeTypes := module.koichiroBoxEscapeTypes()
	adoptsPayload := len(adoptionTypes) != 0 || len(finallyTypes) != 0 || len(escapeTypes) != 0
	// Hosted adapters can use allocation primitives independently of Box.
	// Do not introduce unrelated storage into file-wide lock analysis.
	if module.Memory == MemoryHosted {
		output.WriteString("#include <memory>\n#include <new>\n")
	}
	if module.Memory == MemoryHosted && moduleUsesType(module, isOwnedScalar) {
		copyBoxes := module.HasKoichiroBoxCopy()
		allocateBoxes := module.HasKoichiroBoxMem()
		allocatorFamily := module.HasKoichiroBoxAllocator()
		freesBoxes := module.KoichiroFreesCount() != 0
		if allocatorFamily {
			output.WriteString(cppKoichiroBoxAllocator)
		}
		if freesBoxes {
			output.WriteString(cppKoichiroBoxFreeSink)
		}
		moves, owns := module.KoichiroOwnershipContractCounts()
		if moves != 0 || owns != 0 || copyBoxes || allocateBoxes || allocatorFamily || freesBoxes || module.HasKoichiroBoxMove() || module.HasKoichiroBoxRAII() || adoptsPayload {
			output.WriteString("// @raii(kir_owned_scalar)\n")
		}
		output.WriteString(cppOwnedPrelude)
		if copyBoxes {
			output.WriteString(cppKoichiroBoxCopy)
		}
		if allocateBoxes {
			output.WriteString(cppKoichiroBoxMem)
		}
		if allocatorFamily {
			output.WriteString(cppKoichiroBoxFamilyFactory)
		}
		if freesBoxes {
			output.WriteString(cppKoichiroBoxFreeMethod)
		}
		if adoptsPayload {
			output.WriteString(cppKoichiroBoxAdoptionFactory)
		}
		if copyBoxes || allocateBoxes || allocatorFamily || adoptsPayload {
			output.WriteString(cppKoichiroBoxAdoption)
		}
		if allocateBoxes {
			output.WriteString(cppKoichiroBoxMemPayload)
		}
		if copyBoxes {
			output.WriteString(cppKoichiroBoxCopyPayload)
		}
		output.WriteString("};\n\n")
		if freesBoxes {
			output.WriteString(cppKoichiroBoxFreeGuard)
		}
	} else if module.Memory == MemoryHosted && moduleUsesType(module, isScalarRef) {
		output.WriteString(cppScalarRefPrelude)
	}
	if moduleUsesType(module, isSharedHandle) {
		output.WriteString(cppSharedBoxPrelude)
	}
	if len(recordTypes) != 0 || constraints.comparable {
		for _, f := range module.Functions {
			if f.Symbol == "kir_records" {
				return nil, fmt.Errorf("function symbol collides with record namespace")
			}
		}
		output.WriteString(emitCPPValueComparability(arrays, stringsUsed, complexValues))
	}
	if len(recordTypes) != 0 {
		output.WriteString(emitCPPRecords(recordTypes))
	}
	headers := map[string]bool{}
	for _, t := range nativeEnumTypes(module) {
		header, _, _, _ := NativeEnumInfo(t)
		headers[header] = true
	}
	if nativeHeaders := nativeObjectHeaders(module); len(nativeHeaders) != 0 {
		output.WriteString(cppNativeObjectPrelude)
		for _, header := range nativeHeaders {
			if !headers[header] {
				output.WriteString(headerCode(header))
			}
			headers[header] = true
		}
		output.WriteString(cppNativeTemplateDefaultChecks(module))
	}
	if hasForeignPassingMode(module, "const-buffer") || hasForeignPassingMode(module, "string-buffer") || hasForeignSpanResult(module) || hasForeignOutBuffer(module) || hasForeignPointerResult(module) {
		output.WriteString("#include <cstddef>\n")
	}
	if foreignTemplateUsesType(module, isArray) || nativeClassTemplateUsesType(module, isArray) {
		output.WriteString("#include <array>\n")
	}
	if foreignTemplateUsesType(module, typeUsesStrings) || nativeClassTemplateUsesType(module, typeUsesStrings) {
		output.WriteString("#include <string>\n")
	}
	if hasForeignPassingMode(module, "string-value") || hasForeignPassingMode(module, "array-value") || hasForeignRvalueArguments(module) || moduleUsesType(module, nativeStringArrayType) {
		output.WriteString("#include <utility>\n")
	}
	if hasForeignPassingMode(module, "const-span") || hasForeignPassingMode(module, "const-span-fixed") || hasForeignPassingMode(module, "array-const-span") || hasForeignPassingMode(module, "array-const-span-fixed") || hasForeignSpanResult(module) || hasForeignInOutSpan(module) {
		output.WriteString("#include <span>\n")
	}
	if hasForeignPassingMode(module, "string-view") || hasForeignPassingMode(module, "string-view-const-ref") || hasForeignViewResult(module) {
		output.WriteString("#include <string_view>\n")
	}
	for _, header := range nativeCStructHeaders(module) {
		if !headers[header] {
			output.WriteString(headerCode(header))
			headers[header] = true
		}
	}
	for _, function := range module.Functions {
		if foreign := function.ForeignCPP; foreign != nil && !headers[foreign.Header] {
			if foreign.LanguageLinkage == "c" {
				output.WriteString("extern \"C\" {\n")
			}
			output.WriteString(headerCode(foreign.Header))
			if foreign.LanguageLinkage == "c" {
				output.WriteString("}\n")
			}
			headers[foreign.Header] = true
		}
	}
	// All headers must be visible before enum operator checks. A later foreign
	// header can introduce an ordinary global or ADL comparison overload.
	output.WriteString(cppNativeEnumGuards(module))
	output.WriteString(koichirochecks.TerminalMacroGuard)
	output.WriteString(emitCPPNativeAggregateTypes(module))
	output.WriteString(emitCPPAggregateBitCastGuards(module))
	for _, payload := range adoptionTypes {
		output.WriteString(cppKoichiroBoxAdoptionHelpers(payload))
	}
	for _, payload := range finallyTypes {
		output.WriteString(cppKoichiroBoxFinallyHelpers(payload))
	}
	for _, payload := range escapeTypes {
		output.WriteString(cppKoichiroBoxEscapeHelpers(payload))
	}
	if payloads := module.koichiroArrayVariantPayloads(); len(payloads) != 0 {
		output.WriteString(cppVariantCarrier)
		for _, payload := range payloads {
			output.WriteString(cppVariantProjection(Type(payload)))
		}
	}
	for _, projection := range module.taggedUnionProjections() {
		output.WriteString(projection.cpp())
	}
	if arenas := module.KoichiroArrayArenas(); len(arenas) != 0 {
		output.WriteString("#include <initializer_list>\n#include <new>\n")
		for _, arena := range arenas {
			output.WriteString(cppKoichiroArrayArena(arena))
		}
	}
	reversalCleanup := cppReversalPrelude(module, &output)
	recordAliases, recordAliasDeclarations := cppRecordSignatureAliases(module.Functions)
	output.WriteString(recordAliasDeclarations)
	for _, function := range module.Functions {
		header, err := cppFunctionHeaderWithRecords(cppInternalFunction(function), recordAliases)
		if err != nil {
			return nil, err
		}
		output.WriteString(header + ";\n")
	}
	output.WriteByte('\n')
	preservesStorage := cppFixedStorageAnalysis(functions)
	hasParameterInvariants := slices.ContainsFunc(module.Functions, Function.hasParameterInvariants)
	for _, function := range module.Functions {
		header, _ := cppFunctionHeaderWithRecords(cppInternalFunction(function), recordAliases)
		bindings := make(map[string]string, len(function.Parameters))
		bindingTypes := make(map[string]Type, len(function.Parameters))
		for index, parameter := range function.Parameters {
			bindings[parameter.Name] = fmt.Sprintf("p%d", index)
			if parameter.cppPointerAlias() {
				bindings[parameter.Name] = fmt.Sprintf("(*p%d)", index)
			}
			bindingTypes[parameter.Name] = parameter.Type
		}
		writeCPPSourceLine(&output, function.SourceFile, function.SourceLine, function.SourceColumn)
		if function.KoichiroReview != "" {
			output.WriteString("// @llm " + function.KoichiroReview + "\n")
		}
		if !freestanding && preservesStorage(function.Symbol) {
			output.WriteString("// @invalidates()\n")
		}
		output.WriteString(cppOwnershipDefinition(function, header) + " {\n")
		writeCPPBoxReleaseGuards(&output, function)
		if function.ForeignCPP != nil {
			output.WriteString(cppForeignBody(function))
			writeCPPSourceLine(&output, function.SourceFile, 0, 0)
			output.WriteString("}\n\n")
			continue
		}
		localIndex := 0
		var proof cppContractProof
		if hasParameterInvariants {
			proof = cppFunctionContractProof(function, functions)
		}
		statements := function.Body
		if hasNativeUnionCopy(statements) {
			statements, err = (nativeUnionCheck{lowerCopies: true, functions: functions}).block(statements, map[string]nativeUnionState{}, nativeUnionTransfers{})
			if err != nil {
				return nil, fmt.Errorf("KIR function %s: %w", function.Name, err)
			}
		}
		if countKoichiroCalls(statements) != 0 {
			statements = cppCallTargetBody(statements, nil)
		}
		if fused := cppFuseTextTail(statements, functions); len(fused) < len(statements) {
			statements = fused
			function.Body = fused
		}
		statements = cppScheduleAliasIndices(function.Parameters, statements)
		body, err := emitCPPStatements(function, statements, bindings, bindingTypes, functions, &localIndex, 1, foreignEffects, proof)
		if err != nil {
			return nil, err
		}
		body = cppSourceErrorBoundary(function, functions, body)
		output.WriteString(body)
		if body == "" {
			writeCPPSourceLine(&output, function.SourceFile, 0, 0)
		}
		output.WriteString("}\n\n")
		if function.ExportC && function.ExportSymbol != "" && function.ExportSymbol != function.Symbol {
			wrapper := function
			wrapper.Symbol = function.ExportSymbol
			wrapper.ExportSymbol = ""
			header, err := cppFunctionHeader(wrapper)
			if err != nil {
				return nil, err
			}
			output.WriteString(header + " {\n  ")
			if function.Result != TypeVoid {
				output.WriteString("return ")
			}
			output.WriteString(function.Symbol + "(")
			for index := range function.Parameters {
				if index != 0 {
					output.WriteString(", ")
				}
				fmt.Fprintf(&output, "p%d", index)
			}
			output.WriteString(");\n}\n\n")
		}
	}
	output.WriteString(reversalCleanup)
	return []byte(output.String()), nil
}

func cppFunctionHeader(function Function) (string, error) {
	return cppFunctionHeaderWithRecords(function, nil)
}

func cppFunctionHeaderWithRecords(function Function, recordAliases map[Type]string) (string, error) {
	name := function.Symbol
	if !isCIdentifier(name) {
		return "", fmt.Errorf("KIR function export symbol %q is not a C++ identifier", name)
	}
	var output strings.Builder
	writeCPPFunctionContracts(&output, function)
	for index, parameter := range function.Parameters {
		// A mutable borrow can update the payload but cannot take ownership.
		borrowedBox := isOwnedScalar(parameter.Type) && (parameter.Ownership == OwnershipBorrow || parameter.Ownership == OwnershipBorrowMut)
		if borrowedBox || function.borrowsStringView(index) || synchronizedCapability(parameter.Type) || isSharedHandle(parameter.Type) || isTask(parameter.Type) {
			fmt.Fprintf(&output, "// @borrows(p%d)\n", index)
		}
	}
	if len(function.TypeParameters) != 0 {
		output.WriteString("template <")
		for index, parameter := range function.TypeParameters {
			if index != 0 {
				output.WriteString(", ")
			}
			if parameter.Constraint == "integer" {
				output.WriteString("kir_integer " + parameter.Name)
			} else if parameter.Constraint == "signedInteger" {
				output.WriteString("kir_signed_integer " + parameter.Name)
			} else if parameter.Constraint == "unsignedInteger" {
				output.WriteString("kir_unsigned_integer " + parameter.Name)
			} else if parameter.Constraint == "comparable" {
				output.WriteString("kir_records::comparable " + parameter.Name)
			} else if parameter.Constraint == "ordered" {
				output.WriteString("kir_ordered " + parameter.Name)
			} else if parameter.Constraint == "number" {
				output.WriteString("kir_number " + parameter.Name)
			} else if parameter.Constraint == "floating" {
				output.WriteString("kir_floating " + parameter.Name)
			} else {
				output.WriteString("typename " + parameter.Name)
			}
		}
		output.WriteString(">\n")
	}
	if function.ExportC {
		output.WriteString("extern \"C\" ")
	}
	if function.MustUseResult {
		output.WriteString("[[nodiscard]] ")
	}
	if !function.ExportC {
		output.WriteString("[[maybe_unused]] static ")
	}
	resultType := recordAliases[function.Result]
	if resultType == "" {
		resultType = cppType(function.Result)
	}
	output.WriteString(resultType + " " + name + "(")
	for index, parameter := range function.Parameters {
		if index != 0 {
			output.WriteString(", ")
		}
		typ := cppParameterTypeWithName(parameter, recordAliases[parameter.Type])
		if function.writableCBuffer(index) {
			typ += "&"
		} else if f := function.ForeignCPP; f != nil && f.ObjectOperation == CFunctionOperation &&
			index < len(f.ParameterPassing) && (f.ParameterPassing[index] == CBufferParameter || f.ParameterPassing[index] == CRowBufferParameter) {
			typ = "const " + typ + "&"
		}
		if native, ok := cppNativeArgumentParameterType(function, index); ok {
			typ = native
		}
		fmt.Fprintf(&output, "%s p%d [[maybe_unused]]", typ, index)
		if function.SourceFile != "" && isCIdentifier(parameter.Name) {
			fmt.Fprintf(&output, " /* %s */", parameter.Name)
		}
	}
	output.WriteString(")")
	if !cppCallMayThrow(function) {
		output.WriteString(" noexcept")
	}
	return output.String(), nil
}

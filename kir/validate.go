package kir

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"go/token"
)

const CPPMoveIntrinsic = "kir.cpp.move"

func validateTarget(module Module, backend Backend) error {
	if backend != BackendCPP && module.UsesMMIO() {
		return fmt.Errorf("MMIO requires C++ output")
	}
	if backend != BackendCPP && module.NeedsSourceKoichiro() {
		return fmt.Errorf("Koichiro source obligations require checked C++ output")
	}
	if backend != BackendCPP && moduleUsesDeferredCalls(module) {
		return fmt.Errorf("scope-exit defer requires C++ output")
	}
	if backend != BackendCPP && moduleUsesSourceErrors(module) {
		return fmt.Errorf("source errors require C++ output")
	}
	if backend != BackendCPP && moduleUsesType(module, isChannel) {
		return fmt.Errorf("channels require C++ output")
	}
	if backend != BackendCPP && moduleUsesType(module, isSharedAtomic) {
		return fmt.Errorf("Atomic handles require C++ output")
	}
	if backend != BackendCPP && moduleUsesType(module, isTask) {
		return fmt.Errorf("tasks require C++ output")
	}
	if backend != BackendCPP && moduleUsesType(module, isSharedHandle) {
		return fmt.Errorf("shared/weak handles require C++ output")
	}
	if backend != BackendCPP && moduleUsesType(module, isComplex) {
		return fmt.Errorf("complex KIR currently requires C++ output")
	}
	if backend != BackendCPP && module.BoxSlots != nil {
		return fmt.Errorf("bounded Box pools require C++ output")
	}
	if backend != BackendCPP && moduleUsesType(module, isNativeEnum) {
		return fmt.Errorf("native enums require C++ output")
	}
	if backend != BackendCPP && len(nativeObjectHeaders(module)) != 0 {
		return fmt.Errorf("native owners require C++ output")
	}
	if backend != BackendCPP && moduleUsesScalarRefs(module) {
		return fmt.Errorf("safe scalar references currently require C++ output")
	}
	if backend != BackendCPP && moduleUsesOwnedRecords(module) {
		return fmt.Errorf("owning record storage currently requires C++ output")
	}
	if backend != BackendCPP && (moduleUsesDynamicArrays(module) || moduleUsesMaps(module)) {
		return fmt.Errorf("owning collections currently require C++ output")
	}
	if backend != BackendCPP && moduleUsesFloating(module) {
		return fmt.Errorf("floating-point KIR currently requires C++ output")
	}
	if backend != BackendCPP && moduleUsesStrings(module) {
		return fmt.Errorf("hosted strings currently require C++ output")
	}
	if backend != BackendCPP && len(consoleUsage(module)) != 0 {
		return fmt.Errorf("console operations require C++ output")
	}
	if backend != BackendCPP && module.UsesAtomics() {
		return fmt.Errorf("atomic operations require C++ output")
	}
	if (module.PointerBits != 0 || module.DataModel != "") && backend != BackendCPP {
		return fmt.Errorf("explicit pointer-width contract requires C++ output")
	}
	for _, function := range module.Functions {
		switch function.Target {
		case TargetCommon:
		case TargetGo:
			if backend != BackendGo {
				return fmt.Errorf("KIR function %s requires Go output", function.Name)
			}
		case TargetCPP:
			if backend != BackendCPP {
				return fmt.Errorf("KIR function %s requires C++ output", function.Name)
			}
		case TargetNim:
			return fmt.Errorf("KIR function %s requires Nim output, unavailable in %s emitter", function.Name, backend)
		default:
			return fmt.Errorf("KIR function %s has unknown target %q", function.Name, function.Target)
		}
	}
	return nil
}

var intrinsicCatalog = map[string]Intrinsic{
	CPPMoveIntrinsic: {
		Name: CPPMoveIntrinsic,
		Go:   IntrinsicLowering{Mode: "fallback", Target: "identity"},
		CPP:  IntrinsicLowering{Mode: "native", Target: "std::move"},
	},
}

func BuiltinIntrinsic(name string) (Intrinsic, bool) {
	intrinsic, ok := intrinsicCatalog[name]
	return intrinsic, ok
}

func Validate(module Module) error {
	modelBits, modelErr := DataModelPointerBits(module.DataModel)
	if modelErr != nil {
		return modelErr
	}
	if modelBits != 0 && int(module.PointerBits) != modelBits {
		return fmt.Errorf("data model and pointer width disagree")
	}
	if module.PointerBits != 0 && module.PointerBits != 32 && module.PointerBits != 64 {
		return fmt.Errorf("pointerBits must be 0, 32 or 64")
	}
	module = InferOwnership(module)
	if module.Version != Version {
		return fmt.Errorf("KIR requires version %d, got %d", Version, module.Version)
	}
	if module.Name == "" {
		return fmt.Errorf("KIR module name is empty")
	}
	if _, err := koichirochecks.Parse(module.KoichiroChecks); err != nil {
		return fmt.Errorf("KIR module %s: %w", module.Name, err)
	}
	if err := validateMemoryPolicy(module); err != nil {
		return err
	}
	if module.HasKoichiroBoxRAII() && (module.Memory != MemoryHosted || !moduleUsesType(module, isOwnedScalar)) {
		return fmt.Errorf("@raii requires Box use in the generated C++ unit")
	}
	if module.Memory != MemoryHosted && module.HasKoichiroBoxMem() {
		return fmt.Errorf("@mem requires the hosted Box allocation profile")
	}
	if module.Memory != MemoryHosted && module.HasKoichiroBoxAllocator() {
		return fmt.Errorf("@allocator requires the hosted Box allocation profile")
	}
	if module.Memory != MemoryHosted && module.KoichiroFreesCount() != 0 {
		return fmt.Errorf("@frees requires the hosted Box allocation profile")
	}
	if err := validateKoichiroContractPackages(module); err != nil {
		return err
	}
	if err := validateBoundedBoxes(module); err != nil {
		return err
	}
	if err := validateNativeAdapters(module); err != nil {
		return err
	}
	if err := validateNativeEnums(module); err != nil {
		return err
	}
	for _, header := range nativeObjectHeaders(module) {
		for _, f := range module.Functions {
			if f.ForeignCPP != nil && f.ForeignCPP.Header == header && f.ForeignCPP.LanguageLinkage == "c" {
				return fmt.Errorf("native object header %s cannot use C linkage", header)
			}
		}
	}
	functions := make(map[string]Function, len(module.Functions))
	hasParameterOrders := false
	hasHandleParents := false
	hasManualHandles := false
	names := make(map[string]bool, len(module.Functions))
	exportSymbols := make(map[string]string)
	for index, function := range module.Functions {
		if function.Name == "" || function.Symbol == "" {
			return fmt.Errorf("KIR function %d lacks name or symbol", index)
		}
		if function.Target != TargetCommon && function.Target != TargetGo && function.Target != TargetCPP && function.Target != TargetNim {
			return fmt.Errorf("KIR function %s has unknown target %q", function.Name, function.Target)
		}
		if function.Feature != FeatureNone && function.Feature != FeatureGenerics && function.Feature != FeatureTemplates {
			return fmt.Errorf("KIR function %s has unknown target feature %q", function.Name, function.Feature)
		}
		if function.Target == TargetGo && function.Feature != FeatureNone && function.Feature != FeatureGenerics {
			return fmt.Errorf("KIR function %s feature %q is not supported for Go target", function.Name, function.Feature)
		}
		if function.Target == TargetCPP && function.Feature != FeatureNone && function.Feature != FeatureTemplates {
			return fmt.Errorf("KIR function %s feature %q is not supported for C++ target", function.Name, function.Feature)
		}
		if function.Target == TargetCommon && function.Feature != FeatureNone {
			return fmt.Errorf("KIR function %s has target feature %q without a target", function.Name, function.Feature)
		}
		if names[function.Name] {
			return fmt.Errorf("KIR function name %s is duplicated", function.Name)
		}
		if _, exists := functions[function.Symbol]; exists {
			return fmt.Errorf("KIR function symbol %s is duplicated", function.Symbol)
		}
		parameters := make(map[string]bool, len(function.TypeParameters))
		for _, parameter := range function.TypeParameters {
			if !token.IsIdentifier(parameter.Name) || token.Lookup(parameter.Name).IsKeyword() || parameters[parameter.Name] {
				return fmt.Errorf("KIR function %s has invalid type parameter %q", function.Name, parameter.Name)
			}
			if parameter.Constraint != "any" && parameter.Constraint != "integer" && parameter.Constraint != "signedInteger" && parameter.Constraint != "unsignedInteger" && parameter.Constraint != "comparable" && parameter.Constraint != "ordered" && !numericParameterConstraint(parameter.Constraint) {
				return fmt.Errorf("KIR function %s type parameter %s constraint %s is unsupported", function.Name, parameter.Name, parameter.Constraint)
			}
			parameters[parameter.Name] = true
		}
		if err := validateForeignCPP(module, function); err != nil {
			return err
		}
		if function.CPPCountedBy != nil && !function.RequireKoichiro {
			return fmt.Errorf("@counted_by requires a verified C++ import")
		}
		if function.CPPUnique != "" && !function.RequireKoichiro {
			return fmt.Errorf("@unique requires a verified C++ import")
		}
		if function.CPPReturnsInto != "" && !function.RequireKoichiro {
			return fmt.Errorf("@returns_into requires a verified C++ import")
		}
		if function.hasCPPPointerNullability() && !function.RequireKoichiro {
			return fmt.Errorf("C++ pointer nullability requires a verified C++ import")
		}
		if function.CPPList != nil && !function.RequireKoichiro {
			return fmt.Errorf("@list and @drains require a verified C++ import")
		}
		if function.CPPLocks != nil && !function.RequireKoichiro {
			return fmt.Errorf("Koichiro lock contracts require a verified C++ import")
		}
		if function.CPPJump != nil && !function.RequireKoichiro {
			return fmt.Errorf("@longjmps and @longjmps_to require a verified C++ import")
		}
		if function.CPPRealloc != nil && !function.RequireKoichiro {
			return fmt.Errorf("@realloc requires a verified C++ import")
		}
		if function.CPPDistinct != nil && !function.RequireKoichiro {
			return fmt.Errorf("@distinct requires a verified C++ import")
		}
		if function.CPPRefcounted != nil && !function.RequireKoichiro {
			return fmt.Errorf("@refcounted requires a verified C++ import")
		}
		if function.CPPUnsafeRelease != "" && !function.RequireKoichiro {
			return fmt.Errorf("@unsafe release review requires a verified C++ import")
		}
		if function.RequireKoichiro {
			if err := validateCPPBorrowProof(function); err != nil {
				return err
			}
		}
		if (function.SourceKoichiro || len(function.KoichiroChecks) != 0 || function.hasSourceContracts() ||
			function.KoichiroBoxRAII) && function.ForeignCPP != nil {
			return fmt.Errorf("source Koichiro annotation requires a source function")
		}
		if err := validateKoichiroReview(function); err != nil {
			return err
		}
		if err := validateCPPAliasParameters(function, module); err != nil {
			return fmt.Errorf("KIR function %s: %w", function.Name, err)
		}
		if err := validateSourceContracts(function, module.Exports); err != nil {
			return err
		}
		if _, err := koichirochecks.Parse(function.KoichiroChecks); err != nil {
			return fmt.Errorf("KIR function %s: %w", function.Name, err)
		}
		if function.ExportC && len(function.TypeParameters) != 0 {
			return fmt.Errorf("KIR function %s cannot export an uninstantiated template through C ABI", function.Name)
		}
		if function.ExportSymbol != "" && !function.ExportC {
			return fmt.Errorf("KIR function %s has an export symbol without C ABI export", function.Name)
		}
		if function.ExportC && function.ExportSymbol != "" && !isCIdentifier(function.ExportSymbol) {
			return fmt.Errorf("KIR function %s has invalid C ABI export symbol %q", function.Name, function.ExportSymbol)
		}
		if function.ExportC {
			exportSymbol := function.Symbol
			if function.ExportSymbol != "" {
				exportSymbol = function.ExportSymbol
			}
			if previous, exists := exportSymbols[exportSymbol]; exists {
				return fmt.Errorf("KIR C ABI export symbol %s is duplicated by %s and %s", exportSymbol, previous, function.Name)
			}
			exportSymbols[exportSymbol] = function.Name
		}
		if function.Result != TypeVoid && !validFunctionType(function.Result, parameters) {
			return fmt.Errorf("KIR function %s result type %s is unsupported", function.Name, function.Result)
		}
		if err := validateGenericRecordSignature(function); err != nil {
			return fmt.Errorf("KIR function %s: %w", function.Name, err)
		}
		if isScalarRef(function.Result) {
			return fmt.Errorf("KIR reference results require an explicit lifetime signature; borrowed references cannot escape")
		}
		if function.ExportC && isChannel(function.Result) {
			return fmt.Errorf("Channel results cannot cross C ABI")
		}
		if (function.ExportC || function.ForeignCPP != nil) && typeUses(function.Result, isSharedAtomic) {
			return fmt.Errorf("Atomic results require source-private signatures")
		}
		if function.ExportC && isTask(function.Result) {
			return fmt.Errorf("Task results cannot cross C ABI")
		}
		if function.ExportC && isSharedHandle(function.Result) {
			return fmt.Errorf("shared/weak results cannot cross C ABI")
		}
		if function.ExportC && isComplex(function.Result) {
			return fmt.Errorf("KIR complex results cannot cross C ABI without a representation contract")
		}
		if function.ExportC && (isOwnedScalar(function.Result) || isNativeObject(function.Result) || isBoundedBox(function.Result)) {
			return fmt.Errorf("KIR function %s cannot export an owned scalar through C ABI", function.Name)
		}
		if function.ExportC && isRecord(function.Result) {
			return fmt.Errorf("KIR function %s: a C ABI record result requires a nominal struct type in declaration order", function.Name)
		}
		if function.ExportC && isNativeStruct(function.Result) && (!module.Library || !cABIStruct(function.Result)) {
			return fmt.Errorf("KIR function %s: a C ABI struct result requires a C ABI library and members with a C11 layout", function.Name)
		}
		if function.ExportC && (function.Result == TypeString || isDynamicArray(function.Result) || isMap(function.Result) || isArray(function.Result) || isFunctionValue(function.Result)) {
			return fmt.Errorf("KIR array results cannot cross C ABI without a layout contract")
		}
		names[function.Name] = true
		functions[function.Symbol] = function
		hasParameterOrders = hasParameterOrders || len(function.ParameterOrders) != 0
		if function.ForeignCPP != nil && function.ForeignCPP.CParentParameter != 0 {
			hasHandleParents = true
		}
		if function.ForeignCPP != nil && function.ForeignCPP.CManualRelease {
			hasManualHandles = true
		}
	}
	for symbol, owner := range exportSymbols {
		if internal, exists := functions[symbol]; exists && internal.Name != owner {
			return fmt.Errorf("KIR C ABI export symbol %s collides with internal function %s", symbol, internal.Name)
		}
	}
	if err := validateCPPNativeAnnotationBindings(module.Functions); err != nil {
		return err
	}
	if module.Library {
		if err := validateLibrary(module, functions); err != nil {
			return err
		}
	} else {
		if len(module.Exports) != 0 {
			return fmt.Errorf("KIR public exports require a library module")
		}
		entry, exists := functions[module.Entry]
		if !exists {
			return fmt.Errorf("KIR entry symbol %s is absent", module.Entry)
		}
		if len(entry.Parameters) != 0 {
			return fmt.Errorf("KIR entry %s must not have parameters", entry.Name)
		}
		if !entry.ExportC {
			return fmt.Errorf("KIR entry %s must have a stable C ABI export", entry.Name)
		}
	}
	declaredIntrinsics := make(map[string]Intrinsic, len(module.Intrinsics))
	for _, intrinsic := range module.Intrinsics {
		builtin, ok := BuiltinIntrinsic(intrinsic.Name)
		if !ok {
			return fmt.Errorf("KIR intrinsic %s is unknown", intrinsic.Name)
		}
		if intrinsic != builtin {
			return fmt.Errorf("KIR intrinsic %s lowering does not match the compiler catalog", intrinsic.Name)
		}
		if _, exists := declaredIntrinsics[intrinsic.Name]; exists {
			return fmt.Errorf("KIR intrinsic %s is duplicated", intrinsic.Name)
		}
		declaredIntrinsics[intrinsic.Name] = intrinsic
	}
	foreignEffects := foreignStatefulFunctions(functions)
	for _, function := range module.Functions {
		if err := validateFunctionGenericCallbacks(function); err != nil {
			return fmt.Errorf("KIR function %s: %w", function.Name, err)
		}
		if err := validateFunctionDynamicElements(function); err != nil {
			return fmt.Errorf("KIR function %s: %w", function.Name, err)
		}
		if err := validateFunctionMapValues(function); err != nil {
			return fmt.Errorf("KIR function %s: %w", function.Name, err)
		}
		scope := map[string]Type{}
		typeParameters := functionTypeParameters(function)
		for _, parameter := range function.Parameters {
			if typeUses(parameter.Type, isSharedAtomic) && (function.ExportC || function.ForeignCPP != nil || parameter.Ownership != OwnershipValue) {
				return fmt.Errorf("Atomic parameters require source-private copied capabilities")
			}
			if isChannel(parameter.Type) && (function.ExportC || parameter.Ownership != OwnershipValue) {
				return fmt.Errorf("Channel parameters require private copied capabilities")
			}
			if isTask(parameter.Type) && (function.ExportC || parameter.Ownership != OwnershipValue && parameter.Ownership != OwnershipBorrow) {
				return fmt.Errorf("Task parameters require private copy-value or read-borrow signatures")
			}
			if function.ExportC && isSharedHandle(parameter.Type) {
				return fmt.Errorf("shared/weak parameters cannot cross C ABI")
			}
			if function.ExportC && isComplex(parameter.Type) {
				return fmt.Errorf("KIR complex parameters cannot cross C ABI without a representation contract")
			}
			if isScalarRef(parameter.Type) && (function.ExportC || function.ForeignCPP != nil) {
				return fmt.Errorf("KIR references cannot cross native or C ABI boundaries without lifetime contracts")
			}
			if function.ExportC && isRecord(parameter.Type) {
				return fmt.Errorf("KIR function %s: a C ABI record parameter requires a nominal struct type in declaration order", function.Name)
			}
			if function.ExportC && isNativeStruct(parameter.Type) && (!module.Library || !cABIStruct(parameter.Type)) {
				return fmt.Errorf("KIR function %s: a C ABI struct parameter requires a C ABI library and members with a C11 layout", function.Name)
			}
			if function.ExportC && (parameter.Type == TypeString || isDynamicArray(parameter.Type) || isMap(parameter.Type) || isArray(parameter.Type) || isFunctionValue(parameter.Type)) {
				return fmt.Errorf("KIR array parameters cannot cross C ABI without a layout contract")
			}
			if parameter.Name == "" || !validFunctionType(parameter.Type, typeParameters) {
				return fmt.Errorf("KIR function %s has invalid parameter %q of type %s", function.Name, parameter.Name, parameter.Type)
			}
			if !validOwnershipMode(parameter.Ownership) {
				return fmt.Errorf("KIR function %s parameter %s has invalid ownership mode %q", function.Name, parameter.Name, parameter.Ownership)
			}
			if parameter.NoConsume && (!isOwnershipBearing(parameter.Type) || parameter.Ownership != OwnershipBorrow && parameter.Ownership != OwnershipBorrowMut) {
				return fmt.Errorf("KIR function %s parameter %s noConsume requires a borrowed ownership-bearing parameter", function.Name, parameter.Name)
			}
			if isSharedHandle(parameter.Type) && parameter.Ownership != OwnershipValue && parameter.Ownership != OwnershipBorrow {
				return fmt.Errorf("shared/weak handles require copy-value or read-borrow parameters")
			}
			if isMoveOnly(parameter.Type) && parameter.Ownership != OwnershipBorrow && parameter.Ownership != OwnershipConsume && !((isOwnedArray(parameter.Type) || isOwnedScalar(parameter.Type) || isOwnedRecord(parameter.Type) || isNativeObject(parameter.Type) || isBoundedBox(parameter.Type)) && parameter.Ownership == OwnershipBorrowMut) {
				return fmt.Errorf("KIR move-only parameter %s requires borrow or consume", parameter.Name)
			}
			if !isOwnershipBearing(parameter.Type) && parameter.Ownership != OwnershipValue {
				return fmt.Errorf("KIR function %s scalar parameter %s must use value ownership", function.Name, parameter.Name)
			}
			if function.ExportC && parameter.Ownership != OwnershipValue {
				return fmt.Errorf("KIR function %s C ABI parameter %s must use value ownership", function.Name, parameter.Name)
			}
			if _, exists := scope[parameter.Name]; exists {
				return fmt.Errorf("KIR function %s parameter %s is duplicated", function.Name, parameter.Name)
			}
			scope[parameter.Name] = parameter.Type
		}
		if function.ForeignCPP != nil {
			continue // Its declared signature is checked above; its body is external.
		}
		if err := validateKoichiroBackwardLoops(function); err != nil {
			return err
		}
		if err := validateFunctionForeignSequencing(function, foreignEffects, functions); err != nil {
			return err
		}
		requiresReturn := function.Result != TypeVoid
		returned, err := validateStatements(function, function.Body, scope, functions, declaredIntrinsics, requiresReturn, false, false)
		if err != nil {
			return err
		}
		if err := validateCPPAliasEffects(function, functions); err != nil {
			return err
		}
		if err := validateAtomicContracts(function, functions); err != nil {
			return err
		}
		if err := validateKoichiroCalls(function, function.Body, nil, functions); err != nil {
			return err
		}
		if requiresReturn && !returned {
			return fmt.Errorf("KIR function %s lacks a final return", function.Name)
		}
		if hasParameterOrders {
			if err := validateOrderedCalls(function, functions); err != nil {
				return err
			}
		}
		if err := validateOwnershipFlow(function, functions); err != nil {
			return err
		}
		if err := validateNativeViews(function); err != nil {
			return fmt.Errorf("KIR function %s: %w", function.Name, err)
		}
		if hasHandleParents {
			if err := checkCHandleScopes(function.Body, functions, nil); err != nil {
				return fmt.Errorf("KIR function %s: %w", function.Name, err)
			}
		}
		if hasManualHandles {
			if err := checkCManualHandles(function.Body, functions); err != nil {
				return fmt.Errorf("KIR function %s: %w", function.Name, err)
			}
		}
	}
	if err := validateNativeStructValues(module); err != nil {
		return err
	}
	if err := validateCABIStructs(module); err != nil {
		return err
	}
	if err := validateSourceErrors(module); err != nil {
		return err
	}
	if err := validateNativeUnionLocals(module, functions); err != nil {
		return err
	}
	return validateTaskWorkers(module, functions)
}

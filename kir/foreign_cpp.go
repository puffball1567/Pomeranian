package kir

import (
	"fmt"
	"strconv"
	"strings"
)

// ForeignCPP describes a resolved native function or object operation, not raw source text.
// Ordinary imports are trusted boundaries. A Function's RequireKoichiro obligation
// can add the narrower, process-local checked borrow profile; it does not turn
// every field below into a whole-API verification claim.
// Value calls and explicit string boundaries may be pure or stateful.
// NoThrow records the declaration's exception specification; a potentially
// throwing operation gets an adapter without noexcept. Object operations
// support inline move-only ownership. General foreign resource ownership
// remains unconnected.
// It does not parse import syntax.
type ForeignCPP struct {
	// CParentParameter is the one-based handle argument that must outlive
	// the returned owner. CHandleRelease terminates a handle's lifetime.
	CParentParameter int  `json:"cParentParameter,omitempty"`
	CHandleRelease   bool `json:"cHandleRelease,omitempty"`
	// CManualRelease marks an allocator whose result is a manually released
	// handle. The caller must release, move or return it in its scope.
	CManualRelease         bool                      `json:"cManualRelease,omitempty"`
	ObjectOperation        string                    `json:"objectOperation,omitempty"`
	ReceiverQualifier      string                    `json:"receiverQualifier,omitempty"`
	DeclaringClass         string                    `json:"declaringClass,omitempty"`
	Header                 string                    `json:"header"`
	Symbol                 string                    `json:"symbol"`
	LanguageLinkage        string                    `json:"languageLinkage,omitempty"`
	Effects                string                    `json:"effects"`
	NoThrow                bool                      `json:"noThrow"`
	Safety                 string                    `json:"safety"`
	TrustReason            string                    `json:"trustReason"`
	BorrowParameter        string                    `json:"borrowParameter,omitempty"`
	ParameterPassing       []string                  `json:"parameterPassing,omitempty"`
	NoEscape               bool                      `json:"noEscape,omitempty"`
	ResultPassing          string                    `json:"resultPassing,omitempty"`
	OutputFields           []string                  `json:"outputFields,omitempty"`
	OutputPassing          []string                  `json:"outputPassing,omitempty"`
	NativeArgumentOrder    []int                     `json:"nativeArgumentOrder,omitempty"`
	ResultLifetime         string                    `json:"resultLifetime,omitempty"`
	TemplateArguments      []Type                    `json:"templateArguments,omitempty"`
	TemplateSpecialization []ForeignTemplateArgument `json:"templateSpecialization,omitempty"`
}

func validateForeignCPP(module Module, function Function) error {
	f := function.ForeignCPP
	if f == nil {
		return nil
	}
	fail := func(message string) error {
		return fmt.Errorf("KIR foreign C++ function %s: %s", function.Name, message)
	}
	if module.Memory != MemoryHosted {
		return fail("requires hosted metadata; foreign dependencies are not freestanding-audited")
	}
	if (f.CParentParameter != 0 || f.CHandleRelease || f.CManualRelease) && f.ObjectOperation != CFunctionOperation {
		return fail("C handle lifetime metadata requires a C adapter")
	}
	if f.BorrowParameter != "" && !isCIdentifier(f.BorrowParameter) {
		return fail("invalid native borrow parameter name")
	}
	if err := validateForeignLinkage(module, function); err != nil {
		return fail(err.Error())
	}
	if function.ExportC || module.Entry == function.Symbol || len(function.TypeParameters) != 0 || len(function.Body) != 0 {
		return fail("must be a non-entry, non-exported, nongeneric declaration without a body")
	}
	if err := validateNativeReceiverQualifier(f); err != nil {
		return fail(err.Error())
	}
	if f.DeclaringClass != "" && (!nativeMethodOperation(f.ObjectOperation) || !validForeignSymbol(f.DeclaringClass)) {
		return fail("declaringClass requires a native method and a valid C++ class name")
	}
	if f.ResultPassing == "enum-member" {
		return validateNativeEnumMember(function)
	}
	if f.ObjectOperation != "" {
		if err := validateNativeObjectBinding(function); err != nil {
			return fail(err.Error())
		}
		return nil
	}
	if err := validateForeignResultPassing(function); err != nil {
		return fail(err.Error())
	}
	if err := validateForeignTemplateArguments(f.TemplateArguments); err != nil {
		return fail(err.Error())
	}
	if err := validateForeignTemplateSpecialization(f); err != nil {
		return fail(err.Error())
	}
	for i, p := range function.Parameters {
		stringParameter := p.Type == TypeString && len(f.ParameterPassing) == len(function.Parameters) && foreignStringParameterMode(f.ParameterPassing[i])
		arrayParameter := len(f.ParameterPassing) == len(function.Parameters) && foreignArrayParameterMode(f.ParameterPassing[i]) && foreignArrayValueType(p.Type)
		pointerParameter := len(f.ParameterPassing) == len(function.Parameters) && foreignPointerParameterType(p.Type, f.ParameterPassing[i])
		snapshotParameter := NativeSnapshotType(p.Type) && (len(f.ParameterPassing) == 0 || len(f.ParameterPassing) == len(function.Parameters) && nativeSnapshotArgumentMode(f.ParameterPassing[i]))
		if (!foreignValueType(p.Type) && !snapshotParameter && !stringParameter && !arrayParameter && !pointerParameter && !foreignInOutOwnedFirstParameter(function, i)) || p.Ownership != OwnershipValue {
			return fail("requires scalar/fixed-array values or explicit string/array/pointer parameter modes")
		}
	}
	if err := validateForeignParameterPassing(function); err != nil {
		return fail(err.Error())
	}
	if err := validateForeignArgumentOrder(function); err != nil {
		return fail(err.Error())
	}
	if f.Effects != "pure" && f.Effects != "stateful" {
		return fail("requires pure or stateful effects")
	}
	if err := validateForeignExceptionContract(function); err != nil {
		return fail(err.Error())
	}
	if f.Safety != "trusted" || strings.TrimSpace(f.TrustReason) == "" {
		return fail("requires an explicit trusted reason; koichiro verification is not connected")
	}
	if !validForeignHeader(f.Header) {
		return fail("invalid relative header name")
	}
	if !isCIdentifier(function.Symbol) || !validForeignSymbol(f.Symbol) {
		return fail("invalid function symbol")
	}
	// An unqualified external name must not bind to one of our generated wrappers.
	for _, local := range module.Functions {
		if f.Symbol == local.Symbol {
			return fail("external symbol collides with a generated function")
		}
	}
	return nil
}

func validForeignHeader(header string) bool {
	if header == "" {
		return false
	}
	for _, part := range strings.Split(header, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
		for _, c := range part {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
				return false
			}
		}
	}
	return true
}

// Structural records have no external layout/name contract yet, including
// records nested inside arrays that otherwise support native value calls.
func foreignValueType(typ Type) bool {
	if isNativeEnum(typ) || isRuntimeType(typ) {
		return true
	}
	_, element, ok := ArrayInfo(typ)
	return ok && foreignValueType(element)
}

func validForeignSymbol(symbol string) bool {
	for _, part := range strings.Split(symbol, "::") {
		if !isCIdentifier(part) {
			return false
		}
	}
	return true
}

func cppForeignBody(function Function) string {
	if function.ForeignCPP.ResultPassing == "enum-member" {
		return "  static_assert(std::is_same_v<decltype(" + function.ForeignCPP.Symbol + "), " + cppType(function.Result) + ">);\n  return " + function.ForeignCPP.Symbol + ";\n"
	}
	if function.ForeignCPP.ObjectOperation == CFunctionOperation {
		return cppCFunctionBody(function)
	}
	if function.ForeignCPP.ObjectOperation != "" {
		return cppNativeObjectBody(function)
	}
	f := function.ForeignCPP
	types := make([]string, len(function.Parameters))
	args := make([]string, len(function.Parameters))
	var guards strings.Builder
	for i, p := range function.Parameters {
		types[i] = cppType(p.Type)
		if i == 0 && foreignInOutResultMode(f.ResultPassing) {
			if foreignInOutSpanMode(f.ResultPassing) {
				types[i], _ = cppForeignInOutSpan(function)
			} else if foreignInOutReferenceMode(f.ResultPassing) {
				types[i] = cppType(p.Type) + "&"
			} else if foreignInOutBaseMode(f.ResultPassing) == "inout-value" {
				types[i] = cppType(p.Type) + "*"
			} else {
				types[i] = cppForeignInOutBufferType(p.Type)
			}
		}
		if len(f.ParameterPassing) != 0 && (f.ParameterPassing[i] == "const-ref" || f.ParameterPassing[i] == "array-const-ref") {
			types[i] = "const " + types[i] + "&"
		}
		args[i] = fmt.Sprintf("p%d", i)
		if nativeStringArrayType(p.Type) && (len(f.ParameterPassing) == 0 || f.ParameterPassing[i] == "value") {
			args[i] = "std::move(" + args[i] + ")"
		}
		if i == 0 && foreignInOutResultMode(f.ResultPassing) {
			if foreignInOutSpanMode(f.ResultPassing) {
				_, args[i] = cppForeignInOutSpan(function)
			} else if foreignInOutReferenceMode(f.ResultPassing) {
				args[i] = "kir_inout"
			} else if foreignInOutBaseMode(f.ResultPassing) == "inout-value" {
				args[i] = "&kir_inout"
			} else {
				args[i] = cppForeignInOutBufferPointer(p.Type)
			}
		}
		if len(f.ParameterPassing) != 0 && foreignPointerParameterMode(f.ParameterPassing[i]) {
			var guard string
			types[i], args[i], guard = cppForeignPointerParameter(p.Type, f.ParameterPassing[i], args[i])
			guards.WriteString(guard)
		}
		if len(f.ParameterPassing) != 0 && f.ParameterPassing[i] == "c-string" {
			types[i], args[i] = cppForeignCString(args[i])
			guards.WriteString(cppForeignCStringGuard(fmt.Sprintf("p%d", i)))
		}
		if len(f.ParameterPassing) != 0 && (f.ParameterPassing[i] == "const-span" || f.ParameterPassing[i] == "array-const-span") {
			types[i], args[i] = cppForeignConstSpan(p.Type, args[i])
		}
		if len(f.ParameterPassing) != 0 && (f.ParameterPassing[i] == "const-span-fixed" || f.ParameterPassing[i] == "array-const-span-fixed") {
			types[i], args[i] = cppForeignFixedConstSpan(p.Type, args[i])
		}
		if len(f.ParameterPassing) != 0 && f.ParameterPassing[i] == "string-view" {
			types[i], args[i] = cppForeignStringView(args[i])
		}
		if len(f.ParameterPassing) != 0 && f.ParameterPassing[i] == "string-const-ref" {
			types[i] = "const std::string&"
		}
		if len(f.ParameterPassing) != 0 && (f.ParameterPassing[i] == "string-value" || f.ParameterPassing[i] == "array-value") {
			args[i] = "std::move(" + args[i] + ")"
		}
		if len(f.ParameterPassing) != 0 {
			if typ, arg, ok := cppForeignRvalueArgument(p.Type, f.ParameterPassing[i], fmt.Sprintf("p%d", i)); ok {
				types[i], args[i] = typ, arg
			}
		}
	}
	// Exact pointer typing selects an overload and checks every parameter and
	// result. A nonthrowing contract also checks C++ noexcept; a potentially
	// throwing declaration uses a pointer type without noexcept. C headers
	// cannot express noexcept: C linkage retains an explicit nonthrowing trust
	// contract instead. Do not redeclare the function
	// or permit conversions
	// that silently call a different-width or throwing signature.
	var nativeTypes, nativeArgs []string
	for i, p := range function.Parameters {
		if i == 0 && foreignInOutBaseMode(f.ResultPassing) == "inout-buffer" {
			nativeTypes = append(nativeTypes, types[i], "std::size_t")
			nativeArgs = append(nativeArgs, args[i], "kir_inout.size()")
		} else if len(f.ParameterPassing) != 0 && f.ParameterPassing[i] == "const-buffer" {
			bufferTypes, bufferArgs := cppForeignConstBuffer(p.Type, fmt.Sprintf("p%d", i))
			if function.CPPNonnull != "" {
				guards.WriteString("  " + bufferTypes[0] + " const kir_native_input = " + bufferArgs[0] + "; // @nonnull\n")
				bufferArgs[0] = "kir_native_input"
			}
			nativeTypes = append(nativeTypes, bufferTypes...)
			nativeArgs = append(nativeArgs, bufferArgs...)
		} else if len(f.ParameterPassing) != 0 && f.ParameterPassing[i] == "string-buffer" {
			bufferTypes, bufferArgs := cppForeignStringBuffer(fmt.Sprintf("p%d", i))
			nativeTypes = append(nativeTypes, bufferTypes...)
			nativeArgs = append(nativeArgs, bufferArgs...)
		} else if len(f.ParameterPassing) != 0 && f.ParameterPassing[i] == "optional-array-const-buffer" {
			nativeTypes = append(nativeTypes, types[i], "std::size_t")
			nativeArgs = append(nativeArgs, args[i], cppOptionalArrayBufferCount("p"+strconv.Itoa(i)))
		} else {
			nativeTypes = append(nativeTypes, types[i])
			nativeArgs = append(nativeArgs, args[i])
		}
	}
	if foreignOutResultMode(f.ResultPassing) {
		outTypes, outArgs := cppForeignOutArguments(function)
		nativeTypes = append(nativeTypes, outTypes...)
		nativeArgs = append(nativeArgs, outArgs...)
	}
	nativeTypes, nativeArgs = cppForeignArgumentOrder(f.NativeArgumentOrder, nativeTypes, nativeArgs)
	target := "kir_target"
	standard := cppStandardLibraryName(f.Symbol)
	if standard {
		target = "::" + strings.TrimPrefix(cppForeignTarget(f), "::")
	}
	resultType, resultBody := cppForeignResult(function, target+"("+strings.Join(nativeArgs, ", ")+")")
	trust := "  // Trusted external contract, not koichiro-verified: "
	if function.RequireKoichiro {
		trust = "  // Other native assumptions, not whole-API verification: "
	}
	prefix := cppBorrowComment(function) + trust + strconv.Quote(f.TrustReason) + "\n"
	if standard {
		return prefix + cppStandardFreeCallChecks(f, resultType, nativeTypes) + guards.String() + resultBody
	}
	pointerType := resultType + " (*)(" + strings.Join(nativeTypes, ", ") + ")"
	address := "&::" + cppForeignTarget(f)
	exceptionSpec := cppNativeExceptionSpec(f)
	check := ""
	if f.NoThrow {
		check = cppNativeNoexceptCheck(pointerType, address, "kir_target")
	}
	if f.LanguageLinkage == "c" {
		exceptionSpec = ""
		check = ""
	}
	return prefix +
		"  using kir_target_type = " + pointerType + exceptionSpec + ";\n" +
		"  constexpr kir_target_type kir_target = static_cast<kir_target_type>(" + address + ");\n" +
		check + guards.String() +
		resultBody
}

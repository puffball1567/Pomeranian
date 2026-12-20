package kir

import (
	"fmt"
	"slices"
	"strings"
)

// CFunctionOperation calls a generated adapter for one C declaration. Records
// cross this boundary as scalar leaves, so no record layout is shared with C.
const CFunctionOperation = "c-function"

const (
	CBufferParameter         = "c-buffer"
	CWritableBufferParameter = "c-writable-buffer"
	CCallbackParameter       = "c-callback"
)

func (f Function) writableCBuffer(i int) bool {
	native := f.ForeignCPP
	return native != nil && native.ObjectOperation == CFunctionOperation &&
		i < len(native.ParameterPassing) && native.ParameterPassing[i] == CWritableBufferParameter
}

// A call that lends storage cannot be converted to a value-only function
// pointer or staged by copying every operand.
func (f Function) hasStorageParameters() bool {
	return f.hasCPPAliasParameters() || f.ForeignCPP != nil && f.ForeignCPP.ObjectOperation == CFunctionOperation &&
		slices.Contains(f.ForeignCPP.ParameterPassing, CWritableBufferParameter)
}

func cBufferElement(typ Type) (Type, bool) {
	if value, optional := foreignPointerOptionalValue(typ); optional {
		length, element, fixed := ArrayInfo(value)
		return element, fixed && length > 0 && length <= 4095 && (isRuntimeInteger(element) || isFloating(element))
	}
	_, element, ok := ArrayInfo(typ)
	if !ok {
		element, ok = DynamicArrayInfo(typ)
	}
	return element, ok && (isRuntimeInteger(element) || isFloating(element))
}

func cCallbackType(typ Type) bool {
	parameters, result, ok := FunctionInfo(typ)
	return ok && (result == TypeVoid || managedScalarPayload(result)) &&
		!slices.ContainsFunc(parameters, func(parameter Type) bool { return !managedScalarPayload(parameter) })
}

// CRecordLeaf identifies one scalar or string inside a structural record.
type CRecordLeaf struct {
	Path []string
	Type Type
	slot string
}

// CRecordLeaves lists leaves in the canonical record field order. The adapter
// generator and the emitter both use this order for expanded arguments.
func CRecordLeaves(typ Type) ([]CRecordLeaf, bool) {
	return cRecordLeaves(typ, 0)
}

func cRecordLeaves(typ Type, depth int) ([]CRecordLeaf, bool) {
	fields, ok := RecordInfo(typ)
	if !ok || len(fields) == 0 || depth == 8 {
		return nil, false
	}
	var result []CRecordLeaf
	for i, field := range fields {
		if cScalar(field.Type) || field.Type == TypeString {
			result = append(result, CRecordLeaf{[]string{field.Name}, field.Type, "." + recordSlot(i)})
			continue
		}
		nested, ok := cRecordLeaves(field.Type, depth+1)
		if !ok {
			return nil, false
		}
		for _, leaf := range nested {
			leaf.Path = append([]string{field.Name}, leaf.Path...)
			leaf.slot = "." + recordSlot(i) + leaf.slot
			result = append(result, leaf)
		}
	}
	return result, true
}

func cScalar(typ Type) bool { return managedScalarPayload(typ) || isNativeEnum(typ) }

func cRecordParameter(typ Type) bool {
	leaves, ok := CRecordLeaves(typ)
	return ok && !slices.ContainsFunc(leaves, func(leaf CRecordLeaf) bool { return leaf.Type == TypeString })
}

func validateCFunction(function Function) error {
	f := function.ForeignCPP
	if f.LanguageLinkage != "" && f.LanguageLinkage != "cpp" || f.ReceiverQualifier != "" || f.DeclaringClass != "" ||
		f.BorrowParameter != "" || f.ResultPassing != "" || f.ResultLifetime != "" || len(f.OutputFields) != 0 ||
		len(f.OutputPassing) != 0 || len(f.NativeArgumentOrder) != 0 || len(f.TemplateArguments) != 0 || len(f.TemplateSpecialization) != 0 {
		return fmt.Errorf("C adapters cannot combine with additional native passing metadata")
	}
	if f.Effects != "stateful" || !f.NoThrow || !f.NoEscape || f.Safety != "trusted" || strings.TrimSpace(f.TrustReason) == "" {
		return fmt.Errorf("C adapters require trusted stateful, nonthrowing, nonescaping contracts")
	}
	if !validForeignHeader(f.Header) || !validForeignSymbol(f.Symbol) || !isCIdentifier(function.Symbol) {
		return fmt.Errorf("invalid C adapter header or symbol")
	}
	if len(f.ParameterPassing) != len(function.Parameters) {
		return fmt.Errorf("C adapter passing modes must match all parameters")
	}
	if f.CHandleRelease && (function.Result != TypeVoid || len(function.Parameters) != 1 ||
		!isNativeObject(function.Parameters[0].Type) || f.ParameterPassing[0] != "value") {
		return fmt.Errorf("C release requires a single consumed handle")
	}
	if n := f.CParentParameter; n != 0 {
		if n < 1 || n > len(function.Parameters) || !isNativeObject(function.Result) ||
			!isNativeObject(function.Parameters[n-1].Type) || f.ParameterPassing[n-1] == "value" {
			return fmt.Errorf("C parent requires a borrowed handle parameter and an owned handle result")
		}
	}
	writable := slices.Contains(f.ParameterPassing, CWritableBufferParameter)
	if writable && (!isRuntimeInteger(function.Result) || slices.Contains(f.ParameterPassing, CCallbackParameter) || slices.Contains(f.ParameterPassing, CBufferParameter)) {
		return fmt.Errorf("writable C buffer requires an integer result without other buffers or callbacks")
	}
	seenWritable := false
	for i, p := range function.Parameters {
		mode := f.ParameterPassing[i]
		if isNativeObject(p.Type) {
			want, ok := NativeObjectArgumentOwnership(mode)
			if !ok || mode == "rvalue-ref" || mode == "const-rvalue-ref" || p.Ownership != want || writable && mode == "value" {
				return fmt.Errorf("C handle argument requires value, ref or const-ref passing with matching ownership")
			}
			continue
		}
		valid := mode == "value" && cScalar(p.Type) || mode == "c-string" && p.Type == TypeString || mode == "record" && cRecordParameter(p.Type)
		if mode == CBufferParameter {
			_, valid = cBufferElement(p.Type)
		}
		if mode == CWritableBufferParameter {
			_, contiguous := cBufferElement(p.Type)
			valid = contiguous && !seenWritable && (isArray(p.Type) || isDynamicArray(p.Type))
			seenWritable = true
		}
		if mode == CCallbackParameter {
			valid = cCallbackType(p.Type)
		}
		if !valid || p.Ownership != OwnershipValue {
			return fmt.Errorf("unsupported C adapter parameter type/mode %s/%s", p.Type, mode)
		}
	}
	if _, record := CRecordLeaves(function.Result); !record && function.Result != TypeVoid && !cScalar(function.Result) && !isNativeObject(function.Result) {
		return fmt.Errorf("unsupported C adapter result type %s", function.Result)
	}
	return nil
}

func cppCFunctionBody(function Function) string {
	f := function.ForeignCPP
	var types, args []string
	var guards strings.Builder
	for i, p := range function.Parameters {
		arg := fmt.Sprintf("p%d", i)
		switch f.ParameterPassing[i] {
		case CBufferParameter, CWritableBufferParameter:
			element, _ := cBufferElement(p.Type)
			pointer := cppType(element) + "*"
			if !function.writableCBuffer(i) {
				pointer = "const " + pointer
			}
			types = append(types, pointer, "std::size_t")
			if _, optional := foreignPointerOptionalValue(p.Type); optional {
				_, pointer, guard := cppForeignPointerParameter(p.Type, "optional-array-const-buffer", arg)
				guards.WriteString(guard)
				args = append(args, pointer, cppOptionalArrayBufferCount(arg))
			} else {
				args = append(args, "("+arg+".empty() ? nullptr : "+arg+".data())", arg+".size()")
			}
		case CCallbackParameter:
			guards.WriteString("  if (" + arg + " == nullptr) kir_trap();\n")
			types, args = append(types, cppType(p.Type)), append(args, arg)
		case "c-string":
			guards.WriteString(cppForeignCStringGuard(arg))
			typ, value := cppForeignCString(arg)
			types, args = append(types, typ), append(args, value)
		case "record":
			leaves, _ := CRecordLeaves(p.Type)
			for _, leaf := range leaves {
				types, args = append(types, cppType(leaf.Type)), append(args, arg+leaf.slot)
			}
		default:
			if isNativeObject(p.Type) {
				native := cppNativeObjectArgument(function, i)
				types, args = append(types, native.signature), append(args, native.expression)
			} else {
				types, args = append(types, cppType(p.Type)), append(args, arg)
			}
		}
	}
	result, body := cppType(function.Result), ""
	leaves, record := CRecordLeaves(function.Result)
	if record {
		result = "void"
		for _, leaf := range leaves {
			types, args = append(types, cppType(leaf.Type)+"*"), append(args, "&kir_result"+leaf.slot)
		}
	}
	call := "native_function(" + strings.Join(args, ", ") + ")"
	switch {
	case record:
		body = "  " + cppType(function.Result) + " kir_result{};\n  " + call + ";\n  return kir_result;\n"
	case isNativeObject(function.Result):
		result = cppNativeObjectName(function.Result)
		body = "  return " + cppNativeOwnerResult(function.Result, call) + ";\n"
	case function.Result == TypeVoid:
		body = "  " + call + ";\n"
	default:
		body = "  return " + call + ";\n"
	}
	return "  using native_function_type = " + result + " (*)(" + strings.Join(types, ", ") + ") noexcept;\n" +
		"  constexpr native_function_type native_function = &::" + f.Symbol + ";\n" + guards.String() + body
}

// validateNativeAdapters accepts generated declarations only for names that the
// module actually calls. The text is compiled in place of an include directive.
func validateNativeAdapters(module Module) error {
	if len(module.NativeAdapters) != 0 && module.Memory != MemoryHosted {
		return fmt.Errorf("native adapters require the hosted profile")
	}
	for header, text := range module.NativeAdapters {
		if !validForeignHeader(header) || strings.TrimSpace(text) == "" {
			return fmt.Errorf("invalid native adapter %q", header)
		}
	}
	return nil
}

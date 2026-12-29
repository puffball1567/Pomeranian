package kir

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

// EmitCABIHeader emits a minimal portable header for explicitly exported
// C ABI functions. C declarations use the same value transport types as the
// C++ wrappers.
func EmitCABIHeader(module Module) ([]byte, error) {
	module = InferOwnership(module)
	if err := Validate(module); err != nil {
		return nil, err
	}
	var declarations []string
	for _, function := range module.Functions {
		if !function.ExportC {
			continue
		}
		name := function.Symbol
		if function.ExportSymbol != "" {
			name = function.ExportSymbol
		}
		if !isCIdentifier(name) {
			return nil, fmt.Errorf("invalid C ABI symbol %q", name)
		}
		result, ok := cABIResultType(function, name)
		if !ok {
			return nil, fmt.Errorf("C ABI function %s has unsupported result type %s", function.Name, function.Result)
		}
		params := make([]string, len(function.Parameters))
		for index, parameter := range function.Parameters {
			typ, ok := cABIParameterType(function, name, index)
			if !ok || parameter.Ownership != OwnershipValue {
				return nil, fmt.Errorf("C ABI function %s has unsupported parameter %s", function.Name, parameter.Name)
			}
			params[index] = fmt.Sprintf("%s p%d", typ, index)
		}
		if len(params) == 0 {
			params = []string{"void"}
		}
		declaration := fmt.Sprintf("%s %s(%s)\n#ifdef __cplusplus\nnoexcept\n#endif\n;\n", result, name, strings.Join(params, ", "))
		if function.MustUseResult {
			declaration = "// @must_use\n#ifdef __cplusplus\n[[nodiscard]]\n#endif\n" + declaration
		}
		declarations = append(declarations, declaration)
	}
	if len(declarations) == 0 {
		return nil, fmt.Errorf("module has no C ABI exports")
	}
	// Public declarations determine header identity. Module display names may
	// be reused by independently generated libraries (e.g. frontend modules).
	sort.Strings(declarations)
	api := cABIRecordDeclarations(module.Functions) + strings.Join(declarations, "")
	digest := sha256.Sum256([]byte(api))
	guard := fmt.Sprintf("KIR_GENERATED_CABI_%X_H_", digest)
	var out strings.Builder
	out.WriteString("#ifndef " + guard + "\n#define " + guard + "\n\n#include <stdint.h>\n#include <stdbool.h>\n\n#ifdef __cplusplus\nextern \"C\" {\n#endif\n\n")
	out.WriteString(api)
	out.WriteString("\n#ifdef __cplusplus\n}\n#endif\n\n#endif /* " + guard + " */\n")
	return []byte(out.String()), nil
}

func cABIType(typ Type) (string, bool) {
	if scalar, ok := cABIScalarType(typ); ok {
		return scalar, true
	}
	if cABIStruct(typ) {
		return cABIStructName(typ), true
	}
	return "", false
}

func cABIScalarType(typ Type) (string, bool) {
	switch typ {
	case TypeF32:
		return "float", true
	case TypeF64:
		return "double", true
	case TypeVoid:
		return "void", true
	case TypeBool:
		// The header includes <stdbool.h>, so this is C11/C17 _Bool and C++
		// bool. Their size and representation come from the selected
		// target ABI; values are 0 or 1.
		return "bool", true
	case TypeI8:
		return "int8_t", true
	case TypeI16:
		return "int16_t", true
	case TypeI32:
		return "int32_t", true
	case TypeI64:
		return "int64_t", true
	case TypeU8:
		return "uint8_t", true
	case TypeU16:
		return "uint16_t", true
	case TypeU32:
		return "uint32_t", true
	case TypeU64:
		return "uint64_t", true
	default:
		return "", false
	}
}

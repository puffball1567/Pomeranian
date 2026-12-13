package kir

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func validateNativeEnumMemberValue(e Expression) error {
	if !isNativeEnum(e.Type) || !isCIdentifier(e.Name) || e.Value != "" ||
		e.Target != "" || e.Operator != "" || e.Intrinsic != "" ||
		len(e.Arguments) != 0 || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("enum member value requires a scoped native enum and a single member identifier")
	}
	return nil
}

func cppNativeEnumMemberValue(e Expression) string {
	_, symbol, _, _ := NativeEnumInfo(e.Type)
	return "::" + symbol + "::" + e.Name
}

func nativeEnumMemberNames(module Module) map[string]bool {
	names := map[string]bool{}
	for _, f := range module.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			if e.Op != "enum-member" {
				return
			}
			_, symbol, _, _ := NativeEnumInfo(e.Type)
			for _, part := range strings.Split(symbol, "::") {
				names[part] = true
			}
			names[e.Name] = true
		})
	}
	return names
}

// Headers may define macros after declaring an enumerator. Keep its name and
// qualified type from silently resolving to a different declaration.
func cppNativeEnumMemberGuards(module Module) string {
	var code strings.Builder
	for _, name := range slices.Sorted(maps.Keys(nativeEnumMemberNames(module))) {
		fmt.Fprintf(&code, "#if defined(%s)\n#error \"A macro conflicts with native enum member access: %s\"\n#endif\n", name, name)
	}
	return code.String()
}

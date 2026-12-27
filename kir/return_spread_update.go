package kir

import (
	"fmt"
	"strings"
)

// Stage readonly scalar overrides before moving any field. This keeps old
// field reads and last-write-wins ordering while avoiding a whole-record copy.
func emitCPPReturnSpreadUpdate(e Expression, f Function, bindings map[string]string, functions map[string]Function, effects map[string]bool, padding string) (string, error) {
	if len(e.Arguments) < 2 || f.Result != e.Type || f.Throws || f.KoichiroOwnsResult {
		return "", nil
	}
	local := cppTerminalSpreadLocal(e, f)
	if local == "" {
		return "", nil
	}
	for _, patch := range e.Arguments[1:] {
		if patch.Op != "record-new" {
			return "", nil
		}
		for _, value := range patch.Arguments {
			if !nativeAggregateScalar(value.Type) || !cppReadOnlyOperand(value) {
				return "", nil
			}
		}
	}
	fields, _ := RecordInfo(e.Type)
	values := make([]string, len(fields))
	for i, field := range fields {
		value := "(" + bindings[local] + ")." + recordSlot(i)
		if cppHeapStorageValue(field.Type) {
			value = "std::move(" + value + ")"
		}
		values[i] = value
	}
	var out strings.Builder
	out.WriteString(padding + "{\n")
	next := 0
	for _, patch := range e.Arguments[1:] {
		for i, field := range patch.Fields {
			slot, _, _ := RecordFieldInfo(e.Type, field)
			_, typ, _ := RecordFieldInfo(patch.Type, field)
			expression := patch.Arguments[i]
			value, err := emitCPPExpressionWithEffects(expression, bindings, functions, effects)
			if err != nil {
				return "", err
			}
			name := fmt.Sprintf("kir_spread_update_%d", next)
			next++
			fmt.Fprintf(&out, "%s  [[maybe_unused]] const auto %s = %s;\n", padding, name, cppCoerce(typ, expression.Type, value))
			values[slot] = name
		}
	}
	fmt.Fprintf(&out, "%s  return %s{%s};\n%s}\n", padding, cppType(e.Type), strings.Join(values, ", "), padding)
	return out.String(), nil
}

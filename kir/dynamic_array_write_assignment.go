package kir

import "fmt"

// A checked scalar write projected back into its own local array can update
// the element directly. On a miss the local retains exactly its prior value.
func emitCPPDynamicWriteAssignment(s Statement, f Function, bindings, reads map[string]string,
	functions map[string]Function, effects map[string]bool, padding string) (string, error) {
	if s.Value == nil || s.Value.Op != "record-field" || s.Value.Name != "value" ||
		len(s.Value.Arguments) != 1 || s.KoichiroMove || s.MaintainsInvariant {
		return "", nil
	}
	write := s.Value.Arguments[0]
	element, vector := DynamicArrayInfo(s.Value.Type)
	if write.Op != "dynamic-write" || len(write.Arguments) != 3 ||
		!vector || !nativeAggregateScalar(element) {
		return "", nil
	}
	destination := cppEditDestination(s, write, f, bindings, functions, effects)
	if destination == "" {
		return "", nil
	}
	index, err := emitCPPExpressionWithEffects(write.Arguments[1], reads, functions, effects)
	if err != nil {
		return "", err
	}
	value, err := emitCPPExpressionWithEffects(write.Arguments[2], reads, functions, effects)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s{\n%s  const auto kir_write_index = %s;\n%s  const auto kir_write_value = %s;\n"+
		"%s  if (kir_dynamic_in_range(%s, kir_write_index)) {\n"+
		"%s    %s.at(static_cast<std::size_t>(kir_write_index)) = kir_write_value;\n%s  }\n%s}\n",
		padding, padding, index, padding, value, padding, destination, padding, destination, padding, padding), nil
}

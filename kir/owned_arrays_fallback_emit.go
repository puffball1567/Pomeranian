package kir

import "fmt"

// Reading a Box projects its payload. Keep the vector borrowed throughout
// the eager index and fallback evaluation, even for a temporary receiver.
func emitCPPOwnedFallback(e Expression, args []string) string {
	index := e.Arguments[1]
	relative := e.Op == "sequence-at-or"
	if cppNamedReceiver(e.Arguments[0]) && nativeAggregateScalar(e.Type) &&
		(index.Op == "variable" || index.Op == "constant") && cppReadOnlyOperand(e.Arguments[2]) {
		return fmt.Sprintf("kir_sequence_or<%s, true>(%s, %s, %s, %t)", cppType(e.Type), args[0], args[1], args[2], relative)
	}
	return fmt.Sprintf(`([&]() noexcept -> %s {
  const auto& kir_items = %s;
  const auto kir_index = %s;
  const auto& kir_fallback = %s;
  const auto kir_position = kir_sequence_position(kir_items.size(), kir_index, %t);
  if (kir_position >= kir_items.size()) return kir_fallback;
  return kir_items.at(kir_position).read();
}())`, cppType(e.Type), args[0], args[1], args[2], relative)
}

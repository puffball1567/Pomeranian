package kir

// The caller stages operands and rules out lengths above max_size first.
// Box moves cannot throw. On allocation failure the vector is unchanged
// and destruction of the staged owner still takes place on the false path.
func emitCPPOwnedArrayGrowth(operation string) string {
	return `
#if defined(__cpp_exceptions)
try {
#endif
  ` + operation + `;
  return true;
#if defined(__cpp_exceptions)
} catch (const std::bad_alloc&) {
  return false;
}
#endif
}())`
}

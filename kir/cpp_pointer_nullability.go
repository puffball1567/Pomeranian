package kir

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"path/filepath"
	"slices"
	"strings"
)

func (f Function) hasCPPPointerNullability() bool {
	return f.CPPNonnull != "" || f.CPPNullable
}

func hasCPPPointerNullability(functions []Function) bool {
	return slices.ContainsFunc(functions, Function.hasCPPPointerNullability)
}

// The three cases prove that Koichiro sees a nullable declaration, recognizes a
// guard, and applies @nonnull to a known-valid alias. This file is never built.
const cppNullabilityControl = `
#include <cstdlib>
int nullable_probe(int value) {
  const int* nullable_pointer = &value; // @nullable
  return *nullable_pointer;
}
int guarded_probe(int value) {
  const int* guarded_pointer = &value; // @nullable
  if (guarded_pointer == nullptr) return 0;
  return *guarded_pointer;
}
int nonnull_probe(int value) {
  // @mem probe { free: free, owner: raw }
  int* raw = (int*)malloc(sizeof(int));
  if (raw == nullptr) return 0;
  int* maybe = raw; // @nullable
  int* proven = maybe; // @nonnull
  *proven = value;
  free(raw);
  return value;
}
// @koichiro
`

func validateCPPNullabilityControl(data []byte, path string) error {
	if err := validateCPPNativeAxis(data, path, "nullability control", "ownership"); err != nil {
		return err
	}
	var report koichirogate.Report
	if err := json.Unmarshal(data, &report); err != nil {
		return fmt.Errorf("invalid Koichiro nullability control report: %w", err)
	}
	if report.Version != 1 || report.Tool != "koichiro" || report.Coverage.UnsafeVouches == nil ||
		len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("invalid Koichiro nullability control coverage")
	}
	if len(report.Findings) == 1 {
		f := report.Findings[0]
		if f.Code == "NULL_DEREF" && f.Severity == "error" && filepath.Clean(f.File) == path &&
			strings.Contains(f.Message, "'nullable_pointer'") {
			return nil
		}
	}
	return fmt.Errorf("Koichiro nullability control expected only NULL_DEREF on nullable_pointer")
}

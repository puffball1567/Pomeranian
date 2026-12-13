package main

import (
	"strings"
	"testing"
)

func TestCPPGenericLoopProgressScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		for _, row := range rows {
			if row.ID != "slices" {
				continue
			}
			if row.Status != syntaxPartial || !strings.Contains(row.Scope, "proven by integer/signedInteger/unsignedInteger/comparable constraints") || !strings.Contains(row.Scope, "owning byte strings") {
				t.Fatal("missing constraint-proven loop scope")
			}
		}
	}
	for _, row := range cppSourceCatalog() {
		if row.ID != "portable-generics" && row.ID != "for-loops" {
			continue
		}
		if !strings.Contains(row.Scope, "Generic loop arguments still exclude unconstrained parameters, move-only owners, shared handles, tasks and references") || strings.Contains(row.Remaining, "excludes strings") {
			t.Fatal("generic progress loses ownership boundary or retains obsolete string exclusion", row.ID)
		}
	}
}

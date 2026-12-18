package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendDiscardedMapMethodErrors(t *testing.T) {
	frontend := buildFrontend(t)
	for _, method := range []struct{ call, diagnostic string }{
		{"m.set(\"visits\", 1)", "Map.set returns an updated map"},
		{"m.delete(\"visits\")", "Map.delete returns an updated map"},
		{"true && m.set(\"visits\", 1)", "Map.set returns an updated map"},
	} {
		data, diagnostic, err := invoke(t, frontend, "function result(): int64 { "+
			"let m = new Map<string, int64>(); "+method.call+"; return len(m); }")
		if err == nil || len(data) != 0 || !strings.Contains(diagnostic, method.diagnostic) {
			t.Fatalf("%s: %v, %q, %q", method.call, err, diagnostic, data)
		}
	}
	const accepted = "function result(): int64 { let m = new Map<string, int64>(); " +
		"m = m.set(\"visits\", 1); mapSet(m, \"other\", 1); " +
		"const saved = m.delete(\"visits\"); return len(m) + len(saved); }"
	if _, diagnostic, err := invoke(t, frontend, accepted); err != nil {
		t.Fatalf("explicit use of Map updates: %v, %q", err, diagnostic)
	}
}

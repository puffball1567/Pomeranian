package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func TestCPPFrontendEditorBuffer(t *testing.T) {
	binary := buildFrontend(t)
	good := `function answer(): int64_t { return 42; }`
	for _, text := range []string{"", good} {
		if out, diag, err := invoke(t, binary, text, "--check-buffer"); err != nil || diag != "" || len(out) != 0 {
			t.Fatalf("editor buffer produced %q, %q, %v", out, diag, err)
		}
	}
	if out, diag, err := invoke(t, binary, good, "--library"); err == nil || len(out) != 0 ||
		!strings.Contains(diag, "library requires at least one export") {
		t.Fatalf("unchecked library input was accepted: %q, %q, %v", out, diag, err)
	}
	bad := "// blank\r\nfunction answer(): int64_t { const label = \"🐕\"; return 42 + ; }"
	offset := strings.LastIndex(bad, ";")
	if out, diag, err := invoke(t, binary, bad, "--check-buffer"); err == nil || len(out) != 0 ||
		!strings.Contains(diag, fmt.Sprintf("at byte %d", offset)) {
		t.Fatalf("malformed buffer did not have a byte position: %q, %q, %v", out, diag, err)
	}
	wrongType := `function answer(): int64_t { return "hello"; }`
	if out, diag, err := invoke(t, binary, wrongType, "--check-buffer"); err == nil || len(out) != 0 ||
		!strings.Contains(diag, "return") {
		t.Fatalf("invalid return type was accepted: %q, %q, %v", out, diag, err)
	}
}

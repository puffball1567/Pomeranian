package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendModuleConstantDiagnosticLocation(t *testing.T) {
	frontend := buildFrontend(t)
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.pome")
	imported := filepath.Join(dir, "accent.pome")
	if err := os.WriteFile(entry, []byte("import { accent } from \"./accent.pome\";\n"+
		"function result(): int64 { return accent.b == 1.0 ? 1 : 0; }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ declaration, location, diagnostic string }{
		{"export const accent = rgb(0.5, 0.5, 1.0);", ":3:23:", "module constants require an explicit type and a compile-time initializer"},
		{"export const accent: Color = rgb(0.5, 0.5, 1.0);", ":3:8:", "module constant initializer cannot call a runtime function: rgb"},
	} {
		source := "type Color = { r: float32; g: float32; b: float32 };\n" +
			"function rgb(r: float32, g: float32, b: float32): Color { return { r: r, g: g, b: b }; }\n" +
			tc.declaration + "\n"
		if err := os.WriteFile(imported, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := sourcecompiler.GenerateForNativeCheck(context.Background(), sourcecompiler.Options{
			Frontend: frontend, Emit: "cpp", Executable: true, SourceFile: entry,
		})
		if err == nil || len(out.CPP) != 0 || !strings.Contains(err.Error(), imported+tc.location) ||
			!strings.Contains(err.Error(), tc.diagnostic) {
			t.Fatalf("%s: %v", tc.declaration, err)
		}
	}
}

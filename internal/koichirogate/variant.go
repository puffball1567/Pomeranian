package koichirogate

import (
	"context"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func verifyVariantControl(ctx context.Context, o Options) error {
	if len(o.Files) != 1 || o.Checks&koichirochecks.TaggedUnions == 0 {
		return fmt.Errorf("@variant requires one generated implementation with file-wide type checking")
	}
	data, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	control, pending, err := unguardVariantProjections(string(data), o.VariantPayloads)
	if err != nil {
		return err
	}
	path := filepath.Join(o.WorkDir, "koichiro-unguarded-variant.cpp")
	if err := os.WriteFile(path, []byte(control), 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro did not reject the unguarded variant projections: %v", err)
	}
	if _, err := validateScope([]string{path}, report.Scope, o.Checks); err != nil {
		return err
	}
	for _, f := range report.Findings {
		member := pending[f.Line]
		if member != "" && f.File == path && f.Code == "TYPE_CONFUSION" && f.Severity == "error" &&
			strings.Contains(f.Message, "'item->payload."+member+"'") {
			delete(pending, f.Line)
		}
	}
	if len(pending) != 0 {
		return fmt.Errorf("Koichiro omitted an unguarded variant projection finding (%d missing)", len(pending))
	}
	return nil
}

// Leave the contract and member access in place, but remove the discriminant
// proof in a checker-only copy of every concrete projection.
func unguardVariantProjections(code string, payloads []string) (string, map[int]string, error) {
	expected := make(map[string]bool, len(payloads))
	for _, payload := range payloads {
		expected[payload] = true
	}
	lines := strings.Split(code, "\n")
	pending := make(map[int]string, len(payloads))
	for i, line := range lines {
		if !strings.HasPrefix(line, "// @variant(item->payload.") || i+1 >= len(lines) {
			continue
		}
		_, tail, found := strings.Cut(lines[i+1], " kir_variant_project_")
		if !found {
			continue
		}
		payload, _, _ := strings.Cut(tail, "(")
		member, tag := "value", "1"
		if strings.HasPrefix(payload, "union_first_") {
			member = "first"
		} else if strings.HasPrefix(payload, "union_second_") {
			member, tag = "second", "2"
		}
		test := "item->tag == " + tag
		location := "item->payload." + member
		if !expected[payload] || i+3 >= len(lines) ||
			line != "// @variant("+location+": "+test+")" ||
			lines[i+2] != "  if ("+test+") {" || lines[i+3] != "    const auto value = "+location+";" {
			return "", nil, fmt.Errorf("generated C++ contains an invalid @variant projection for %s", payload)
		}
		delete(expected, payload)
		pending[i+4] = member
		lines[i+2] = "  if (true) {"
	}
	if len(expected) != 0 {
		return "", nil, fmt.Errorf("generated C++ is missing %d @variant projections", len(expected))
	}
	return strings.Join(lines, "\n"), pending, nil
}

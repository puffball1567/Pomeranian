package nativebuild

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"os"
	"path/filepath"
	"strings"
)

// Parse a single compiler-generated -MT unit rule. Unsupported escaping
// disables reuse rather than dropping an input from the fingerprint.
func dependencyHashes(file, source string) (map[string]string, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	rule, ok := strings.CutPrefix(strings.ReplaceAll(string(raw), "\\\n", " "), "unit:")
	if !ok {
		return nil, fmt.Errorf("unexpected compiler dependency format")
	}
	rule = strings.TrimSpace(rule)
	if strings.ContainsAny(rule, "\r\n") {
		return nil, fmt.Errorf("multiple compiler dependency rules")
	}
	files := map[string]string{}
	sawSource := false
	for rule != "" {
		var word strings.Builder
		for len(rule) > 0 {
			b := rule[0]
			rule = rule[1:]
			if b == ' ' || b == '\t' {
				break
			}
			if b == '\\' || b == '$' {
				if len(rule) == 0 || b == '$' && rule[0] != '$' || b == '\\' && !strings.ContainsRune(" \t#\\", rune(rule[0])) {
					return nil, fmt.Errorf("unsupported dependency escape")
				}
				b = rule[0]
				rule = rule[1:]
			}
			word.WriteByte(b)
		}
		rule = strings.TrimLeft(rule, " \t")
		name := word.String()
		if name == source {
			sawSource = true
			continue
		}
		if !filepath.IsAbs(name) {
			name = filepath.Join(filepath.Dir(file), name)
		}
		digest, err := bundle.Digest(name)
		if err != nil {
			return nil, err
		}
		files[name] = digest
	}
	if !sawSource {
		return nil, fmt.Errorf("missing primary compiler dependency")
	}
	return files, nil
}

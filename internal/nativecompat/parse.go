package nativecompat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/puffball1567/pomeranian/internal/bundle"
)

// Use exact keys at every level. Duplicate declarations must not silently
// replace an earlier contract, including JSON-escaped spellings of a key.
func object(d *json.Decoder, field func(string) error) error {
	if token, err := d.Token(); err != nil || token != json.Delim('{') {
		return fmt.Errorf("expected a JSON object")
	}
	seen := map[string]bool{}
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok || seen[key] {
			return fmt.Errorf("invalid or duplicate key %q", key)
		}
		seen[key] = true
		if err := field(key); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
	}
	if _, err := d.Token(); err != nil {
		return err
	}
	if len(seen) == 0 {
		return fmt.Errorf("empty declaration")
	}
	return nil
}

var targetName = regexp.MustCompile(`^[a-z][a-z0-9_]*-[a-z0-9][a-z0-9_-]*$`)

func parse(data []byte) (*Declaration, error) {
	if len(data) > maxBytes || !utf8.Valid(data) {
		return nil, fmt.Errorf("expected UTF-8 within %d bytes", maxBytes)
	}
	d := json.NewDecoder(bytes.NewReader(data))
	var version int
	var decl Declaration
	err := object(d, func(key string) error {
		switch key {
		case "version":
			return d.Decode(&version)
		case "build":
			var err error
			decl.Build, err = readBuild(d)
			return err
		case "targets":
			decl.Targets = map[string]Profile{}
			return object(d, func(target string) error {
				if !targetName.MatchString(target) {
					return fmt.Errorf("expected an OS-architecture target")
				}
				var p Profile
				if err := object(d, func(k string) error { return p.readField(d, k) }); err != nil {
					return err
				}
				decl.Targets[target] = p
				return nil
			})
		}
		return fmt.Errorf("unknown declaration field")
	})
	if err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF || version != 1 || (decl.Build == nil && len(decl.Targets) == 0) {
		return nil, fmt.Errorf("expected a single version 1 declaration with build or targets")
	}
	return &decl, nil
}

func choice(d *json.Decoder, dst *string, values ...string) error {
	if err := d.Decode(dst); err != nil || !slices.Contains(values, *dst) {
		return fmt.Errorf("expected one of %s", strings.Join(values, ", "))
	}
	return nil
}

func (p *Profile) readField(d *json.Decoder, key string) error {
	switch key {
	case "compiler":
		return compilerChoice(d, &p.Compiler)
	case "stdlib":
		return choice(d, &p.Stdlib, "libstdc++", "libc++", "msvc-stl")
	case "libc":
		return choice(d, &p.Libc, "glibc", "musl", "ucrt", "libSystem", "bionic")
	case "argumentEvaluation":
		return choice(d, &p.ArgumentEvaluation, "left-to-right", "right-to-left")
	case "fileArgumentEvaluation":
		p.FileArgumentEvaluation = map[string]string{}
		return object(d, func(path string) error {
			if !bundle.ValidPath(path) || strings.ContainsAny(path, ":*?\x00\r\n") {
				return fmt.Errorf("expected a package-relative source path")
			}
			var order string
			if err := choice(d, &order, "left-to-right", "right-to-left"); err != nil {
				return err
			}
			p.FileArgumentEvaluation[path] = order
			return nil
		})
	}
	return fmt.Errorf("unknown compatibility field")
}

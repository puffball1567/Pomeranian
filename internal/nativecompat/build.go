package nativecompat

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Build describes the producer's configuration. These values are data only:
// they are never expanded into shell commands or compiler arguments.
type Build struct {
	System          string         `json:"system,omitempty"`
	Compiler        string         `json:"compiler,omitempty"`
	CompilerVersion string         `json:"compilerVersion,omitempty"`
	Standard        string         `json:"standard,omitempty"`
	Options         map[string]any `json:"options,omitempty"`
}

var (
	versionName  = regexp.MustCompile(`^[0-9]+(\.[0-9]+){0,3}$`)
	standardName = regexp.MustCompile(`^(c|gnu)((89|90|99|9x|11|1x|17|18|23|2x|2y)|\+\+(98|03|0x|11|1y|14|1z|17|2a|20|2b|23|2c|26|latest))$`)
	optionName   = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9.-]*$`)
)

func readBuild(d *json.Decoder) (*Build, error) {
	var b Build
	err := object(d, func(k string) error {
		switch k {
		case "system":
			return choice(d, &b.System, "cmake", "ninja", "make", "meson", "msbuild")
		case "compiler":
			return compilerChoice(d, &b.Compiler)
		case "compilerVersion":
			if err := d.Decode(&b.CompilerVersion); err != nil || !versionName.MatchString(b.CompilerVersion) {
				return fmt.Errorf("expected a compiler version string such as 14.0")
			}
		case "standard":
			if err := d.Decode(&b.Standard); err != nil || !standardName.MatchString(b.Standard) {
				return fmt.Errorf("expected a C or C++ standard such as c++20")
			}
		case "options":
			b.Options = map[string]any{}
			return object(d, func(name string) error {
				if !optionName.MatchString(name) {
					return fmt.Errorf("invalid build option name")
				}
				v, err := d.Token()
				if err != nil {
					return err
				}
				switch x := v.(type) {
				case string:
					if strings.ContainsAny(x, "\x00\r\n") {
						return fmt.Errorf("expected a single line")
					}
				case bool:
				default:
					return fmt.Errorf("expected a boolean or string")
				}
				b.Options[name] = v
				return nil
			})
		default:
			return fmt.Errorf("unknown build field")
		}
		return nil
	})
	if err == nil && b.CompilerVersion != "" && b.Compiler == "" {
		return nil, fmt.Errorf("compilerVersion requires compiler")
	}
	return &b, err
}

func compilerChoice(d *json.Decoder, name *string) error {
	if err := choice(d, name, "gcc", "g++", "clang", "clang++", "apple-clang", "clang-cl", "msvc"); err != nil {
		return err
	}
	switch *name {
	case "g++":
		*name = "gcc"
	case "clang++":
		*name = "clang"
	}
	return nil
}

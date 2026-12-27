package nativecompat

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Only portable compiler metadata belongs in a lock. Command lines can
// contain absolute build paths, defines with credentials and other secrets.
type Command struct {
	Compiler        string `json:"compiler,omitempty"`
	CompilerVersion string `json:"compilerVersion,omitempty"`
	Standard        string `json:"standard,omitempty"`
	Stdlib          string `json:"stdlib,omitempty"`
	Target          string `json:"target,omitempty"`
}

var driverName = regexp.MustCompile(`^(?:[a-z0-9_.]+-)*?(clang-cl|clang\+\+|clang|g\+\+|gcc|cl|cc|c\+\+)(?:-([0-9]+(?:\.[0-9]+)*))?$`)
var tripleName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)

func driverBase(s string) string {
	return strings.TrimSuffix(strings.ToLower(path.Base(strings.ReplaceAll(s, "\\", "/"))), ".exe")
}

// Driver recognizes names without resolving or invoking a program supplied
// by a package. cc and c++ can point to different compilers on different hosts.
func Driver(executable string) (family, version string) {
	match := driverName.FindStringSubmatch(driverBase(executable))
	if match == nil {
		return "unknown", ""
	}
	switch match[1] {
	case "g++", "gcc":
		return "gcc", match[2]
	case "clang++", "clang":
		return "clang", match[2]
	case "clang-cl":
		return "clang-cl", match[2]
	case "cl":
		return "msvc", match[2]
	}
	return "unknown", ""
}

func inspectCommand(args []string) (Command, error) {
	for len(args) > 0 {
		name := driverBase(args[0])
		if name != "ccache" && name != "sccache" && name != "distcc" {
			break
		}
		args = args[1:]
	}
	var c Command
	if len(args) == 0 || args[0] == "" {
		return c, fmt.Errorf("missing compiler")
	}
	c.Compiler, c.CompilerVersion = Driver(args[0])
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			return c, nil
		case a == "-o" || a == "-I" || a == "-D" || a == "-include" || a == "-isystem" || a == "-Xclang":
			i++
		case strings.HasPrefix(a, "-std=") || strings.HasPrefix(a, "/std:"):
			c.Standard = a[5:]
			if !standardName.MatchString(c.Standard) {
				return c, fmt.Errorf("unsupported language standard")
			}
		case strings.HasPrefix(a, "-stdlib="):
			c.Stdlib = strings.TrimPrefix(a, "-stdlib=")
			if c.Stdlib != "libc++" && c.Stdlib != "libstdc++" {
				return c, fmt.Errorf("unsupported C++ standard library")
			}
		case strings.HasPrefix(a, "--target="):
			c.Target = strings.TrimPrefix(a, "--target=")
			if !tripleName.MatchString(c.Target) {
				return c, fmt.Errorf("invalid target")
			}
		case a == "-target" || a == "--target":
			i++
			if i == len(args) || !tripleName.MatchString(args[i]) {
				return c, fmt.Errorf("invalid target")
			}
			c.Target = args[i]
		}
	}
	return c, nil
}

// Split the common quoted command form without invoking a shell, expanding
// variables, or reading response files. Prefer the database's arguments form.
func splitCommand(s string) ([]string, error) {
	var args []string
	var word strings.Builder
	var quote byte
	started := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == 0 && (c == ' ' || c == '\t'):
			if started {
				args = append(args, word.String())
				word.Reset()
				started = false
			}
			continue
		case c == 0 || c == '\r' || c == '\n':
			return nil, fmt.Errorf("invalid command line")
		case c == quote:
			quote = 0
		case quote == 0 && (c == '"' || c == '\''):
			quote = c
		case quote == 0 && strings.ContainsRune(";&|<>", rune(c)):
			return nil, fmt.Errorf("expected one compiler invocation")
		case c == '\\' && quote != '\'' && i+1 < len(s) && strings.ContainsRune("\\\"' \t", rune(s[i+1])):
			i++
			word.WriteByte(s[i])
		default:
			word.WriteByte(c)
		}
		started = true
	}
	if quote != 0 {
		return nil, fmt.Errorf("unterminated quote")
	}
	if started {
		args = append(args, word.String())
	}
	return args, nil
}

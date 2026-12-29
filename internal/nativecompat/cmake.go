package nativecompat

import (
	"regexp"
	"strings"
)

var cmakeInvocation = regexp.MustCompile(`(?is)^\s*([a-z_]+)\s*\((.*)\)\s*$`)
var featureStandard = regexp.MustCompile(`^(c|cxx)_std_([0-9]+)$`)

// Read literal invocations, including multiline argument lists. Never
// evaluate CMake functions, expand variables, or follow include paths.
func (b *BuildInput) scanCMake(text string) {
	var call strings.Builder
	depth := 0
	blocks := 0
	quoted, escaped, comment := false, false, false
	for _, r := range text {
		if comment {
			if r != '\n' {
				continue
			}
			comment = false
		}
		if escaped {
			escaped = false
			call.WriteRune(r)
			continue
		}
		if r == '\\' {
			escaped = true
		}
		if r == '"' {
			quoted = !quoted
		}
		if !quoted {
			switch r {
			case '#':
				comment = true
				continue
			case '(':
				depth++
			case ')':
				if depth > 0 {
					depth--
				}
				if depth == 0 {
					call.WriteRune(r)
					m := cmakeInvocation.FindStringSubmatch(call.String())
					if m != nil {
						name := strings.ToLower(m[1])
						switch name {
						case "if", "function", "macro", "while", "foreach":
							blocks++
						case "endif", "endfunction", "endmacro", "endwhile", "endforeach":
							if blocks > 0 {
								blocks--
							}
						default:
							if blocks == 0 {
								b.cmakeCall(name, m[2])
							} else {
								var branch BuildInput
								branch.cmakeCall(name, m[2])
								b.conditional(branch)
							}
						}
					}
					call.Reset()
					continue
				}
			case '\n', '\r':
				r = ' '
			}
		}
		call.WriteRune(r)
	}
}

func (b *BuildInput) cmakeCall(name, text string) {
	args, err := splitCommand(strings.ReplaceAll(text, ";", " "))
	if err != nil || len(args) == 0 {
		return
	}
	switch name {
	case "set":
		if len(args) >= 2 {
			b.setting(args[0], args[1])
		}
	case "option":
		if len(args) == 3 && args[0] == "BUILD_SHARED_LIBS" {
			b.setting(args[0], args[2])
		}
	case "target_compile_features":
		for _, arg := range args[1:] {
			if feature := featureStandard.FindStringSubmatch(arg); feature != nil {
				b.setting("CMAKE_"+strings.ToUpper(feature[1])+"_STANDARD", feature[2])
			}
		}
	case "add_compile_options", "target_compile_options", "add_link_options", "target_link_options":
		b.flags(args)
	case "set_target_properties":
		for i, arg := range args[:len(args)-1] {
			if arg == "CXX_STANDARD" || arg == "C_STANDARD" {
				b.setting("CMAKE_"+arg, args[i+1])
			}
		}
	}
}

func (b *BuildInput) setting(key, value string) {
	key, _, _ = strings.Cut(key, ":")
	switch key {
	case "CMAKE_C_COMPILER", "CMAKE_CXX_COMPILER":
		b.compiler([]string{value})
	case "CMAKE_C_STANDARD", "CMAKE_CXX_STANDARD":
		prefix := "c"
		if key == "CMAKE_CXX_STANDARD" {
			prefix = "c++"
		}
		b.flags([]string{"-std=" + prefix + value})
	case "CMAKE_C_FLAGS", "CMAKE_CXX_FLAGS":
		b.flags(strings.Fields(value))
	case "BUILD_SHARED_LIBS":
		switch strings.ToUpper(value) {
		case "1", "ON", "YES", "TRUE":
			v := true
			b.Shared = &v
		case "0", "OFF", "NO", "FALSE":
			v := false
			b.Shared = &v
		}
	}
}

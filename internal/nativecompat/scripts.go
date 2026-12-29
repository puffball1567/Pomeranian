package nativecompat

import (
	"regexp"
	"strings"
)

var assignment = regexp.MustCompile(`^(?:(?:export|override)\s+)?(CC|CXX|CFLAGS|CXXFLAGS|CPPFLAGS|LDFLAGS)\s*[:?+]?=\s*(.*)$`)

func (b *BuildInput) scanScript(text string) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	blocks := 0
	for _, line := range strings.Split(strings.ReplaceAll(text, "\\\n", " "), "\n") {
		line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
		if line == "" {
			continue
		}
		switch strings.Fields(line)[0] {
		case "if", "ifdef", "ifndef", "ifeq", "ifneq", "for", "while", "case":
			blocks++
			continue
		case "fi", "endif", "done", "esac":
			if blocks > 0 {
				blocks--
			}
			continue
		}
		if blocks > 0 {
			var branch BuildInput
			branch.scriptLine(line)
			b.conditional(branch)
		} else {
			b.scriptLine(line)
		}
	}
}

func (b *BuildInput) scriptLine(line string) {
	if m := assignment.FindStringSubmatch(line); m != nil {
		value := strings.Trim(strings.TrimSpace(m[2]), "\"'")
		args, err := splitCommand(value)
		if err != nil {
			args = nil
		}
		if m[1] == "CC" || m[1] == "CXX" {
			b.compiler(args)
		} else {
			b.flags(args)
		}
		return
	}
	args, err := splitCommand(strings.TrimLeft(line, "@-+"))
	if err != nil || len(args) == 0 {
		return
	}
	if args[0] == "exec" {
		args = args[1:]
	}
	if len(args) == 0 {
		return
	}
	compiler, _ := Driver(args[0])
	switch args[0] {
	case "$(CXX)", "${CXX}", "$CXX", "$(CC)", "${CC}", "$CC":
		b.flags(args[1:])
	case "cmake":
		for _, flag := range args[1:] {
			if key, value, ok := strings.Cut(flag, "="); ok && strings.HasPrefix(key, "-D") {
				b.setting(strings.TrimPrefix(key, "-D"), value)
			}
		}
	default:
		if compiler != "unknown" || driverBase(args[0]) == "cc" || driverBase(args[0]) == "c++" || driverBase(args[0]) == "ccache" || driverBase(args[0]) == "sccache" || driverBase(args[0]) == "distcc" {
			b.compiler(args)
		}
	}
}

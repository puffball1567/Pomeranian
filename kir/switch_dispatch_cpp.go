package kir

import (
	"fmt"
	"strings"
)

// Keep each match next to its body when a later comparison can move a
// binding. An integer dispatch index alone loses that correlation for native
// ownership checkers. An isolated default can be emitted last.
func cppSwitchMoves(cases []SwitchCase, bindings map[string]Type, functions map[string]Function) bool {
	for name, typ := range bindings {
		if !isMoveOnly(typ) {
			continue
		}
		for _, c := range cases {
			for _, e := range c.Values {
				if expressionConsumesName(e, name, functions) {
					return true
				}
			}
		}
	}
	return false
}

// A native switch supplies the break target without changing loop continues.
// Falling into a body bypasses its comparison. A middle default that falls
// through shares its suffix with later matches, so select that suffix once.
func emitCPPOrderedSwitch(out *strings.Builder, cases []SwitchCase, checks, bodies []string, index, indent string) {
	out.WriteString(indent + "switch (0) {\n" + indent + "default: {\n")
	pad := indent + "  "
	fall := index + "_fallthrough"
	hasFlag := false
	defaultIndex := -1
	for i, c := range cases {
		if c.Default && i+1 < len(cases) && (c.Fallthrough || i > 0 && cases[i-1].Fallthrough) {
			// A jump into default must skip even the labels to its right.
			out.WriteString(pad + "int " + index + " = -1;\n")
			if i > 0 && cases[i-1].Fallthrough {
				out.WriteString(pad + "if (!" + fall + ") {\n")
				emitCPPCaseSearch(out, cases[i:], checks[i:], index, pad+"  ")
				out.WriteString(pad + "}\n")
			} else {
				emitCPPCaseSearch(out, cases[i:], checks[i:], index, pad)
			}
			emitCPPCaseBodies(out, cases[i:], bodies[i:], index, pad)
			break
		}
		if c.Default {
			defaultIndex = i
			continue
		}
		// A final default is reached naturally on either fallthrough or miss.
		skipNext := c.Fallthrough && !(i+2 == len(cases) && cases[i+1].Default)
		if skipNext && !hasFlag {
			out.WriteString(pad + "bool " + fall + " = false;\n")
			hasFlag = true
		}
		condition := checks[i]
		if i > 0 && cases[i-1].Fallthrough {
			condition = fall + " || " + condition
		}
		fmt.Fprintf(out, "%sif (%s) {\n", pad, condition)
		out.WriteString(bodies[i])
		if skipNext {
			out.WriteString(pad + "  " + fall + " = true;\n")
		}
		out.WriteString(pad + "}\n")
	}
	if defaultIndex >= 0 {
		out.WriteString(pad + "{\n" + bodies[defaultIndex] + pad + "}\n")
	}
	out.WriteString(indent + "}\n" + indent + "}\n")
}

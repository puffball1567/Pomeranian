package cppbindings

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Collect named members that can be queried with offsetof. Anonymous members
// contribute their promoted names. C and C++ both forbid taking bit-field
// offsets, so those members contribute only to the enclosing size/alignment.
func cLayoutMembers(node cNode) ([]string, error) {
	members, err := cRecordMembers(node)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, member := range members {
		if member.anonymous != nil {
			nested, err := cLayoutMembers(*member.anonymous)
			if err != nil {
				return nil, err
			}
			names = append(names, nested...)
		} else if !member.field.Bitfield {
			names = append(names, member.field.Name)
		}
	}
	return names, nil
}

func (g *cGenerator) noteCRecordLayout(base string, node cNode) error {
	if _, seen := g.recordLayouts[base]; seen {
		return nil
	}
	members, err := cLayoutMembers(node)
	if err != nil {
		return err
	}
	if g.recordLayouts == nil {
		g.recordLayouts = make(map[string][]string)
	}
	g.recordLayouts[base] = members
	return nil
}

type cLayoutProbe struct {
	c, cpp, diagnostic string
}

const cLayoutProbeTag = "__pomec_internal_record_layout"

// The C translation unit supplies expected values, including pragma pack,
// packed attributes and target-dependent nested layouts. Assert those values
// in the generated C++ adapter, where headers can have a different definition.
func (g *cGenerator) cRecordLayoutChecks(ctx context.Context, options DiscoveryOptions) (string, error) {
	if len(g.recordLayouts) == 0 {
		return "", nil
	}
	var checks strings.Builder
	var probes []cLayoutProbe
	for _, base := range slices.Sorted(maps.Keys(g.recordLayouts)) {
		cppType := g.spelling(cType{base: base})
		// The adapter qualifies C names at the C++ global scope.
		cName := strings.Replace(cppType, "::", "", 1)
		fmt.Fprintf(&checks, "static_assert(std::is_standard_layout_v<%s>, \"expected a standard-layout C record\");\n", cppType)
		probes = append(probes,
			cLayoutProbe{"sizeof(" + cName + ")", "sizeof(" + cppType + ")", "size of " + cName},
			cLayoutProbe{"_Alignof(" + cName + ")", "alignof(" + cppType + ")", "alignment of " + cName})
		for _, member := range g.recordLayouts[base] {
			probes = append(probes,
				cLayoutProbe{
					fmt.Sprintf("__builtin_offsetof(%s, %s)", cName, member),
					fmt.Sprintf("offsetof(%s, %s)", cppType, member),
					"offset of " + cName + "." + member,
				},
				cLayoutProbe{
					fmt.Sprintf("sizeof(((%s *)0)->%s)", cName, member),
					fmt.Sprintf("sizeof(std::declval<%s>().%s)", cppType, member),
					"member size of " + cName + "." + member,
				})
		}
	}
	var unit strings.Builder
	unit.WriteString(cInclude(g.config))
	fmt.Fprintf(&unit, "enum %s {\n", cLayoutProbeTag)
	for i, probe := range probes {
		fmt.Fprintf(&unit, "%s_%d = %s,\n", cLayoutProbeTag, i, probe.c)
	}
	unit.WriteString("};\n")
	root, err := readCDeclarationAST(ctx, g.config, unit.String(), cLayoutProbeTag, options)
	if err != nil {
		return "", fmt.Errorf("C record layout probes: %w", err)
	}
	if root.Kind != "EnumDecl" || root.Name != cLayoutProbeTag || len(root.Inner) != len(probes) {
		return "", fmt.Errorf("Clang did not produce the C record layout probes")
	}
	for i, item := range root.Inner {
		if item.Kind != "EnumConstantDecl" || item.Name != cLayoutProbeTag+"_"+strconv.Itoa(i) {
			return "", fmt.Errorf("invalid C record layout probe %s", item.Name)
		}
		value, err := strconv.ParseUint(cLayoutConstant(item), 10, 64)
		if err != nil {
			return "", fmt.Errorf("C record layout probe did not resolve %s", probes[i].diagnostic)
		}
		fmt.Fprintf(&checks, "static_assert(%s == %dULL, %s);\n", probes[i].cpp, value,
			strconv.Quote("C record layout mismatch: "+probes[i].diagnostic))
	}
	return checks.String(), nil
}

func cLayoutConstant(node cNode) string {
	for {
		if node.Kind == "ConstantExpr" {
			value, _ := node.Value.(string)
			return value
		}
		if len(node.Inner) != 1 {
			return ""
		}
		node = node.Inner[0]
	}
}

package cppbindings

import (
	"fmt"
	"slices"
	"strings"

	"github.com/puffball1567/pomeranian/kir"
)

func (g *cGenerator) writeCHeader(out *strings.Builder) {
	// Clang's C-linkage warning can flag a C aggregate with const members
	// when the header is parsed in C++ mode. Scope it to this C header and
	// check that each projected result can be returned as a trivial value.
	if len(g.recordReturns) != 0 {
		out.WriteString("#if defined(__clang__)\n#pragma clang diagnostic push\n#pragma clang diagnostic ignored \"-Wreturn-type-c-linkage\"\n#endif\n")
	}
	fmt.Fprintf(out, "extern \"C\" {\n%s}\n", cInclude(g.config))
	if len(g.recordReturns) != 0 {
		out.WriteString("#if defined(__clang__)\n#pragma clang diagnostic pop\n#endif\n")
		for _, typ := range slices.Compact(slices.Sorted(slices.Values(g.recordReturns))) {
			fmt.Fprintf(out, "static_assert(std::is_standard_layout_v<%s> &&\n"+
				"              std::is_trivially_copy_constructible_v<%s> &&\n"+
				"              std::is_trivially_move_constructible_v<%s> &&\n"+
				"              std::is_trivially_destructible_v<%s>, \"expected a trivial C record result\");\n", typ, typ, typ, typ)
		}
	}
}

// A native aggregate is initialized in declaration order. KIR describes a
// structural value, whose canonical field order can differ from the header.
func (g *cGenerator) recordArgument(typ cType, leaves []kir.CRecordLeaf, name, parameter string) (string, []string, error) {
	inputs := make(map[string]string, len(leaves))
	signature := make([]string, 0, len(leaves))
	for i, leaf := range leaves {
		input := fmt.Sprintf("%s_%d", parameter, i)
		inputs[name+"."+strings.Join(leaf.Path, ".")] = input
		signature = append(signature, g.native(leaf.Type)+" "+input)
	}
	value, err := g.cAggregateInitializer(typ, nil, name, inputs)
	if err != nil {
		return "", nil, err
	}
	if len(inputs) != 0 {
		return "", nil, fmt.Errorf("C aggregate %s did not initialize every projected member", typ.base)
	}
	return g.spelling(typ) + " " + name + value + ";", signature, nil
}

func (g *cGenerator) cAggregateInitializer(typ cType, bounds []uint64, path string, inputs map[string]string) (string, error) {
	if input, ok := inputs[path]; ok {
		delete(inputs, path)
		// Use the member's native type, including for scalar aliases whose
		// fixed-width KIR representation can differ from the C target type.
		return fmt.Sprintf("static_cast<std::remove_cv_t<decltype(%s)>>(%s)", path, input), nil
	}
	var items []string
	if len(bounds) != 0 {
		for i := range bounds[0] {
			value, err := g.cAggregateInitializer(typ, bounds[1:], fmt.Sprintf("%s[%d]", path, i), inputs)
			if err != nil {
				return "", err
			}
			items = append(items, value)
		}
	} else {
		record, ok := g.index.tags[typ.base]
		if !ok || record.Tag == "union" || !record.Complete {
			return "", fmt.Errorf("cannot initialize C member %s of type %s", path, typ.base)
		}
		return g.cRecordInitializer(record, path, inputs)
	}
	return "{" + strings.Join(items, ", ") + "}", nil
}

func (g *cGenerator) cRecordInitializer(record cNode, path string, inputs map[string]string) (string, error) {
	members, err := cRecordMembers(record)
	if err != nil {
		return "", err
	}
	// An anonymous member occupies one initializer slot, although its fields
	// use promoted names. C++ requires the whole list to be positional when
	// one element cannot use a designator.
	positional := slices.ContainsFunc(members, func(member cRecordMember) bool { return member.anonymous != nil })
	items := make([]string, 0, len(members))
	for _, member := range members {
		if member.anonymous != nil {
			value, err := g.cRecordInitializer(*member.anonymous, path, inputs)
			if err != nil {
				return "", err
			}
			items = append(items, value)
			continue
		}
		field := member.field
		native, extents, err := g.recordFieldDeclarator(field.Type.Qual)
		if err != nil {
			return "", err
		}
		value, err := g.cAggregateInitializer(native, extents, path+"."+field.Name, inputs)
		if err != nil {
			return "", err
		}
		if !positional {
			value = "." + field.Name + " = " + value
		}
		items = append(items, value)
	}
	return "{" + strings.Join(items, ", ") + "}", nil
}

package cppbindings

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
)

const maxCASTBytes = 256 * 1024 * 1024

type cNode struct {
	ID       string        `json:"id"`
	Kind     string        `json:"kind"`
	Name     string        `json:"name"`
	Tag      string        `json:"tagUsed"`
	Complete bool          `json:"completeDefinition"`
	Bitfield bool          `json:"isBitfield"`
	Implicit bool          `json:"isImplicit"`
	Variadic bool          `json:"variadic"`
	Value    any           `json:"value"`
	Type     discoveryType `json:"type"`
	Decl     *cNode        `json:"decl"`
	Owned    *cNode        `json:"ownedTagDecl"`
	Inner    []cNode       `json:"inner"`
	Minimum  uint64        `json:"-"`
}

type cIndex struct {
	typedefs  map[string]cNode
	tags      map[string]cNode // "struct X", "union X" or "enum X"
	functions map[string][]cNode
	variables map[string]cNode
	spelling  map[string]string // canonical tag to an accepted C++ spelling
}

// cType is a resolved C type without qualifiers on the outer value.
type cType struct {
	base  string
	stars int
	// constant describes the innermost pointee, or the value when stars is zero.
	constant bool
}

func parseCHeader(ctx context.Context, h CHeader, constants []string, o DiscoveryOptions) (cIndex, error) {
	var unit strings.Builder
	unit.WriteString(cInclude(h))
	for i, name := range constants {
		fmt.Fprintf(&unit, "__typeof__(%s) pomec_constant_%d = (%s);\n", name, i, name)
	}
	root, err := readCDeclarationAST(ctx, h, unit.String(), "", o)
	if err != nil {
		return cIndex{}, err
	}
	index := cIndex{map[string]cNode{}, map[string]cNode{}, map[string][]cNode{}, map[string]cNode{}, map[string]string{}}
	anonymous := map[string]cNode{}
	for _, node := range root.Inner {
		switch node.Kind {
		case "RecordDecl", "EnumDecl":
			if node.Name == "" {
				anonymous[node.ID] = node
				continue
			}
			tag := node.Tag
			if node.Kind == "EnumDecl" {
				tag = "enum"
			}
			key := tag + " " + node.Name
			if previous, ok := index.tags[key]; !ok || !previous.Complete && len(previous.Inner) == 0 {
				index.tags[key] = node
			}
			if index.spelling[key] == "" {
				index.spelling[key] = tag + " ::" + node.Name
			}
		case "TypedefDecl":
			index.typedefs[node.Name] = node
			// `typedef struct { ... } Name` gives the unnamed tag its typedef name.
			for at := &node; at != nil; {
				if at.Owned != nil {
					if tag, ok := anonymous[at.Owned.ID]; ok {
						index.tags[node.Type.Qual] = tag
						index.spelling[node.Type.Qual] = "::" + node.Name
					}
				}
				if len(at.Inner) == 0 {
					break
				}
				at = &at.Inner[0]
			}
		case "FunctionDecl":
			index.functions[node.Name] = append(index.functions[node.Name], node)
		case "VarDecl":
			index.variables[node.Name] = node
		}
	}
	return index, nil
}

func readCDeclarationAST(ctx context.Context, h CHeader, unit, filter string, o DiscoveryOptions) (cNode, error) {
	args, err := discoveryClangArgs(o)
	if err != nil {
		return cNode{}, err
	}
	args[1], args[2] = "c", "-std="+h.standard()
	if filter != "" {
		args = append(args[:len(args)-1], "-Xclang", "-ast-dump-filter="+filter, "-")
	}
	clang := o.Clang
	if clang == "" {
		clang = "clang++"
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	out, diagnostic := discoveryBuffer{limit: maxCASTBytes, cancel: cancel}, discoveryBuffer{limit: 64 * 1024}
	command := exec.CommandContext(ctx, clang, args...)
	command.Stdin, command.Stdout, command.Stderr = strings.NewReader(unit), &out, &diagnostic
	err = command.Run()
	if out.exceeded {
		return cNode{}, fmt.Errorf("C declarations in %s exceed 256 MiB", h.Header)
	}
	if err != nil {
		return cNode{}, fmt.Errorf("Clang could not read %s: %w\n%s", h.Header, err, diagnostic.String())
	}
	var root cNode
	if err := json.NewDecoder(&out).Decode(&root); err != nil {
		return cNode{}, fmt.Errorf("invalid Clang declarations: %w", err)
	}
	return root, nil
}

// resolve follows typedefs while retaining pointer depth and pointee constness.
func (x cIndex) resolve(spelling string) (cType, error) {
	return x.resolveType(spelling, 0)
}

func (x cIndex) resolveType(spelling string, depth int) (cType, error) {
	unsupported := fmt.Errorf("unsupported C type %q", spelling)
	if depth > 32 || strings.ContainsAny(spelling, "()[],") {
		return cType{}, unsupported
	}
	head, pointers, _ := strings.Cut(spelling, "*")
	var result cType
	if strings.Contains(spelling, "*") {
		result.stars = 1 + strings.Count(pointers, "*")
	}
	for _, word := range strings.Fields(strings.ReplaceAll(pointers, "*", " ")) {
		// Qualifiers on a pointer itself do not change a by-value argument. An
		// intermediate const still forbids replacing that pointer.
		if word != "const" && word != "restrict" && word != "__restrict" {
			return cType{}, unsupported
		}
	}
	var words []string
	for _, word := range strings.Fields(head) {
		switch word {
		case "const":
			result.constant = true
		case "volatile", "_Atomic":
			return cType{}, unsupported
		default:
			words = append(words, word)
		}
	}
	result.base = strings.Join(words, " ")
	if len(words) != 1 {
		return result, nil
	}
	definition, ok := x.typedefs[result.base]
	if !ok {
		return result, nil
	}
	inner, err := x.resolveType(definition.Type.Qual, depth+1)
	if err != nil {
		return cType{}, err
	}
	if inner.stars != 0 {
		// `const Handle` qualifies the pointer when Handle is a pointer typedef.
		result.constant = inner.constant
	} else {
		result.constant = result.constant || inner.constant
	}
	result.base, result.stars = inner.base, result.stars+inner.stars
	return result, nil
}

var cScalarTypes = map[string]kir.Type{
	"_Bool": kir.TypeBool, "bool": kir.TypeBool,
	"signed char": kir.TypeI8, "short": kir.TypeI16, "int": kir.TypeI32, "long": kir.TypeI64, "long long": kir.TypeI64,
	"unsigned char": kir.TypeU8, "unsigned short": kir.TypeU16, "unsigned int": kir.TypeU32,
	"unsigned long": kir.TypeU64, "unsigned long long": kir.TypeU64,
	"float": kir.TypeF32, "double": kir.TypeF64,
}

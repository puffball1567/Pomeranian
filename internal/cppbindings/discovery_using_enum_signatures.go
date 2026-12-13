package cppbindings

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

const usingEnumSignatureProbe = "__pomeranian_enum_signature"

func (x discoveryIndex) needsUsingEnumSignature(f discoveryNode) bool {
	if f.Kind != "FunctionDecl" || f.Mangled == "" || f.Mangled == f.Name {
		return false
	}
	needsResolution := func(spelling string) bool {
		t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(spelling), "&"))
		t = strings.TrimSpace(strings.TrimPrefix(t, "const "))
		t = strings.TrimPrefix(t, "::")
		if t == "void" || !validDiscoveryTypeName(t) {
			return false
		}
		for _, scalar := range discoveryScalars {
			if t == scalar.native || t == x.probes[scalar.name] {
				return false
			}
		}
		// The filtered declaration can lack its lexical scope. A matching
		// globally indexed type name is therefore not evidence of identity.
		return true
	}
	if result, _, err := discoveryFunctionShape(f.Type.Qual); err == nil && needsResolution(result) {
		return true
	}
	for _, n := range f.Inner {
		if n.Kind == "ParmVarDecl" && needsResolution(discoveryDeclaredType(n.Type)) {
			return true
		}
	}
	return false
}

// The type tree of an unambiguous C++ function address retains the enum
// declaration through inherited names, typedefs and namespace re-exports.
func queryUsingEnumSignature(ctx context.Context, cancel context.CancelFunc, o DiscoveryOptions, args []string,
	header, symbol string, function *discoveryNode, remaining *int) error {
	expression := "decltype(&::" + symbol + ")"
	source := discoveryTranslationUnit(header) +
		"namespace " + usingEnumSignatureProbe + " { using Signature = " + expression + "; }\n"
	data, err := filteredDiscoveryDump(ctx, cancel, o.Clang, args, source, usingEnumSignatureProbe, remaining)
	if err != nil {
		var exit *exec.ExitError
		if ctx.Err() == nil && errors.As(err, &exit) && exit.ExitCode() == 1 {
			// Some declarations cannot be named as function addresses.
			// Leave them to the ordinary binding validation.
			return nil
		}
		return fmt.Errorf("resolve native enum signature for %s: %w", symbol, err)
	}
	nodes, err := discoveryJSONStream(data)
	if err != nil {
		return err
	}
	for _, n := range nodes {
		if n.Kind != "NamespaceDecl" || n.Name != usingEnumSignatureProbe {
			continue
		}
		for _, alias := range n.Inner {
			if alias.Kind == "TypeAliasDecl" && alias.Name == "Signature" && alias.Type.Qual == expression {
				applyUsingEnumSignature(function, alias)
			}
		}
	}
	return nil
}

func applyUsingEnumSignature(function *discoveryNode, alias discoveryNode) {
	if len(alias.Inner) != 1 || alias.Inner[0].Kind != "DecltypeType" {
		return
	}
	var signature discoveryNode
	for _, node := range alias.Inner[0].Inner {
		if node.Kind == "PointerType" && len(node.Inner) == 1 {
			signature = node.Inner[0]
		}
	}
	if signature.Kind != "FunctionProtoType" || signature.Type.Qual != function.Type.Qual || len(signature.Inner) == 0 {
		return
	}
	var parameters []*discoveryNode
	for i := range function.Inner {
		if n := &function.Inner[i]; n.Kind == "ParmVarDecl" {
			parameters = append(parameters, n)
		}
	}
	if len(signature.Inner) != len(parameters)+1 {
		return
	}
	if result := usingEnumSignatureSpelling(signature.Inner[0]); result != "" {
		function.Type.Qual = usingSignatureResult(function.Type.Qual, result)
	}
	for i, parameter := range parameters {
		if canonical := usingEnumSignatureSpelling(signature.Inner[i+1]); canonical != "" {
			parameter.Type = discoveryType{Qual: canonical}
		}
	}
}

func usingSignatureResult(qualified, result string) string {
	original, _, err := discoveryFunctionShape(qualified)
	if err == nil {
		if strings.HasPrefix(qualified, original+" ") {
			return result + qualified[len(original):]
		}
		if strings.HasPrefix(qualified, "auto ") && strings.HasSuffix(qualified, "-> "+original) {
			return qualified[:len(qualified)-len(original)] + result
		}
	}
	return qualified
}

func usingEnumSignatureSpelling(node discoveryNode) string {
	var readonly, reference bool
	for {
		switch node.Kind {
		case "ElaboratedType", "UsingType", "TypedefType", "ParenType":
		case "LValueReferenceType":
			reference = true
		case "QualType":
			if node.Qualifiers != "const" {
				return ""
			}
			readonly = true
		case "EnumType":
			name := strings.TrimPrefix(discoveryDeclaredType(node.Type), "::")
			if !validDiscoveryTypeName(name) {
				return ""
			}
			if reference {
				if !readonly {
					return ""
				}
				return "const ::" + name + "&"
			}
			if readonly {
				return ""
			}
			return "::" + name
		default:
			return ""
		}
		if len(node.Inner) != 1 {
			return ""
		}
		node = node.Inner[0]
	}
}

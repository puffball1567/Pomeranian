package cppbindings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/puffball1567/pomeranian/kir"
)

const discoveredUsingEnumOverload = "PomeranianUsingEnumOverload"

func queryUsingEnumOverload(ctx context.Context, cancel context.CancelFunc, o DiscoveryOptions, args []string,
	header string, selection DiscoverySelection, visible []discoveryNode, remaining *int) (discoveryNode, error) {
	result, parameters, ok := usingEnumOverloadSignature(header, selection)
	if !ok {
		return discoveryNode{}, nil
	}
	leaf := discoveryShortName(selection.Symbol)
	probe := "__pomeranian_enum_overload_" + leaf
	source := discoveryTranslationUnit(header) + "namespace "
	offset := len(source)
	source += probe + " {\nusing ::" + selection.Symbol + ";\n" +
		"using Function = " + result + " (*)(" + strings.Join(parameters, ", ") + ");\n" +
		"using Selection = decltype(static_cast<Function>(&::" + selection.Symbol + "));\n}\n"
	data, err := filteredDiscoveryDump(ctx, cancel, o.Clang, args, source, leaf, remaining)
	if err != nil {
		return discoveryNode{}, fmt.Errorf("resolve native enum overload for %s: %w", selection.Symbol, err)
	}
	candidates, _, err := readNamespaceUsingDeclarations(data, leaf, probe, offset)
	if err != nil {
		return discoveryNode{}, err
	}
	id, err := readUsingEnumOverloadID(data, probe, offset)
	if err != nil || id == "" {
		return discoveryNode{}, err
	}
	for _, candidate := range candidates {
		if candidate.ID != id || candidate.Kind != "FunctionDecl" ||
			candidate.Mangled == "" || candidate.Mangled == candidate.Name {
			continue
		}
		for _, original := range visible {
			if original.Kind == candidate.Kind && original.Mangled == candidate.Mangled {
				return normalizeUsingEnumOverload(candidate, result, parameters), nil
			}
		}
	}
	return discoveryNode{}, nil
}

// The pointer chooses the exact signature before the normal noexcept and
// catalog checks. Omitted passing modes keep ordinary overload discovery.
func usingEnumOverloadSignature(header string, selection DiscoverySelection) (string, []string, bool) {
	sig := selection.Signature
	if sig == nil || sig.Receiver != "" || sig.ReceiverQualifier != "" || selection.ResultPassing != "" ||
		len(sig.Parameters) != len(sig.ParameterPassing) {
		return "", nil, false
	}
	spelling := func(t kir.Type) string {
		if h, name, _, ok := kir.NativeEnumInfo(t); ok && h == header && validDiscoveryTypeName(name) {
			return "::" + name
		}
		for _, scalar := range discoveryScalars {
			if scalar.typ == t {
				return scalar.native
			}
		}
		return ""
	}
	result := "void"
	if sig.Result != kir.TypeVoid {
		result = spelling(sig.Result)
		if result == "" {
			return "", nil, false
		}
	}
	parameters := make([]string, 0, len(sig.Parameters))
	for i, t := range sig.Parameters {
		parameter := spelling(t)
		if parameter == "" {
			return "", nil, false
		}
		switch sig.ParameterPassing[i] {
		case "value":
		case "const-ref":
			parameter = "const " + parameter + "&"
		default:
			return "", nil, false
		}
		parameters = append(parameters, parameter)
	}
	return result, parameters, true
}

func readUsingEnumOverloadID(data []byte, probe string, offset int) (string, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	for {
		var n struct {
			Kind, Name string
			Loc        *discoveryLocation
			Inner      []discoveryNode
		}
		if err := decoder.Decode(&n); err != nil {
			if err == io.EOF {
				return "", nil
			}
			return "", fmt.Errorf("filtered Clang overload AST: %w", err)
		}
		if n.Kind != "NamespaceDecl" || n.Name != probe || n.Loc == nil || n.Loc.File != "<stdin>" ||
			n.Loc.Offset == nil || *n.Loc.Offset != offset {
			continue
		}
		for _, alias := range n.Inner {
			if alias.Kind != "TypeAliasDecl" || alias.Name != "Selection" || len(alias.Inner) != 1 {
				continue
			}
			deduction := alias.Inner[0]
			if deduction.Kind != "DecltypeType" || len(deduction.Inner) == 0 || deduction.Inner[0].Kind != "CXXStaticCastExpr" {
				continue
			}
			expr := deduction.Inner[0]
			for len(expr.Inner) == 1 {
				expr = expr.Inner[0]
			}
			if expr.Kind == "DeclRefExpr" && expr.ReferencedDecl != nil && expr.ReferencedDecl.Kind == "FunctionDecl" {
				return expr.ReferencedDecl.ID, nil
			}
		}
	}
}

func normalizeUsingEnumOverload(function discoveryNode, result string, parameters []string) discoveryNode {
	n := 0
	for i := range function.Inner {
		if function.Inner[i].Kind != "ParmVarDecl" {
			continue
		}
		if n == len(parameters) {
			return discoveryNode{}
		}
		function.Inner[i].Type = discoveryType{Qual: parameters[n]}
		n++
	}
	if n != len(parameters) {
		return discoveryNode{}
	}
	function.Type.Qual = usingSignatureResult(function.Type.Qual, result)
	return function
}

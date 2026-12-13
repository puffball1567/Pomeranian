package cppbindings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

type namespaceFunctionAST struct {
	ID, Kind, Name string
	Loc            *discoveryLocation
	Target         struct{ ID, Kind, Name string }
	Inner          []json.RawMessage
}

// The synthetic using declaration brings in exactly the overloads that are
// visible under the public name. Correlate its shadow targets with declarations
// from the same Clang process to retain parameter types and storage details.
func readNamespaceUsingDeclarations(data []byte, leaf, probe string, offset int) ([]discoveryNode, bool, error) {
	functions := make(map[string]json.RawMessage)
	var targets []string
	hasType := false
	found := false
	var visit func(json.RawMessage, int) error
	visit = func(raw json.RawMessage, depth int) error {
		if depth > 256 {
			return fmt.Errorf("Clang namespace inventory exceeds limits")
		}
		var node namespaceFunctionAST
		if err := json.Unmarshal(raw, &node); err != nil {
			return err
		}
		switch node.Kind {
		case "NamespaceDecl", "LinkageSpecDecl":
			if node.Kind == "NamespaceDecl" && node.Name == probe && node.Loc != nil && node.Loc.File == "<stdin>" && node.Loc.Offset != nil && *node.Loc.Offset == offset {
				var err error
				targets, hasType, err = node.usingTargets(leaf)
				found = true
				return err
			}
			for _, child := range node.Inner {
				if err := visit(child, depth+1); err != nil {
					return err
				}
			}
		case "FunctionDecl", "FunctionTemplateDecl":
			if node.Name == leaf && node.ID != "" {
				functions[node.ID] = raw
			}
		}
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	for {
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			if err == io.EOF {
				break
			}
			return nil, false, err
		}
		if err := visit(raw, 0); err != nil {
			return nil, false, err
		}
	}
	if !found {
		return nil, false, fmt.Errorf("Clang did not report the namespace using probe")
	}
	result := make([]discoveryNode, 0, len(targets))
	for _, id := range targets {
		raw, ok := functions[id]
		if !ok {
			return nil, false, fmt.Errorf("Clang did not report a visible overload declaration for %s", leaf)
		}
		var function discoveryNode
		if err := json.Unmarshal(raw, &function); err != nil {
			return nil, false, err
		}
		result = append(result, function)
	}
	return result, hasType, nil
}

func (node namespaceFunctionAST) usingTargets(leaf string) ([]string, bool, error) {
	var targets []string
	hasType := false
	for _, child := range node.Inner {
		var shadow namespaceFunctionAST
		if err := json.Unmarshal(child, &shadow); err != nil {
			return nil, false, err
		}
		if shadow.Kind != "UsingShadowDecl" {
			continue
		}
		switch shadow.Target.Kind {
		case "FunctionDecl", "FunctionTemplateDecl":
			if shadow.Target.ID == "" || shadow.Target.Name != leaf {
				return nil, false, fmt.Errorf("Clang reported an unexpected target for %s", leaf)
			}
			targets = append(targets, shadow.Target.ID)
		case "EnumDecl", "TypedefDecl", "TypeAliasDecl":
			hasType = hasType || shadow.Target.Name == leaf
		}
	}
	return targets, hasType, nil
}

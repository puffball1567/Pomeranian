package cppbindings

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

// AutomaticHeader discovers the requested declarations from one registered
// header. Selections carry the same per-declaration contracts as a plan.
type AutomaticHeader struct {
	Name        string               `json:"name"`
	Header      string               `json:"header"`
	Namespace   string               `json:"namespace,omitempty"`
	TrustReason string               `json:"trustReason,omitempty"`
	Selections  []DiscoverySelection `json:"selections,omitempty"`
}

type ImportRequest struct{ Library, Name string }

func (h AutomaticHeader) selection(name string) DiscoverySelection {
	symbol := name
	if h.Namespace != "" {
		symbol = h.Namespace + "::" + name
	}
	return DiscoverySelection{Name: name, Symbol: symbol, TrustReason: h.TrustReason, scalarOnly: true}
}

func ValidateAutomaticHeaders(headers []AutomaticHeader) error {
	if len(headers) > MaxFunctions {
		return fmt.Errorf("automatic C++ imports exceed 256 headers")
	}
	seen := make(map[string]bool)
	for _, h := range headers {
		if seen[h.Name] {
			return fmt.Errorf("duplicate automatic C++ library %q", h.Name)
		}
		seen[h.Name] = true
		if h.Namespace != "" {
			for _, part := range strings.Split(h.Namespace, "::") {
				if !cppdefine.IsIdentifier(part) {
					return fmt.Errorf("invalid C++ namespace %q for %s", h.Namespace, h.Name)
				}
			}
		}
		plan := DiscoveryPlan{Version: 1, Library: h.Name, Header: h.Header, Functions: h.Selections}
		if len(h.Selections) != 0 {
			if err := validateDiscoveryPlan(plan); err != nil {
				return fmt.Errorf("reviewed selections for C++ library %q: %w", h.Name, err)
			}
		}
		if h.TrustReason != "" || len(h.Selections) == 0 {
			plan.Functions = []DiscoverySelection{h.selection("AutoImportProbe")}
			if err := validateDiscoveryPlan(plan); err != nil {
				return fmt.Errorf("automatic C++ library %q: %w", h.Name, err)
			}
		}
	}
	return nil
}

// WithAutomatic discovers requested names, using existing explicit entries
// first. Unconfigured libraries retain the frontend's missing-binding error.
func WithAutomatic(ctx context.Context, explicit *Catalog, headers []AutomaticHeader, requests []ImportRequest, options DiscoveryOptions) (*Catalog, error) {
	if err := ValidateAutomaticHeaders(headers); err != nil {
		return nil, err
	}
	result := &Catalog{libraries: make(map[string]map[string]kir.Function), enumTypes: make(map[string]map[string]enumBinding)}
	count := 0
	var discovered []ImportRequest
	enumNames := make(map[kir.Type]string)
	if explicit != nil {
		for lib, entries := range explicit.libraries {
			copy := make(map[string]kir.Function, len(entries))
			for name, function := range entries {
				copy[name] = function
			}
			result.libraries[lib] = copy
			count += len(entries)
		}
		for lib, entries := range explicit.enumTypes {
			copy := make(map[string]enumBinding, len(entries))
			for name, binding := range entries {
				copy[name] = binding
			}
			result.enumTypes[lib] = copy
			count += len(entries)
		}
	}
	for _, header := range headers {
		plan := DiscoveryPlan{Version: 1, Library: header.Name, Header: header.Header}
		names := make(map[string]bool)
		reviewed := make(map[string]DiscoverySelection, len(header.Selections))
		for _, selection := range header.Selections {
			reviewed[selection.Name] = selection
		}
		entries := result.libraries[header.Name]
		types := result.enumTypes[header.Name]
		for _, request := range requests {
			if request.Library != header.Name || names[request.Name] ||
				entries[request.Name].ForeignCPP != nil || types[request.Name].typ != "" {
				continue
			}
			names[request.Name] = true
			selection, found := reviewed[request.Name]
			if !found {
				if header.TrustReason == "" {
					return nil, fmt.Errorf("C++ import %q from %q is not a reviewed selection", request.Name, header.Name)
				}
				selection = header.selection(request.Name)
			}
			plan.Functions = append(plan.Functions, selection)
		}
		if len(plan.Functions) == 0 {
			continue
		}
		if len(plan.Functions) > MaxFunctions-count {
			return nil, fmt.Errorf("C++ bindings exceed 256 declarations")
		}
		data, bindings, err := discover(ctx, plan, options, true)
		if err != nil {
			return nil, fmt.Errorf("automatic C++ import from %q: %w", header.Name, err)
		}
		if len(data) != 0 {
			catalog, err := Decode(bytes.NewReader(data))
			if err != nil {
				return nil, err
			}
			if entries == nil {
				entries = make(map[string]kir.Function)
				result.libraries[header.Name] = entries
			}
			for name, function := range catalog.libraries[header.Name] {
				entries[name] = function
				discovered = append(discovered, ImportRequest{header.Name, name})
				count++
			}
		}
		if len(bindings.enums) != 0 {
			if types == nil {
				types = make(map[string]enumBinding)
				result.enumTypes[header.Name] = types
			}
			for _, e := range bindings.enums {
				types[e.name] = e.enumBinding
				discovered = append(discovered, ImportRequest{header.Name, e.name})
				count++
			}
		}
		for typ, name := range bindings.enumNames {
			enumNames[typ] = name
		}
	}
	if count == 0 {
		return nil, nil
	}
	if err := result.unifyAutomaticEnums(ctx, discovered, enumNames, explicit, options); err != nil {
		return nil, err
	}
	return result, nil
}

func automaticValue(t kir.Type, linkage string) bool {
	switch t {
	case kir.TypeBool, kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64,
		kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64, kir.TypeF32, kir.TypeF64:
		return true
	}
	_, _, _, enum := kir.NativeEnumInfo(t)
	return linkage != "c" && enum
}

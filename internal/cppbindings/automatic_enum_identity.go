package cppbindings

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/puffball1567/pomeranian/kir"
)

func (x discoveryIndex) automaticEnumNames(bindings discoveredBindings) map[kir.Type]string {
	names := make(map[kir.Type]string)
	add := func(t kir.Type) {
		if _, symbol, _, ok := kir.NativeEnumInfo(t); ok {
			if e, found := x.enums[symbol]; found {
				name := discoveryEnumIdentity(e.node)
				if name == "" {
					name = discoveryQualified(x.enumPublicScope(e.scope), e.node.Name)
				}
				if validDiscoveryTypeName(name) {
					names[t] = name
				}
			}
		}
	}
	for _, e := range bindings.enums {
		add(e.typ)
	}
	for _, f := range bindings.functions {
		add(f.Result)
		for _, parameter := range f.Parameters {
			add(parameter.Type)
		}
	}
	return names
}

type enumTypeKey struct {
	symbol     string
	underlying kir.Type
	unscoped   bool
}

func (c *Catalog) unifyAutomaticEnums(ctx context.Context, entries []ImportRequest, names map[kir.Type]string, explicit *Catalog, options DiscoveryOptions) error {
	normalized, err := automaticEnumCanonicalTypes(ctx, names, explicitEnumTypes(explicit), options)
	if err != nil || len(normalized) == 0 {
		return err
	}
	for _, entry := range entries {
		types := c.enumTypes[entry.Library]
		if binding, found := types[entry.Name]; found {
			if shared, ok := normalized[binding.typ]; ok {
				binding.typ, binding.members = shared.typ, shared.members
				types[entry.Name] = binding
			}
			continue
		}
		functions := c.libraries[entry.Library]
		function := functions[entry.Name]
		function.Result = canonicalEnumType(function.Result, normalized)
		for i := range function.Parameters {
			p := &function.Parameters[i]
			p.Type = canonicalEnumType(p.Type, normalized)
		}
		functions[entry.Name] = function
	}
	return nil
}

func canonicalEnumType(t kir.Type, canonical map[kir.Type]resolvedEnumType) kir.Type {
	if shared, ok := canonical[t]; ok {
		return shared.typ
	}
	return t
}

func automaticEnumCanonicalTypes(ctx context.Context, names map[kir.Type]string, pinned map[kir.Type]bool, options DiscoveryOptions) (map[kir.Type]resolvedEnumType, error) {
	counts := make(map[enumTypeKey]int)
	for t := range names {
		_, symbol, underlying, _ := kir.NativeEnumInfo(t)
		counts[enumTypeKey{symbol, underlying, kir.IsUnscopedNativeEnum(t)}]++
	}
	if len(counts) == len(names) {
		return nil, nil
	}
	if options.Clang == "" {
		options.Clang = "clang++"
	}
	args, err := discoveryClangArgs(options)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	remaining := MaxDiscoveryASTBytes
	var observations []observedEnumType
	for _, t := range slices.Sorted(maps.Keys(names)) {
		header, symbol, underlying, _ := kir.NativeEnumInfo(t)
		key := enumTypeKey{symbol, underlying, kir.IsUnscopedNativeEnum(t)}
		if counts[key] < 2 {
			continue
		}
		proof, err := verifyEnumDeclaration(ctx, cancel, options.Clang, args, header, symbol, names[t], &remaining)
		if err != nil {
			return nil, fmt.Errorf("checking native enum %s from %s: %w", symbol, header, err)
		}
		if proof.first.file != "" {
			observations = append(observations, observedEnumType{key, t, proof})
		}
	}
	return groupAutomaticEnumTypes(observations, pinned), nil
}

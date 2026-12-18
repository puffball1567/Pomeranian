package cppbindings

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"github.com/puffball1567/pomeranian/kir"
	"maps"
	"slices"
	"strings"
)

// cLibraryPrefix separates `import c` libraries from `import cpp` libraries.
// Source library names cannot contain a colon.
const cLibraryPrefix = "c:"

// CHeader registers one C header. Clang supplies signatures and Koichiro
// annotations supply ownership. The configuration repeats neither.
type CHeader struct {
	Name   string `json:"name"`
	Header string `json:"header"`
	// Contracts names an optional annotation-only overlay header.
	Contracts string `json:"contracts,omitempty"`
	// Implementation lists C sources that Koichiro must verify.
	Implementation []string `json:"implementation,omitempty"`
	// TrustReason is required when the implementation is not checked.
	TrustReason string      `json:"trustReason,omitempty"`
	Functions   []CFunction `json:"functions,omitempty"`
}

// CFunction records the source-level projection of a C signature.
type CFunction struct {
	Name      string      `json:"name"`
	Outputs   []string    `json:"outputs,omitempty"`
	Buffers   []CBuffer   `json:"buffers,omitempty"`
	Callbacks []CCallback `json:"callbacks,omitempty"`
}

// CBuffer lends an array to a const pointer. Count is in elements. Extent,
// when present, selects a fixed array and can describe an uncounted pointer.
type CBuffer struct {
	Pointer string  `json:"pointer"`
	Count   string  `json:"count,omitempty"`
	Extent  *uint64 `json:"extent,omitempty"`
}

// CCallback projects a function pointer and its optional call-scoped context.
type CCallback struct {
	Pointer  string `json:"pointer"`
	Context  string `json:"context,omitempty"`
	Lifetime string `json:"lifetime"`
}

func ValidateCHeaders(headers []CHeader) error {
	if len(headers) > MaxFunctions {
		return fmt.Errorf("C imports exceed 256 headers")
	}
	libraries := map[string]bool{}
	for _, h := range headers {
		fail := func(format string, args ...any) error {
			return fmt.Errorf("C library %q: %s", h.Name, fmt.Sprintf(format, args...))
		}
		if !cppdefine.IsIdentifier(h.Name) {
			return fail("name must be a C identifier")
		}
		if libraries[h.Name] {
			return fail("duplicate registration")
		}
		libraries[h.Name] = true
		if !libraryName(h.Header) || h.Contracts != "" && !libraryName(h.Contracts) {
			return fail("invalid relative header name")
		}
		if strings.TrimSpace(h.TrustReason) == "" && len(h.Implementation) == 0 {
			return fail("list the C implementation for verification, or explain the review in trustReason")
		}
		for _, path := range h.Implementation {
			if strings.TrimSpace(path) == "" || strings.HasPrefix(path, "-") || strings.ContainsRune(path, 0) {
				return fail("invalid implementation path")
			}
		}
		names := map[string]bool{}
		for _, function := range h.Functions {
			if !cppdefine.IsIdentifier(function.Name) || names[function.Name] ||
				len(function.Outputs)+len(function.Buffers)+len(function.Callbacks) == 0 {
				return fail("invalid, duplicate or empty function entry %q", function.Name)
			}
			names[function.Name] = true
			seen := map[string]bool{}
			for _, name := range function.Outputs {
				if !cppdefine.IsIdentifier(name) || seen[name] {
					return fail("%s has an invalid or duplicate output %q", function.Name, name)
				}
				seen[name] = true
			}
			for _, buffer := range function.Buffers {
				if buffer.Count == "" && (buffer.Extent == nil || *buffer.Extent == 0) ||
					!claimCProjection(seen, buffer.Pointer, buffer.Count) {
					return fail("%s has an invalid or overlapping buffer projection", function.Name)
				}
			}
			for _, callback := range function.Callbacks {
				if callback.Lifetime != "call" || !claimCProjection(seen, callback.Pointer, callback.Context) {
					return fail("%s has an invalid or overlapping callback projection (requires lifetime: call)", function.Name)
				}
			}
			if len(function.Buffers)+len(function.Callbacks) != 0 && strings.TrimSpace(h.TrustReason) == "" {
				return fail("%s needs a trustReason explaining the buffer or callback contract", function.Name)
			}
		}
	}
	return nil
}

func claimCProjection(seen map[string]bool, names ...string) bool {
	for i, name := range names {
		if i > 0 && name == "" {
			continue
		}
		if !cppdefine.IsIdentifier(name) || seen[name] {
			return false
		}
		seen[name] = true
	}
	return true
}

// HasCImports reports whether a request list needs any registered C header.
func HasCImports(requests []ImportRequest) bool {
	return slices.ContainsFunc(requests, func(r ImportRequest) bool { return strings.HasPrefix(r.Library, cLibraryPrefix) })
}

// WithC adds the requested C declarations to a catalog. The input is unchanged.
func WithC(ctx context.Context, base *Catalog, headers []CHeader, requests []ImportRequest, options DiscoveryOptions) (*Catalog, error) {
	if err := ValidateCHeaders(headers); err != nil {
		return nil, err
	}
	if !HasCImports(requests) {
		return base, nil
	}
	result := &Catalog{libraries: map[string]map[string]kir.Function{}, enumTypes: map[string]map[string]enumBinding{},
		types: map[string]map[string]kir.Type{}, adapters: map[string]cAdapter{}}
	if base != nil {
		maps.Copy(result.libraries, base.libraries)
		maps.Copy(result.enumTypes, base.enumTypes)
	}
	registered := map[string]CHeader{}
	for _, header := range headers {
		registered[header.Name] = header
	}
	names := map[string][]string{}
	for _, request := range requests {
		library, ok := strings.CutPrefix(request.Library, cLibraryPrefix)
		if !ok {
			continue
		}
		if _, ok := registered[library]; !ok {
			return nil, fmt.Errorf("C library %q is not registered in cHeaders", library)
		}
		if !slices.Contains(names[library], request.Name) {
			names[library] = append(names[library], request.Name)
		}
	}
	for _, library := range slices.Sorted(maps.Keys(names)) {
		slices.Sort(names[library])
		found, err := discoverC(ctx, registered[library], names[library], options)
		if err != nil {
			return nil, fmt.Errorf("C import from %q: %w", library, err)
		}
		key := cLibraryPrefix + library
		result.libraries[key], result.enumTypes[key], result.types[key] = found.functions, found.enums, found.types
		sources := []string{registered[library].Header}
		if overlay := registered[library].Contracts; overlay != "" {
			sources = append(sources, overlay)
		}
		result.adapters[found.header] = cAdapter{sources, found.text}
	}
	count := 0
	var functions []kir.Function
	for _, library := range slices.Sorted(maps.Keys(result.libraries)) {
		count += len(result.enumTypes[library]) + len(result.types[library])
		for _, name := range slices.Sorted(maps.Keys(result.libraries[library])) {
			function := result.libraries[library][name]
			function.Symbol = fmt.Sprintf("cpp_binding_%d", len(functions))
			functions = append(functions, function)
		}
	}
	if count+len(functions) > MaxFunctions {
		return nil, fmt.Errorf("C and C++ bindings exceed 256 declarations")
	}
	if err := validateFunctions(functions); err != nil {
		return nil, fmt.Errorf("C bindings: %w", err)
	}
	return result, nil
}

// Adapters returns the generated declarations by their logical header name.
func (c *Catalog) Adapters() map[string]string {
	if c == nil || len(c.adapters) == 0 {
		return nil
	}
	result := make(map[string]string, len(c.adapters))
	for header, adapter := range c.adapters {
		result[header] = adapter.text
	}
	return result
}

type cAdapter struct {
	sources []string
	text    string
}

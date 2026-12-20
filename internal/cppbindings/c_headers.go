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
	Parent    string      `json:"parent,omitempty"`
	Outputs   []string    `json:"outputs,omitempty"`
	Buffers   []CBuffer   `json:"buffers,omitempty"`
	Callbacks []CCallback `json:"callbacks,omitempty"`
}

// CBuffer lends an array for one call, read-only by default. Count defaults
// to elements. Extent selects a fixed array. Nullable accepts a presence flag
// for fixed inputs. Writable requires a count and a failure status, supplied
// by the layout when one is present.
type CBuffer struct {
	Pointer       string         `json:"pointer"`
	Count         string         `json:"count,omitempty"`
	CountUnit     string         `json:"countUnit,omitempty"`
	Extent        *uint64        `json:"extent,omitempty"`
	Nullable      bool           `json:"nullable,omitempty"`
	Writable      bool           `json:"writable,omitempty"`
	InvalidResult *int64         `json:"invalidResult,omitempty"`
	Layout        *CBufferLayout `json:"layout,omitempty"`
}

// CBufferLayout checks a rectangular access before invoking C. Width, height and
// stride refer to integer inputs or fields of by-value C records.
type CBufferLayout struct {
	Width              string `json:"width"`
	Height             string `json:"height"`
	Stride             string `json:"stride"`
	BytesPerUnit       uint32 `json:"bytesPerUnit"`
	ZeroStrideIsPacked bool   `json:"zeroStrideIsPacked,omitempty"`
	InvalidResult      *int64 `json:"invalidResult"`
}

// CCallback describes a synchronous call or an owner-bound event queue.
type CCallback struct {
	Pointer  string       `json:"pointer"`
	Context  string       `json:"context,omitempty"`
	Lifetime string       `json:"lifetime"`
	Queue    *CEventQueue `json:"queue,omitempty"`
}

type CEventQueue struct {
	Owner       string   `json:"owner"`
	Unregister  string   `json:"unregister"`
	Poll        string   `json:"poll"`
	Fields      []string `json:"fields"`
	Capacity    uint32   `json:"capacity"`
	ReturnValue *uint32  `json:"returnValue"`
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
				len(function.Outputs)+len(function.Buffers)+len(function.Callbacks) == 0 && function.Parent == "" {
				return fail("invalid, duplicate or empty function entry %q", function.Name)
			}
			names[function.Name] = true
			seen := map[string]bool{}
			if function.Parent != "" && !claimCProjection(seen, function.Parent) {
				return fail("%s needs a valid parent parameter", function.Name)
			}
			for _, name := range function.Outputs {
				if !cppdefine.IsIdentifier(name) || seen[name] {
					return fail("%s has an invalid or duplicate output %q", function.Name, name)
				}
				seen[name] = true
			}
			for _, buffer := range function.Buffers {
				if buffer.Writable {
					if buffer.Count == "" || buffer.Nullable || len(function.Buffers) != 1 || len(function.Callbacks) != 0 {
						return fail("%s needs one non-nullable counted writable buffer without callbacks", function.Name)
					}
					if buffer.Layout == nil && buffer.InvalidResult == nil {
						return fail("%s writable buffer needs an explicit invalidResult", function.Name)
					}
				}
				if buffer.InvalidResult != nil && (!buffer.Writable || buffer.Layout != nil) {
					return fail("%s buffer invalidResult requires writable without layout", function.Name)
				}
				switch buffer.CountUnit {
				case "":
				case "elements", "bytes":
					if buffer.Count == "" {
						return fail("%s specifies countUnit without a count parameter", function.Name)
					}
				default:
					return fail("%s buffer countUnit must be elements or bytes", function.Name)
				}
				if layout := buffer.Layout; layout != nil {
					if err := validateCBufferLayout(buffer, layout); err != nil {
						return fail("%s buffer %s: %v", function.Name, buffer.Pointer, err)
					}
				}
				if buffer.Nullable && (buffer.Extent == nil || *buffer.Extent == 0 || *buffer.Extent > 4095) {
					return fail("%s needs a positive fixed extent of at most 4095 for a nullable buffer", function.Name)
				}
				if buffer.Count == "" && (buffer.Extent == nil || *buffer.Extent == 0) ||
					!claimCProjection(seen, buffer.Pointer, buffer.Count) {
					return fail("%s has an invalid or overlapping buffer projection", function.Name)
				}
			}
			for _, callback := range function.Callbacks {
				if !claimCProjection(seen, callback.Pointer, callback.Context) {
					return fail("%s has an invalid or overlapping callback projection", function.Name)
				}
				if callback.Lifetime == "retained" && callback.Queue != nil {
					if err := validateEventQueue(function, callback, seen); err != nil {
						return fail("%s: %v", function.Name, err)
					}
				} else if callback.Lifetime != "call" || callback.Queue != nil {
					return fail("%s requires lifetime: call or a retained queue contract", function.Name)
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

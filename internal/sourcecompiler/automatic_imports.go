package sourcecompiler

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"path/filepath"
	"unicode/utf8"
)

func loadBindings(ctx context.Context, o Options) (*cppbindings.Catalog, error) {
	explicit, err := readBindings(o.CPPBindings)
	if err != nil || len(o.CPPHeaders) == 0 && len(o.CHeaders) == 0 {
		return explicit, err
	}
	data, err := runFrontend(ctx, o, nil, nil, []string{"--cpp-imports"})
	if err != nil {
		return nil, err
	}
	requests, err := decodeCPPImports(data)
	if err != nil {
		return nil, err
	}
	options := cppbindings.DiscoveryOptions{
		Clang: o.CPPClang, IncludeDirs: o.KoichiroIncludeDirs, Target: o.KoichiroTarget,
		Sysroot: o.KoichiroSysroot, Defines: o.CPPDefines, Koichiro: o.Koichiro,
	}
	catalog := explicit
	if len(o.CPPHeaders) != 0 {
		catalog, err = cppbindings.WithAutomatic(ctx, explicit, o.CPPHeaders, requests, options)
		if err != nil {
			return nil, err
		}
	}
	return cppbindings.WithC(ctx, catalog, o.CHeaders, requests, options)
}

func decodeCPPImports(data []byte) ([]cppbindings.ImportRequest, error) {
	var requests []cppbindings.ImportRequest
	for len(data) != 0 {
		library, missingName, ok := bytes.Cut(data, []byte{0})
		name, rest, finished := bytes.Cut(missingName, []byte{0})
		if !ok || !finished || len(library) == 0 || len(name) == 0 || !utf8.Valid(library) || !utf8.Valid(name) {
			return nil, fmt.Errorf("invalid frontend C++ import record")
		}
		requests = append(requests, cppbindings.ImportRequest{Library: string(library), Name: string(name)})
		data = rest
	}
	return requests, nil
}

// AutomaticHeaderInputs protects configured headers in explicit include roots
// when an emit or build command publishes into a project directory.
func (o Options) AutomaticHeaderInputs() []string {
	var result []string
	for _, dir := range append([]string{"."}, o.KoichiroIncludeDirs...) {
		for _, header := range o.CPPHeaders {
			result = append(result, filepath.Join(dir, filepath.FromSlash(header.Header)))
		}
		for _, header := range o.CHeaders {
			result = append(result, filepath.Join(dir, filepath.FromSlash(header.Header)))
			if header.Contracts != "" {
				result = append(result, filepath.Join(dir, filepath.FromSlash(header.Contracts)))
			}
		}
	}
	for _, header := range o.CHeaders {
		result = append(result, header.Implementation...)
	}
	return result
}

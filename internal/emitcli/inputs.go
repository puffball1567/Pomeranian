package emitcli

import (
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"os"
	"path/filepath"
)

func inputs(o nativebuild.Options) ([]string, error) {
	self, _ := os.Executable()
	paths := append([]string{o.Source.SourceFile, o.Source.CPPBindings, o.Source.Frontend, o.Koichiro, o.CXX, self}, o.ProtectedInputs...)
	paths = append(paths, o.Source.AutomaticHeaderInputs()...)
	if o.Source.CPPBindings == "" {
		return paths, nil
	}
	f, err := os.Open(o.Source.CPPBindings)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	catalog, err := cppbindings.Decode(f)
	if err != nil {
		return nil, err
	}
	roots := append([]string{filepath.Dir(o.Source.CPPBindings)}, o.IncludeDirs...)
	for _, header := range catalog.Headers() {
		for _, root := range roots {
			paths = append(paths, filepath.Join(root, filepath.FromSlash(header)))
		}
	}
	return paths, nil
}

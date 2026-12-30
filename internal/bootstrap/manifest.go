package bootstrap

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"os"
	"path/filepath"
	"runtime"
)

//go:embed pomeranian-tools.local.example.json
var localToolSettings []byte

func toolDigests(o Options) (map[string]string, error) {
	inputs := map[string]string{"koichiro": o.Koichiro, "cxx": o.CXX, "go": o.Go}
	companion, err := koichirogate.Companion(o.Koichiro)
	if err != nil {
		return nil, err
	}
	if companion != "" {
		inputs["koichiro-c"] = companion
	}
	result := map[string]string{}
	for name, path := range inputs {
		h, err := bundle.Digest(path)
		if err != nil {
			return nil, err
		}
		result[name] = h
	}
	return result, nil
}
func writeManifest(stage string, sources, tools map[string]string, flags []string, summary string) error {
	m := bundle.Manifest{Schema: 1, Product: "Pomeranian", Version: buildinfo.Version, Host: runtime.GOOS + "/" + runtime.GOARCH, FrontendFlags: flags, SourceFiles: sources, Artifacts: map[string]string{}, Tools: tools, KoichiroSummary: summary}
	for _, name := range []string{buildinfo.CompilerCommand, "pomeranian-bindings", "pomeranian-frontend"} {
		h, err := bundle.Digest(filepath.Join(stage, name))
		if err != nil {
			return err
		}
		m.Artifacts[name] = h
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(stage, "build-manifest.json"), append(b, '\n'), 0644); err != nil {
		return fmt.Errorf("build manifest: %w", err)
	}
	return nil
}

// The settings are local installation data. The provenance manifest remains
// portable and contains tool hashes rather than installation paths.
func writeToolDefaults(stage string, o Options) error {
	config := projectconfig.Config{Version: 1, Tools: projectconfig.Tools{Koichiro: &o.Koichiro, CXX: &o.CXX}}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, projectconfig.BundleToolsFilename), append(data, '\n'), 0644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(stage, projectconfig.LocalToolsFilename), localToolSettings, 0600)
}

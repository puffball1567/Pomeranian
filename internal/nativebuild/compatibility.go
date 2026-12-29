package nativebuild

import (
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/puffball1567/pomeranian/internal/nativecompat"
)

const hostedTarget = "linux-x86_64"

// CheckCompiler also runs before generating a binding catalog, which needs
// a Clang driver even when no native object will be linked.
func (o *Options) CheckCompiler() error {
	family, _ := nativecompat.Driver(o.CXX)
	// The local driver can be a system alternative such as /usr/bin/c++.
	// Never resolve paths found in a dependency's compilation database.
	if family == "unknown" && o.CXX != "" {
		if path, err := exec.LookPath(o.CXX); err == nil {
			if resolved, err := filepath.EvalSymlinks(path); err == nil {
				family, _ = nativecompat.Driver(resolved)
			}
		}
	}
	if family != "unknown" && family != "clang" {
		return fmt.Errorf("-cxx %s requests %s; this native build supports clang only", o.CXX, family)
	}
	if o.Source.Freestanding || o.Source.PackageProject == "" {
		return nil
	}
	root := filepath.Dir(o.Source.PackageProject)
	decl, err := nativecompat.ReadForSources(root, o.CPPSources)
	if err != nil {
		return err
	}
	if err := decl.CheckHosted(hostedTarget); err != nil {
		return fmt.Errorf("native project: %w", err)
	}
	return nil
}

func (o *Options) prepareCompiler() error {
	if o.CXX == "" {
		o.CXX = "clang++"
	}
	if err := o.CheckCompiler(); err != nil {
		return err
	}
	if !o.Source.Freestanding {
		o.Source.HostedTarget = hostedTarget
		if o.Source.PackageProject != "" {
			root := filepath.Dir(o.Source.PackageProject)
			o.ProtectedInputs = append(o.ProtectedInputs, filepath.Join(root, nativecompat.Filename), filepath.Join(root, nativecompat.DatabaseName))
		}
	}
	return nil
}

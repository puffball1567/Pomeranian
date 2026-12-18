package buildcli

import (
	"context"
	"flag"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"io"
)

func packageFlags(flags *flag.FlagSet, options *Options) {
	flags.StringVar(&options.Native.Source.Library, "library", "", "C++ namespace and CMake package name")
	flags.BoolVar(&options.Package.CShared, "c-shared", false, "build a shared library exposing only export c functions and a C header")
	flags.StringVar(&options.Package.CMake, "cmake", "cmake", "CMake executable")
	flags.StringVar(&options.Package.Ninja, "ninja", "ninja", "Ninja executable")
	flags.StringVar(&options.Package.VcpkgRoot, "vcpkg-root", "", "vcpkg installation root; defaults to VCPKG_ROOT with a manifest")
	flags.StringVar(&options.Package.Manifest, "vcpkg-manifest", "", "path to the project's vcpkg.json")
	flags.Func("cmake-dependency", "CMake package and imported target as PACKAGE=PACKAGE::TARGET (repeatable)", func(value string) error {
		options.Package.Dependencies = append(options.Package.Dependencies, value)
		return nil
	})
}

func Package(parent context.Context, args []string, log io.Writer) error {
	o, err := Parse("package", args, log)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(parent, o.BuildTimeout)
	defer cancel()
	return nativebuild.Package(ctx, o.Native, o.Package, log)
}

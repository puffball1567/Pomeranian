package buildcli

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPackageReadsProjectRelativePaths(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "pomec.json")
	config := `{"version":1,"entry":"src/api.pome","output":"bin/app","package":{"name":"sample","output":"dist/sample","vcpkgManifest":"vcpkg.json","dependencies":["fmt=fmt::fmt"]}}`
	if err := os.WriteFile(project, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	options, err := Parse("package", []string{"-project", project, "-cmake-dependency", "ZLIB=ZLIB::ZLIB"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if options.Native.Source.Library != "sample" || options.Native.Source.SourceFile != filepath.Join(root, "src/api.pome") ||
		options.Native.Output != filepath.Join(root, "dist/sample") || options.Package.Manifest != filepath.Join(root, "vcpkg.json") {
		t.Fatalf("unexpected package settings: %+v", options)
	}
	if want := []string{"fmt=fmt::fmt", "ZLIB=ZLIB::ZLIB"}; !reflect.DeepEqual(options.Package.Dependencies, want) {
		t.Fatalf("dependencies = %v, want %v", options.Package.Dependencies, want)
	}
}

func TestPackageCSharedOverride(t *testing.T) {
	project := filepath.Join(t.TempDir(), "pomec.json")
	for _, tc := range []struct {
		config string
		flag   string
		want   bool
	}{
		{"false", "", false},
		{"true", "", true},
		{"false", "--c-shared", true},
		{"true", "--c-shared=false", false},
	} {
		config := `{"version":1,"entry":"api.pome","package":{"name":"sample","output":"dist","cShared":` + tc.config + `}}`
		if err := os.WriteFile(project, []byte(config), 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{"-project", project}
		if tc.flag != "" {
			args = append(args, tc.flag)
		}
		options, err := Parse("package", args, io.Discard)
		if err != nil || options.Package.CShared != tc.want {
			t.Fatal(tc, options.Package, err)
		}
	}
}

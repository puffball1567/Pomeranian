package buildcli

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func project(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "project with spaces.json")
	data := `{"version":1,"target":"linux-x86_64","entry":"src/main.kirsrc","output":"build/app","moduleRoot":"src","cppBindings":"native/bindings.json","includeDirs":["native/include"],"libraryDirs":["native/lib"],"libraries":["m"],"optimization":1,"boxSlots":16,"maxKirMiB":192,"buildTimeout":"3m","runTimeout":"5s","tools":{"koichiro":"./bin/koichiro","frontend":"./bin/pomeranian-frontend","cxx":"clang++"}}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestProjectBuildAndRunShareResolvedSettings(t *testing.T) {
	p := project(t)
	root := filepath.Dir(p)
	t.Setenv("KIR_KOICHIRO", "environment-checker")
	for _, command := range []string{"build", "run", "check", "emit"} {
		o, err := Parse(command, []string{"-project", p}, &bytes.Buffer{})
		if err != nil {
			t.Fatal(err)
		}
		n := o.Native
		if n.Source.Koichiro != n.Koichiro {
			t.Fatal("source import verification lost the selected checker", o)
		}
		if n.Source.SourceFile != filepath.Join(root, "src/main.kirsrc") || n.Source.ModuleRoot != filepath.Join(root, "src") || n.Source.CPPBindings != filepath.Join(root, "native/bindings.json") || n.Source.Frontend != filepath.Join(root, "bin/pomeranian-frontend") || n.Koichiro != filepath.Join(root, "bin/koichiro") || n.CXX != "clang++" || n.Optimize != 1 || n.Source.BoxSlots == nil || *n.Source.BoxSlots != 16 || n.Source.MaxKIRMiB != 192 {
			t.Fatal("project settings did not reach native options", n)
		}
		if o.BuildTimeout != 3*time.Minute || n.Source.PackageProject != p ||
			!reflect.DeepEqual(n.ProtectedInputs, []string{p, filepath.Join(root, "pomec.lock.json")}) {
			t.Fatal("project deadline/protection lost", o)
		}
		if command == "build" && n.Output != filepath.Join(root, "build/app") || command == "run" && (n.Output != "" || o.RunTimeout != 5*time.Second) {
			t.Fatal("build output leaked into run", o)
		}
		if (command == "check" || command == "emit") && n.Output != "" {
			t.Fatal("persistent build output leaked into analysis/emission", o)
		}
	}
}

func TestExplicitFlagsOverrideScalarsAndAppendSearchLists(t *testing.T) {
	p := project(t)
	o, err := Parse("build", []string{"-project", p, "override.kirsrc", "-o", "caller-output", "-koichiro", "selected-checker", "-frontend", "selected-frontend", "-cxx", "selected-cxx", "-module-root", "caller-root", "-cpp-bindings", "", "-O", "0", "-box-slots", "0", "-max-kir-mib", "0", "-timeout", "1m", "-I", "caller-include", "-L", "caller-lib", "-l", "pthread"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	n := o.Native
	if n.Source.SourceFile != "override.kirsrc" || n.Output != "caller-output" || n.Koichiro != "selected-checker" || n.Source.Frontend != "selected-frontend" || n.CXX != "selected-cxx" || n.Source.ModuleRoot != "caller-root" || n.Source.CPPBindings != "" || n.Optimize != 0 || n.Source.BoxSlots == nil || *n.Source.BoxSlots != 0 || n.Source.MaxKIRMiB != 0 || o.BuildTimeout != time.Minute {
		t.Fatal("explicit scalar options were replaced", o)
	}
	root := filepath.Dir(p)
	if !reflect.DeepEqual(n.IncludeDirs, []string{filepath.Join(root, "native/include"), "caller-include"}) || !reflect.DeepEqual(n.LibraryDirs, []string{filepath.Join(root, "native/lib"), "caller-lib"}) || !reflect.DeepEqual(n.Libraries, []string{"m", "pthread"}) {
		t.Fatal("native list ordering changed", n)
	}
	o, err = Parse("run", []string{"-project", p, "-run-timeout", "0s", "--", "-project", "not-loaded.json"}, &bytes.Buffer{})
	if err != nil || o.RunTimeout != 0 || !reflect.DeepEqual(o.ProgramArgs, []string{"-project", "not-loaded.json"}) {
		t.Fatal("program options selected a different project", o, err)
	}
}

func TestProjectSelectionIsExplicitAndHelpDoesNotRead(t *testing.T) {
	if _, err := Parse("build", []string{"-project", "missing-project.json", "-h"}, &bytes.Buffer{}); !errors.Is(err, flag.ErrHelp) {
		t.Fatal("help must retain its normal sentinel")
	}
	if _, err := Parse("build", []string{"-project", "missing-project.json"}, &bytes.Buffer{}); err == nil {
		t.Fatal("missing explicitly selected project accepted")
	}
	for _, args := range [][]string{{"-project", "", "main.kirsrc"}, {"-project", project(t), ""}} {
		if _, err := Parse("build", args, &bytes.Buffer{}); err == nil {
			t.Fatal("empty explicit project/source silently fell back to defaults", args)
		}
	}
}

package buildcli

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func localProject(t *testing.T, contents string) string {
	t.Helper()
	root := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Fatal(err)
		}
	})
	if err = os.WriteFile("pomec.json", []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestDiscoveredExamplesAndOverrides(t *testing.T) {
	root := localProject(t, `{"version":1,"entry":"default.pome","output":"build/main","optimization":1,"cache":true,"libraryDirs":["libs"],"runtimeLibraryDirs":["shared"],"libraries":["first"],"examples":{"z":{"entry":"z.pome"},"a":{"entry":"a.pome","output":"bin/a","libraries":["second"],"runtimeLibraryDirs":["extra"]}}}`)
	o, err := Parse("build", []string{"--example", "a", "-l", "third", "--release"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(o.Native.Libraries, []string{"first", "second", "third"}) || o.Native.Output != filepath.Join(root, "bin/a") || o.Native.Source.SourceFile != filepath.Join(root, "a.pome") || o.Native.Optimize != 3 || !o.Native.Cache {
		t.Fatal(o.Native)
	}
	if !slices.Equal(o.Native.RuntimeLibraryDirs, []string{filepath.Join(root, "shared"), filepath.Join(root, "extra")}) {
		t.Fatal(o.Native)
	}
	all, err := Parse("build", []string{"--all-examples", "--release", "-O", "0", "--no-cache"}, io.Discard)
	if err != nil || len(all.Targets) != 2 || all.Targets[0].Name != "a" || all.Native.Cache || all.Native.Optimize != 0 {
		t.Fatal(err, all)
	}
	a, z := all.ForSelection(all.Targets[0]), all.ForSelection(all.Targets[1])
	if !slices.Equal(a.Native.Libraries, []string{"first", "second"}) || !slices.Equal(z.Native.Libraries, []string{"first"}) || z.Native.Output != filepath.Join(root, "build/examples/z") {
		t.Fatal(a, z)
	}
	run, err := Parse("run", []string{"--example", "z", "--", "--example", "a"}, io.Discard)
	if err != nil || run.Native.Output != "" || !slices.Equal(run.ProgramArgs, []string{"--example", "a"}) {
		t.Fatal(run, err)
	}
	for _, args := range [][]string{{"--example", "missing"}, {"--all-examples", "-o", "output"}, {"--all-examples", "--example", "z"}, {"--cache", "--no-cache"}, {"--example", "z", "source.pome"}, {"--example", "z", "-c", "-o", "x.o"}} {
		if _, err := Parse("build", args, io.Discard); err == nil {
			t.Fatal("accepted", args)
		}
	}
}

func TestImplicitProjectBoundaries(t *testing.T) {
	localProject(t, `{"version":1,"entry":"other.pome","tools":{"cxx":"./compiler"}}`)
	for _, args := range [][]string{nil, {"--cache", "direct.pome"}} {
		if _, err := Parse("run", args, io.Discard); err == nil || !strings.Contains(err.Error(), "review") {
			t.Fatalf("%v: expected explicit tool approval, got %v", args, err)
		}
	}
	if _, err := Parse("run", []string{"-project", "pomec.json"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("pomec.json", []byte("malformed"), 0600); err != nil {
		t.Fatal(err)
	}
	o, err := Parse("run", []string{"direct.pome"}, io.Discard)
	if err != nil || o.Native.Source.SourceFile != "direct.pome" || o.Project.Path != "" {
		t.Fatal(o, err)
	}
	if _, err := Parse("run", nil, io.Discard); err == nil {
		t.Fatal("ignored invalid discovered project")
	}
}

func TestCacheWithExplicitSourceDiscoversProject(t *testing.T) {
	root := localProject(t, `{"version":1,"entry":"default.pome","optimization":2,"cache":true}`)
	for _, command := range []string{"run", "build", "test"} {
		o, err := Parse(command, []string{"chosen.pome", "--cache"}, io.Discard)
		if err != nil || o.Project.Path != filepath.Join(root, "pomec.json") || !o.Native.Cache ||
			o.Native.Optimize != 2 || filepath.Base(o.Native.Source.SourceFile) != "chosen.pome" {
			t.Fatalf("%s with --cache: %+v, %v", command, o, err)
		}
	}

	o, err := Parse("run", []string{"chosen.pome"}, io.Discard)
	if err != nil || o.Project.Path != "" || o.Native.Cache {
		t.Fatalf("standalone source: %+v, %v", o, err)
	}

	o, err = Parse("run", []string{"-project", "pomec.json", "--no-cache", "chosen.pome"}, io.Discard)
	if err != nil || o.Project.Path == "" || o.Native.Cache {
		t.Fatalf("project with --no-cache: %+v, %v", o, err)
	}
}

func TestCasesFilterDiscoveryAndConditions(t *testing.T) {
	root := localProject(t, `{"version":1,"libraries":["common"],"tests":{"include":["tests/**/*.pome","tests/*.pome"],"cases":{"enabled":{"entry":"tests/first.pome","libraries":["extra"],"env":{"MODE":"local"}},"disabled":{"entry":"tests/manual.pome","requiresEnv":["POMEC_MISSING_TEST"]}}}}`)
	t.Setenv("POMEC_MISSING_TEST", "")
	if err := os.MkdirAll("tests/nested", 0700); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"tests/nested/second.pome", "tests/first.pome", "tests/nested/skip.txt"} {
		if err := os.WriteFile(p, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	o, err := Parse("test", nil, io.Discard)
	if err != nil || len(o.Targets) != 3 || o.Targets[0].Skip == "" || o.Targets[1].Name != "enabled" {
		t.Fatal(o, err)
	}
	single := o.ForSelection(o.Targets[1])
	if single.Env["MODE"] != "local" || !slices.Equal(single.Native.Libraries, []string{"common", "extra"}) {
		t.Fatal(single)
	}
	filtered, err := Parse("test", []string{"--filter", "second"}, io.Discard)
	if err != nil || !slices.Equal(filtered.TestSources, []string{filepath.Join(root, "tests/nested/second.pome")}) {
		t.Fatal(filtered, err)
	}
	if _, err := Parse("test", []string{"--filter", "absent"}, io.Discard); err == nil {
		t.Fatal("filter silently matched nothing")
	}
}

func TestPrebuildTrustAndFailure(t *testing.T) {
	root := localProject(t, `{"version":1,"entry":"main.pome","scripts":{"prebuild":["echo first > output","exit 23","echo last >> output"]}}`)
	if _, err := Parse("build", nil, io.Discard); err == nil {
		t.Fatal("implicit hook execution")
	}
	o, err := Parse("build", []string{"--allow-scripts"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(filepath.Dir(root)); err != nil {
		t.Fatal(err)
	}
	if err := o.Prebuild(context.Background(), io.Discard); err == nil || !strings.Contains(err.Error(), "step 2") {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "output"))
	if err != nil || string(b) != "first\n" {
		t.Fatal(string(b), err)
	}
}

func TestDefaultDiscoveryAndFallback(t *testing.T) {
	root := localProject(t, `{"version":1,"entry":"main.pome"}`)
	parse := func(want string) {
		t.Helper()
		o, err := Parse("test", nil, io.Discard)
		if err != nil || !slices.Equal(o.TestSources, []string{filepath.Join(root, want)}) {
			t.Fatal(err, o.TestSources)
		}
	}
	parse("main.pome")
	if err := os.MkdirAll("tests/nested", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("tests/nested/checkout.pome", nil, 0600); err != nil {
		t.Fatal(err)
	}
	parse("tests/nested/checkout.pome")
}

func TestNativeJobLimits(t *testing.T) {
	localProject(t, `{"version":1,"entry":"app.pome","examples":{"demo":{"entry":"demo.pome"}}}`)
	for _, command := range []string{"build", "run", "test", "package"} {
		args := []string{"--jobs", "3"}
		switch command {
		case "build":
			args = append(args, "--all-examples")
		case "package":
			args = append(args, "-library", "demo", "-o", "out")
		case "test":
			args = append(args, "demo.test.pome")
		}
		o, err := Parse(command, args, io.Discard)
		if err != nil || o.Native.Jobs != 3 {
			t.Fatal(command, err, o.Native.Jobs)
		}
		for _, target := range o.Targets {
			if o.ForSelection(target).Native.Jobs != 3 {
				t.Fatal("lost jobs for", target.Name)
			}
		}
	}
	if o, err := Parse("build", []string{"-j", "1"}, io.Discard); err != nil || o.Native.Jobs != 1 {
		t.Fatal(o.Native.Jobs, err)
	}
	for _, args := range [][]string{{"-j", "0"}, {"--jobs", "-1"}, {"--jobs", "2", "-j", "3"}} {
		if _, err := Parse("build", args, io.Discard); err == nil {
			t.Fatal("accepted", args)
		}
	}
}

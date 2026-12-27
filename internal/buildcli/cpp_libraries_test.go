package buildcli

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLibrarySourceOwnership(t *testing.T) {
	root := localProject(t, `{"version":1,"entry":"main.pome","native":{"cpp":{"libraries":[{"name":"a","sources":["a.cpp"],"cppDefines":["LOCAL=1"],"includeDirs":["a"]},{"name":"b","sources":["b.cpp"],"cppDefines":["LOCAL=2"]}]}}}`)
	for _, filename := range []string{"a.cpp", "b.cpp"} {
		if err := os.WriteFile(filename, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	o, err := Parse("build", nil, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	cleanup, err := o.PrepareInputs(context.Background(), io.Discard)
	defer cleanup()
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Native.CPPSources) != 2 || o.Native.CPPLibraries[filepath.Join(root, "a.cpp")].IncludeDirs[0] != filepath.Join(root, "a") || len(o.Native.Source.CPPDefines) != 0 {
		t.Fatal(o.Native)
	}
	o.Project.Native.CPP.Sources = []string{"*.cpp"}
	if err := o.prepareCPPSources(); err == nil {
		t.Fatal("accepted a source in two groups")
	}
	o.Project.Native.CPP.Sources = nil
	o.Native.Source.CPPDefines = []string{"LOCAL=3"}
	if err := o.prepareCPPSources(); err == nil {
		t.Fatal("accepted conflicting shared and private defines")
	}
}

func TestInvalidCPPLibrarySettings(t *testing.T) {
	localProject(t, `{"version":1,"entry":"main.pome"}`)
	for _, lib := range []string{
		`{"name":"lib"}`,
		`{"name":"lib","sources":["../outside.cpp"]}`,
		`{"name":"lib","sources":["a.cpp"],"optimization":4}`,
		`{"name":"lib","sources":["a.cpp"],"standard":"-std=c++17"}`,
		`{"name":"lib","sources":["a.cpp"],"cppDefines":["-include"]}`,
		`{"name":"lib","sources":["a.cpp"]},{"name":"lib","sources":["b.cpp"]}`,
	} {
		data := `{"version":1,"entry":"main.pome","native":{"cpp":{"libraries":[` + lib + `]}}}`
		if err := os.WriteFile("pomec.json", []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Parse("build", nil, io.Discard); err == nil {
			t.Fatal("accepted", lib)
		}
	}
}

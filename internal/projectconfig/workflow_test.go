package projectconfig

import "testing"

func TestWorkflowRejectsAmbiguousSettings(t *testing.T) {
	for _, fields := range []string{
		`"examples":{"bad":{"Entry":"test.pome"}}`,
		`"examples":{"test":{"entry":"a"},"test":{"entry":"b"}}`,
		`"examples":{"../app":{"entry":"test.pome"}}`,
		`"tests":{"include":["../*.pome"]}`,
		`"tests":{"cases":{"test":{"entry":"a","env":{"a=b":"x"}}}}`,
		`"tests":{"cases":{"test":{"entry":"a","env":{"A":"x","A":"y"}}}}`,
		`"scripts":{"prebuild":[""]}`,
		`"native":{"cpp":{"sources":["/tmp/*.cpp"]}}`,
		`"native":{"bindings":{"plan":"plan.json"}},"cppBindings":"file"`,
		`"native":{"rust":{"manifest":"Cargo.toml"}}`,
		`"runtimeLibraryDirs":[""]`,
		`"cache":null`,
	} {
		if _, err := Read(write(t, `{"version":1,`+fields+"}")); err == nil {
			t.Fatal("accepted", fields)
		}
	}
}

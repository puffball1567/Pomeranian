package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestKoichiroChecksSurviveKIRAndExecutableEmission(t *testing.T) {
	module := sampleModule()
	module.Functions[0].KoichiroChecks = []string{"locks"}
	o := Options{Frontend: "unused", Emit: "kir", KoichiroChecks: koichirochecks.TaggedUnions}
	data, err := Emit(o, module)
	if err != nil {
		t.Fatal(err)
	}
	module, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	checks, err := module.SourceKoichiroChecks()
	if err != nil || checks != koichirochecks.Locks|koichirochecks.TaggedUnions {
		t.Fatalf("transport dropped checks: %v, %v", checks, err)
	}
	code, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(code), "\n// @threadsafe file\n\n// @typecheck file\n") {
		t.Fatal("executable markers must follow the generated main")
	}
	if _, err := kir.EmitExecutable(module, kir.BackendGo); err == nil {
		t.Fatal("alternate backend discarded required checks")
	}
	module.Functions[0].KoichiroChecks = []string{"locks", "locks"}
	if err := kir.Validate(module); err == nil {
		t.Fatal("duplicate KIR check accepted")
	}
}

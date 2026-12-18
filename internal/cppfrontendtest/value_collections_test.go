package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"testing"
)

func TestCPPFrontendValueCollections(t *testing.T) {
	if !t.Run("Transport", testValueCollectionsTransport) || !t.Run("Rejections", testValueCollectionsRejections) {
		return
	}
	ok := t.Run("AggregateArrays", testDynamicAggregateNative)
	ok = t.Run("AggregatePreludes", testDynamicAggregatePreludes) && ok
	ok = t.Run("Entries", testMapEntriesNative) && ok
	ok = t.Run("Effects", testMapEntriesEffects) && ok
	ok = t.Run("Modules", testValueCollectionsModules) && ok
	ok = t.Run("Library", testValueCollectionsLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testValueCollectionsCompilerMemory)
	}
}

func testValueCollectionsTransport(t *testing.T) {
	sources := append([]string{dynamicAggregateSource(dynamicAggregateProfiles()), mapEntriesEffectsSource}, dynamicAggregatePreludeSources()...)
	profiles := mapSnapshotProfiles()
	for first := 0; first < len(profiles); first += 30 {
		sources = append(sources, mapEntriesSource(profiles[first:min(first+30, len(profiles))]))
	}
	for _, source := range sources {
		m := floatingClassificationModule(t, source)
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := kir.Encode(decoded)
		if err != nil || string(data) != string(again) {
			t.Fatal("unstable value-collection transport", err)
		}
		if _, err = kir.EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
	}
	data, diag, err := invokeLibrary(t, buildFrontend(t), valueCollectionsLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitLibrary(m, kir.BackendCPP, "entries_api"); err != nil {
		t.Fatal(err)
	}
	for i, c := range valueCollectionsCompilerMemoryCases() {
		out, diagnostic, err := invoke(t, buildFrontend(t), c.source)
		if c.reject {
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatal("invalid raw-frontend rejection scaffold", i, err, diagnostic)
			}
		} else if err != nil || diagnostic != "" || len(out) == 0 {
			t.Fatal("invalid raw-frontend serialization scaffold", i, err, diagnostic)
		}
	}
	t.Log("24 aggregate element profiles and all 120 Map key/value signatures round-trip source → KIR → C++")
}

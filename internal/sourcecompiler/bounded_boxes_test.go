package sourcecompiler

import (
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBoundedBoxBuildOptions(t *testing.T) {
	for _, n := range []uint32{0, 1, 4096} {
		o := Options{Frontend: "unused", Emit: "kir", BoxSlots: &n}
		out, err := Emit(o, sampleModule())
		if err != nil {
			t.Fatal(err)
		}
		m, err := kir.Decode(out)
		if err != nil || m.BoxSlots == nil || *m.BoxSlots != n {
			t.Fatalf("capacity metadata: %v", err)
		}
		*m.BoxSlots = n + 1
		if _, err := Emit(o, m); err == nil {
			t.Fatal("frontend-selected capacity bypassed requested limit")
		}
		if _, err := Emit(Options{Frontend: "unused", Emit: "kir"}, m); err == nil {
			t.Fatal("unrequested capacity accepted")
		}
	}
	n := uint32(4097)
	if err := (Options{Frontend: "unused", Emit: "cpp", BoxSlots: &n}).Validate(); err == nil {
		t.Fatal("oversized capacity accepted")
	}
	n = 1
	if err := (Options{Frontend: "unused", Emit: "cpp", Freestanding: true, BoxSlots: &n}).Validate(); err == nil || !strings.Contains(err.Error(), "hosted") {
		t.Fatal("unaudited freestanding pool accepted")
	}
}

func TestBoundedBoxFrontendMetadataValidation(t *testing.T) {
	n := uint32(2)
	m := sampleModule()
	m.Memory = kir.MemoryHosted
	owner := kir.BoundedBoxType(kir.TypeI64)
	value := kir.Expression{Op: "bounded-new", Type: owner, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeI64, Value: "7"}}}
	m.Functions[0].Body = append([]kir.Statement{{Op: "declare", Name: "p", Type: owner, Value: &value}}, m.Functions[0].Body...)
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	frontend := filepath.Join(t.TempDir(), "frontend")
	if err := os.WriteFile(frontend, []byte("#!/bin/sh\nprintf '%s' '"+string(data)+"'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	o := Options{Frontend: frontend, Emit: "kir", BoxSlots: &n}
	out, err := Generate(context.Background(), o, strings.NewReader("input"))
	if err != nil {
		t.Fatal(err)
	}
	checked, err := kir.Decode(out)
	if err != nil || checked.BoxSlots == nil || *checked.BoxSlots != 2 {
		t.Fatalf("trusted profile was not attached before validation: %v", err)
	}
	o.BoxSlots = nil
	if out, err := Generate(context.Background(), o, strings.NewReader("input")); err == nil || len(out) != 0 {
		t.Fatal("unconfigured frontend bounded operation accepted")
	}
	m.Functions[0].Body[0].Value.Type = kir.TypeBool
	data, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(frontend, []byte("#!/bin/sh\nprintf '%s' '"+string(data)+"'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	o.BoxSlots = &n
	if out, err := Generate(context.Background(), o, strings.NewReader("input")); err == nil || len(out) != 0 {
		t.Fatal("capacity injection bypassed expression validation")
	}
}

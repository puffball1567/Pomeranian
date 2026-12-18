package cppfrontendtest

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendFreestandingAtomics(t *testing.T) {
	file, err := os.ReadFile("../../examples/freestanding-atomics.pome")
	if err != nil {
		t.Fatal(err)
	}
	source := string(file)
	frontend := buildFrontend(t)
	options := sourcecompiler.Options{Frontend: frontend, Emit: "kir", Freestanding: true, FreestandingMaxRecordFields: 2}
	encoded, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(encoded)
	if err != nil || !m.UsesAtomics() || m.Memory != "" || m.RequiresNativeThreads() {
		t.Fatalf("unexpected freestanding KIR: %v", err)
	}
	options.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"static_assert(std::atomic_ref<bool>::is_always_lock_free",
		"static_assert(std::atomic_ref<std::uint32_t>::is_always_lock_free",
		"std::atomic_thread_fence(std::memory_order_seq_cst)",
	} {
		if !strings.Contains(string(cpp), want) {
			t.Errorf("generated C++ is missing %q", want)
		}
	}
	options.FreestandingMaxRecordFields = 1
	if _, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source)); err == nil || !strings.Contains(err.Error(), "freestanding core") {
		t.Fatalf("compare-exchange result bypassed its record cap: %v", err)
	}
}

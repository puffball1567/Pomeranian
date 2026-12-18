package cppfrontendtest

import (
	"os"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendFreestandingMMIO(t *testing.T) {
	binary := buildFrontend(t)
	source, err := os.ReadFile("../../examples/freestanding-mmio/main.pome")
	if err != nil {
		t.Fatal(err)
	}
	raw, diagnostic, err := invoke(t, binary, string(source))
	if err != nil {
		t.Fatalf("source conversion: %v\n%s", err, diagnostic)
	}
	module, err := kir.Decode(raw)
	if err != nil || !module.UsesMMIO() || module.Memory != "" {
		t.Fatalf("expected MMIO without managed storage: %v", err)
	}
	unit, accesses, err := kir.EmitMMIOC(module)
	if err != nil || len(accesses) != 2 {
		t.Fatalf("expected separate read and write definitions: %v, %v", accesses, err)
	}
	if a := accesses[0]; a.Address != 0x40001004 || a.Mode != "read" || a.Width != 4 || a.StoreValue != nil {
		t.Fatalf("wrong read definition: %+v", a)
	}
	if a := accesses[1]; a.Address != 0x40001000 || a.Mode != "write" || a.Width != 4 || a.StoreValue == nil || *a.StoreValue != 42 {
		t.Fatalf("wrong write definition: %+v", a)
	}
	if strings.Count(string(unit), "volatile uint32_t") != 2 {
		t.Fatalf("expected two unsigned 32-bit volatile accesses:\n%s", unit)
	}
	if _, err := kir.EmitCPP(module); err == nil {
		t.Fatal("hosted C++ emission accepted MMIO")
	}
}

func TestCPPFrontendMMIORejections(t *testing.T) {
	binary := buildFrontend(t)
	for _, tc := range []struct{ name, body, want string }{
		{"dynamic address", "let addr:uint64=4096; return mmioRead<uint32>(addr);", "integer literal"},
		{"signed access", "return uint32(mmioRead<int32>(4096));", "requires uint8"},
		{"wrong value width", "let value:uint64=42; mmioWrite<uint32>(4096,value); return 0;", "match the declared width"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, diagnostic, err := invoke(t, binary, "function result():uint32{"+tc.body+"}")
			if err == nil || len(raw) != 0 || !strings.Contains(diagnostic, tc.want) {
				t.Fatalf("expected rejection %q: %v\n%s\n%s", tc.want, err, diagnostic, raw)
			}
		})
	}
}

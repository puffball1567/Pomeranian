package cppfrontendtest

import (
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendAtomicRefParity(t *testing.T) {
	binary := buildFrontend(t)
	source := `function result():boolean{
  let storage:uint32=42; let expected:uint32=1;
  const strong=atomicCompareExchangeRef(storage,expected,expected);
  const weak=atomicCompareExchangeWeakRef(storage,expected,99,"acq_rel","consume");
  return strong || (weak && atomicLoad(storage,"consume") === 99);
}`
	raw, diagnostic, err := invoke(t, binary, source)
	if err != nil {
		t.Fatalf("source conversion: %v\n%s", err, diagnostic)
	}
	module, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"compare_exchange_strong(l1, kir_atomic_desired, std::memory_order_seq_cst, std::memory_order_seq_cst)",
		"compare_exchange_weak(l1, kir_atomic_desired, std::memory_order_acq_rel, std::memory_order_consume)",
		".load(std::memory_order_consume)",
	} {
		if !strings.Contains(string(cpp), want) {
			t.Fatal("missing native operation", want)
		}
	}
}

func TestCPPFrontendAtomicRefRejections(t *testing.T) {
	binary := buildFrontend(t)
	for _, tc := range []struct{ body, want string }{
		{`let x:uint32=1; atomicCompareExchangeRef(x,x,2);`, "distinct mutable"},
		{`let x:uint32=1; const old:uint32=1; atomicCompareExchangeRef(x,old,2);`, "distinct mutable"},
		{`let x:uint32=1; atomicCompareExchangeWeakRef(x,1,2);`, "distinct mutable"},
		{`let x:uint32=1; let old:uint16=1; atomicCompareExchangeRef(x,old,2);`, "storage type"},
		{`let x:uint32=1; let old:uint32=1; atomicCompareExchangeRef(x,old,2,"acq_rel","release");`, "failure order"},
		{`let x:uint32=1; atomicStore(x,2,"consume");`, "invalid for atomic-store"},
	} {
		raw, diagnostic, err := invoke(t, binary, "function result():int64{"+tc.body+"return 0;}")
		if err == nil || len(raw) != 0 || !strings.Contains(diagnostic, tc.want) {
			t.Fatalf("expected %q: %v\n%s\n%s", tc.want, err, diagnostic, raw)
		}
	}
}

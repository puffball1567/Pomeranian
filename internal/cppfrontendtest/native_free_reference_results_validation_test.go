package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendNativeFreeReferenceResultRejections(t *testing.T) {
	path := nativeFreeReferenceCatalog(t)
	for _, body := range []string{
		`const a=Create(uint64(1));RefU64(a);`,
		`const a=Create(uint64(1));Bump(a,uint64(2));`,
		`const a=Create(uint64(1));TakeU64(a);ReadU64(a);`,
		`const a=Create(uint64(1));InspectU64(a);ReadU64(a);`,
		`const a=Create(uint64(1));StaticTake(a);ReadU64(a);`,
		`const a=Create(uint64(1));Stable(a);ReadU64(a);`,
		`const a=Create(uint64(1));const b=Create(uint64(2));Pick(a,b,true);ReadU64(b);`,
		`const a=Create(uint64(1));Pick(a,a,true);`,
		`const a=Create(uint64(1));const f=ReadU64;f(a);`,
	} {
		source := `import cpp {Create,ReadU64,RefU64,Bump,TakeU64,InspectU64,StaticTake,Stable,Pick} from "references";function result():int64{` + body + `return 42;}`
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid free reference source accepted", body)
		}
	}
}

func TestCPPFrontendNativeFreeReferenceResultDiscoveryGuards(t *testing.T) {
	base := nativeFreeReferencePlan(t)
	for _, s := range []struct{ name, mode string }{
		{"read_u64", "ref-copy"}, {"ref_u64", "const-ref-copy"},
		{"read_u64", "const-rvalue-ref-copy"}, {"take_u64", "ref-copy"},
		{"take_u64", "const-rvalue-ref-copy"}, {"inspect_u64", "rvalue-ref-copy"},
		{"read_u64", "receiver-const-ref-discard"}, {"read_u64", ""},
		{"bare", "const-ref-copy"}, {"choose", "const-ref-copy"},
		{"Number::Number", "const-ref-copy"},
		{"Operations::throwing", "const-ref-copy"}, {"Operations::deleted", "const-ref-copy"}, {"Operations::hidden", "const-ref-copy"},
	} {
		life := "until-copy"
		if s.mode == "" {
			life = ""
		}
		if s.mode == "receiver-const-ref-discard" {
			life = "until-discard"
		}
		p := base
		p.Functions = []cppbindings.DiscoverySelection{{Name: "Invalid", Symbol: "free_ref_results::" + s.name, NoEscape: true, TrustReason: "Negative free reference selection.", ResultPassing: s.mode, ResultLifetime: life}}
		out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeFreeReferenceDirectory}})
		if err == nil || len(out) != 0 {
			t.Fatal("incompatible free reference selection accepted", s)
		}
	}
}

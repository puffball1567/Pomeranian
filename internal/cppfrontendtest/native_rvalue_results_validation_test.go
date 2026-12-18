package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendNativeRvalueResultRejections(t *testing.T) {
	path := nativeRvalueCatalog(t)
	for _, body := range []string{
		`const a=Create(uint64(1));BumpR(a);`,
		`const a=Create(uint64(1));ViewSelf(a);`,
		`const a=Create(uint64(1));TakeU64(a);Read(a);`,
		`const a=Create(uint64(1));ConstU64(a);Read(a);`,
		`const a=Create(uint64(1));FinishSelf(a);Read(a);`,
		`const a=Create(uint64(1));ConstFinishSelf(a);Read(a);`,
		`const a=Create(uint64(1));const f=TakeU64;f(a);`,
		`let a=Create(uint64(1));const result=ViewSelf(a);`,
	} {
		source := `import cpp {Create,Read,TakeU64,ConstU64,BumpR,ViewSelf,FinishSelf,ConstFinishSelf} from "references";function result():int64{` + body + `return 42;}`
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid rvalue projection accepted", body)
		}
	}
}

func TestCPPFrontendNativeRvalueResultDiscoveryGuards(t *testing.T) {
	base := nativeRvaluePlan(t)
	for _, s := range []struct{ name, mode string }{
		{"read_u64", "const-rvalue-ref-copy"}, {"bump", "rvalue-ref-copy"},
		{"peek_rvalue", "const-ref-copy"}, {"bump_rvalue", "ref-copy"},
		{"peek_rvalue", "rvalue-ref-copy"}, {"bump_rvalue", "const-rvalue-ref-copy"},
		{"peek_rvalue", "receiver-const-rvalue-ref-discard"},
		{"view_self", "rvalue-ref-copy"}, {"finish_self", "receiver-ref-discard"},
		{"volatile_rvalue", "rvalue-ref-copy"}, {"peek_rvalue", ""},
	} {
		p := base
		life := "until-copy"
		if s.mode == "receiver-const-rvalue-ref-discard" || s.mode == "receiver-ref-discard" {
			life = "until-discard"
		}
		if s.mode == "" {
			life = ""
		}
		p.Functions = []cppbindings.DiscoverySelection{{Name: "Invalid", Symbol: "native_ref_results::Number::" + s.name, NoEscape: true, TrustReason: "Negative reference-kind projection selection.", ResultPassing: s.mode, ResultLifetime: life}}
		out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeReferenceDirectory}})
		if err == nil || len(out) != 0 {
			t.Fatal("incompatible native rvalue selection accepted", s)
		}
	}
}

package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendNativeReferenceResultRejections(t *testing.T) {
	path := nativeReferenceCatalog(t)
	for _, body := range []string{
		`const a=Create(uint64(1));Bump(a);`,
		`const a=Create(uint64(1));Add(a,uint64(1));`,
		`const a=Create(uint64(1));Finish(a);Read(a);`,
		`const a=Create(uint64(1));FinishMut(a);Read(a);`,
		`const a=Create(uint64(1));Touch(a);Read(a);`,
		`const a=Create(uint64(1));InspectR(a);Read(a);`,
		`const a=Create(uint64(1));const f=Read;f(a);`,
		`let a=Create(uint64(1));const b=Add(a,uint64(2));`,
	} {
		source := `import cpp {Create,Read,Add,Bump,Finish,FinishMut,Touch,InspectR} from "references";function result():int64{` + body + `return 42;}`
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid reference projection source accepted", body)
		}
	}
}

func TestCPPFrontendNativeReferenceResultDiscoveryGuards(t *testing.T) {
	base := nativeReferencePlan(t)
	for _, s := range []struct{ name, mode string }{
		{"throwing", "const-ref-copy"}, {"deleted", "const-ref-copy"}, {"hidden", "const-ref-copy"},
		{"scalar", "const-ref-copy"}, {"read_u64", "ref-copy"}, {"bump", "const-ref-copy"},
		{"other_kind", "const-ref-copy"}, {"read_u64", ""},
	} {
		p := base
		life := "until-copy"
		if s.mode == "" {
			life = ""
		}
		p.Functions = []cppbindings.DiscoverySelection{{Name: "Invalid", Symbol: "native_ref_results::Number::" + s.name, NoEscape: true, TrustReason: "Negative native result projection selection.", ResultPassing: s.mode, ResultLifetime: life}}
		if out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeReferenceDirectory}}); err == nil || len(out) != 0 {
			t.Fatal("invalid native reference selection accepted", s)
		}
	}
}

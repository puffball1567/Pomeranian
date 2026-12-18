package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendNativeScalarConversionRejections(t *testing.T) {
	catalog := scalarConversionCatalog(t)
	for _, body := range []string{
		`const a=Create(uint64(1));Change(a);`,
		`let a=Create(uint64(1));Finish(a);ToU64(a);`,
		`const a=Create(uint64(1));FinishConst(a);ToU64(a);`,
		`const a=Create(uint64(1));const read=ToU64;read(a);`,
		`const a=Create(uint64(1));ToU64(a,uint64(2));`,
		`const a=Create(uint64(1));Change(Finish(a));`,
	} {
		source := `import cpp {Create,ToU64,Change,Finish,FinishConst} from "conversions";function result():int64{` + body + `return 42;}`
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid conversion source accepted", body)
		}
	}
}

func TestCPPFrontendNativeScalarConversionDiscoveryGuards(t *testing.T) {
	base := scalarConversionPlan(t)
	for _, owner := range []string{"Throwing", "Deleted", "Hidden", "Missing"} {
		p := base
		p.Functions = []cppbindings.DiscoverySelection{{Name: "Invalid", Symbol: "scalar_conversions::" + owner + "::operator std::uint64_t", NoEscape: true, TrustReason: "Negative native declaration selection."}}
		if out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{scalarConversionDirectory}}); err == nil || len(out) != 0 {
			t.Fatal("invalid conversion declaration accepted", owner)
		}
	}
}

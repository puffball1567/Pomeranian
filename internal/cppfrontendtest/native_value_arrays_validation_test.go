package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendNativeValueArrayRejections(t *testing.T) {
	path := nativeValueArrayCatalog(t)
	for _, body := range []string{
		`const a=Create(uint64(1));RefU64(a);`,
		`const a=Create(uint64(1));Replace(a,[uint64(1),uint64(2),uint64(3)]);`,
		`const a=Create(uint64(1));TakeU64(a);ReadU64(a);`,
		`const a=Create(uint64(1));InspectU64(a);ReadU64(a);`,
		`const a=Create(uint64(1));FreeTake(a);ReadU64(a);`,
		`FromArray([uint64(1),uint64(2)]);`,
		`const signed:int64[3]=[1,2,3];FromArray(signed);`,
		`const a=Create(uint64(1));const x=ReadMode(a);const y:[3]uint64=x;`,
	} {
		source := `import cpp {Create,FromArray,ReadU64,RefU64,Replace,TakeU64,InspectU64,FreeTake,ReadMode} from "arrays";function result():int64{` + body + `return 42;}`
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid native array source accepted", body)
		}
	}
}

func TestCPPFrontendNativeValueArrayDiscoveryGuards(t *testing.T) {
	base := nativeValueArrayPlan(t)
	for _, s := range []struct{ name, mode string }{
		{"read_u64", "ref-copy"}, {"ref_u64", "const-ref-copy"},
		{"take_u64", "const-rvalue-ref-copy"}, {"inspect_u64", "rvalue-ref-copy"},
		{"copy_u64", "const-ref-copy"}, {"read_u64", ""},
		{"read_u64", "receiver-const-ref-discard"},
	} {
		life := "until-copy"
		if s.mode == "" {
			life = ""
		}
		if s.mode == "receiver-const-ref-discard" {
			life = "until-discard"
		}
		p := base
		p.Functions = []cppbindings.DiscoverySelection{{Name: "Invalid", Symbol: "native_arrays::Grid::" + s.name, NoEscape: true, TrustReason: "Negative native array result selection.", ResultPassing: s.mode, ResultLifetime: life}}
		out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeValueArrayDirectory}})
		if err == nil || len(out) != 0 {
			t.Fatal("incompatible array reference projection accepted", s)
		}
	}
}

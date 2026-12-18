package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendNativeStringValueRejections(t *testing.T) {
	path := nativeStringValueCatalog(t)
	for _, body := range []string{
		`const a=Create("a");MutableText(a);`,
		`const a=Create("a");WriteValue(a,"b");`,
		`const a=Create("a");FinishText(a);ReadText(a);`,
		`const a=Create("a");FinishMutable(a);ReadText(a);`,
		`const a=Create("a");FinishConst(a);ReadText(a);`,
		`const a=Create("a");FreeTake(a);ReadText(a);`,
		`Create(uint64(1));`,
		`const a=Create("a");const callback=ReadText;callback(a);`,
	} {
		source := `import cpp {Create,ReadText,MutableText,WriteValue,FinishText,FinishMutable,FinishConst,FreeTake} from "text";function result():int64{` + body + `return 42;}`
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid native string source accepted", body)
		}
	}
}

func TestCPPFrontendNativeStringValueDiscoveryGuards(t *testing.T) {
	base := nativeStringValuePlan(t)
	for _, s := range []struct{ name, mode string }{
		{"read", "ref-copy"}, {"reference", "const-ref-copy"}, {"rvalue", "ref-copy"},
		{"copy", "const-ref-copy"}, {"read", ""}, {"view", ""},
		{"view", "const-ref-copy"}, {"bad_view_reference", "const-ref-copy"},
		{"wide", ""}, {"throwing", "const-ref-copy"}, {"deleted", "const-ref-copy"}, {"hidden", "const-ref-copy"},
	} {
		life := "until-copy"
		if s.mode == "" {
			life = ""
		}
		p := base
		p.Functions = []cppbindings.DiscoverySelection{{Name: "Invalid", Symbol: "native_strings::Text::" + s.name, NoEscape: true, TrustReason: "Negative native string selection.", ResultPassing: s.mode, ResultLifetime: life}}
		out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeStringValueDirectory}})
		if err == nil || len(out) != 0 {
			t.Fatal("incompatible native string declaration accepted", s)
		}
	}
}

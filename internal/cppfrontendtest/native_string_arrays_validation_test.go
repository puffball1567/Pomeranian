package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendNativeStringArraysRejections(t *testing.T) {
	catalog := nativeStringArrayCatalog(t)
	prefix := `import cpp {CreateMove,Read,Rvalue,Finish,ReplaceMove,EchoMove} from "strings";function result():int64{`
	for _, body := range []string{
		`const owner=CreateMove(["x","y"]);Rvalue(owner);`,
		`const owner=CreateMove(["x","y"]);Finish(owner);Read(owner);`,
		`let owner=CreateMove(["x","y"]);ReplaceMove(owner,[1,2]);`,
		`EchoMove(["one"]);`,
		`const callback=EchoMove;callback(["x","y"]);`,
	} {
		out, err := generateCPPImport(t, prefix+body+`return 42;}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid string-array source admitted", body)
		}
	}
}
func TestCPPFrontendNativeStringArraysDiscoveryGuards(t *testing.T) {
	base := nativeStringArrayPlan(t)
	for _, tc := range []struct {
		symbol, mode string
		escape       bool
	}{
		{"Holder::read", "ref-copy", true}, {"Holder::rvalue", "const-rvalue-ref-copy", true},
		{"Holder::reference", "rvalue-ref-copy", true}, {"global_move", "", false},
		{"global_reference", "string-view-ref-copy", false}, {"global_read", "string-value", false},
		{"mutable_rows", "", true}, {"volatile_rows", "", true}, {"views", "", false}, {"throwing", "", false},
	} {
		plan := base
		life := ""
		if tc.mode != "" && tc.mode != "string-value" {
			life = "until-copy"
		}
		plan.Functions = []cppbindings.DiscoverySelection{{Name: "Invalid", Symbol: "string_arrays::" + tc.symbol, NoEscape: tc.escape, ResultPassing: tc.mode, ResultLifetime: life, TrustReason: "Negative exact owning-array declaration selection."}}
		out, err := cppbindings.Discover(context.Background(), plan, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeStringArrayDirectory}})
		if err == nil || len(out) != 0 {
			t.Fatal("incompatible string-array declaration admitted", tc)
		}
	}
}

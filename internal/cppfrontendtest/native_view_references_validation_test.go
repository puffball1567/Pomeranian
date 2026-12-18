package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendNativeViewReferencesRejections(t *testing.T) {
	path := nativeViewReferenceCatalog(t)
	for _, body := range []string{`const a=CreateBorrow("a");Reference(a);`, `const a=CreateBorrow("a");Finish(a);Read(a);`, `const a=CreateMove("a");FinishMutable(a);Read(a);`, `const a=CreateConst("a");FinishConst(a);Read(a);`, `const a=CreateBorrow("a");FreeTake(a);Read(a);`, `EchoMove(uint64(1));`, `const callback=EchoMove;callback("a");`} {
		out, err := generateCPPImport(t, `import cpp {CreateBorrow,CreateMove,CreateConst,Read,Reference,Finish,FinishMutable,FinishConst,FreeTake,EchoMove} from "views";function result():int64{`+body+`return 42;}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid view source", body)
		}
	}
}
func TestCPPFrontendNativeViewReferencesDiscoveryGuards(t *testing.T) {
	base := nativeViewReferencePlan(t)
	for _, tc := range []struct {
		symbol, mode string
		escape       bool
	}{
		{"Holder::read", "string-view-ref-copy", true}, {"Holder::reference", "string-view-rvalue-ref-copy", true}, {"Holder::rvalue", "string-view-const-rvalue-ref-copy", true}, {"global_reference", "string-view-const-ref-copy", false}, {"global_move", "string-view-copy", false}, {"global_read", "const-ref-copy", false}, {"wrong_string", "string-view-ref-copy", false}, {"wide", "string-view-ref-copy", false}, {"throwing", "string-view-ref-copy", false}, {"mutable_view", "", true}, {"volatile_view", "", true}, {"global_read", "", false},
	} {
		p := base
		life := "until-copy"
		if tc.mode == "" {
			life = ""
		}
		p.Functions = []cppbindings.DiscoverySelection{{Name: "Invalid", Symbol: "view_refs::" + tc.symbol, NoEscape: tc.escape, ResultPassing: tc.mode, ResultLifetime: life, TrustReason: "Negative exact view reference declaration selection."}}
		out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeViewReferenceDirectory}})
		if err == nil || len(out) != 0 {
			t.Fatal("incompatible view declaration", tc)
		}
	}
}

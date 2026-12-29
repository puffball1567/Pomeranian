package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeFreeValueCallsRejections(t *testing.T) {
	path := nativeFreeValueCatalog(t)
	for _, body := range []string{`TextMove(uint64(1));`, `ScalarU64Move("bad");`, `ArrayU64Move([uint64(1),uint64(2)]);`, `ArrayU64Move(["a","b","c"]);`, `const callback=TextMove;callback("a");`, `const callback=GlobalMove;callback();`} {
		out, err := generateCPPImport(t, `import cpp {TextMove,ScalarU64Move,ArrayU64Move,GlobalMove} from "free_values";function result():int64{`+body+`return 42;}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid free source accepted", body)
		}
	}
}
func TestCPPFrontendNativeFreeValueCallsDiscoveryGuards(t *testing.T) {
	base := nativeFreeValuePlan(t)
	for _, tc := range []struct {
		symbol, mode string
		escape       bool
	}{
		{"text_move", "const-rvalue-ref-copy", true}, {"text_lvalue", "rvalue-ref-copy", true}, {"global_move", "ref-copy", false}, {"global_read", "rvalue-ref-copy", false}, {"text_view", "const-ref-copy", true}, {"global_move", "", false}, {"global_move", "receiver-rvalue-ref-discard", false}, {"mutable_input", "", true}, {"volatile_input", "", true}, {"throwing", "rvalue-ref-copy", true}, {"deleted", "rvalue-ref-copy", true},
	} {
		p := base
		life := "until-copy"
		if tc.mode == "" {
			life = ""
		}
		if tc.mode == "receiver-rvalue-ref-discard" {
			life = "until-discard"
		}
		p.Functions = []cppbindings.DiscoverySelection{{Name: "Invalid", Symbol: "free_values::" + tc.symbol, NoEscape: tc.escape, ResultPassing: tc.mode, ResultLifetime: life, TrustReason: "Negative exact free value boundary selection."}}
		out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeFreeValueDirectory}})
		if err == nil || len(out) != 0 {
			t.Fatal("incompatible free selection", tc)
		}
	}
	p := base
	p.Functions = []cppbindings.DiscoverySelection{{Name: "Invalid", Symbol: "free_values::move", Signature: &cppbindings.DiscoverySignature{Parameters: []kir.Type{kir.TypeU64}, Result: kir.TypeU64, ParameterPassing: []string{"rvalue-ref"}}, ResultPassing: "rvalue-ref-copy", ResultLifetime: "until-copy", TrustReason: "Missing nonescape contract."}}
	if out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeFreeValueDirectory}}); err == nil || len(out) != 0 {
		t.Fatal("borrowed rvalue without nonescape accepted")
	}
}

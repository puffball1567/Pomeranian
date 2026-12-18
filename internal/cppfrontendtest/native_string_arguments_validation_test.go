package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeStringArgumentsRejections(t *testing.T) {
	path := nativeStringArgumentCatalog(t)
	for _, body := range []string{
		`const a=CreateMove("a");ReplaceMove(a,"b");`,
		`const a=CreateConstMove("a");ReplaceConstMove(a,"b");`,
		`const a=CreateView("a");ReplaceView(a,"b");`,
		`const a=CreateMove("a");FreeReplaceMove(a,"b");`,
		`CreateMove(uint64(1));`, `CreateConstMove(true);`, `CreateView([1]);`,
		`let a=CreateMove("a");const callback=ReplaceMove;callback(a,"b");`,
	} {
		src := `import cpp {CreateMove,CreateConstMove,CreateView,ReplaceMove,ReplaceConstMove,ReplaceView,FreeReplaceMove} from "arguments";function result():int64{` + body + `return 42;}`
		out, err := generateCPPImport(t, src, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid native string argument accepted", body)
		}
	}
}

func TestCPPFrontendNativeStringArgumentsDiscoveryGuards(t *testing.T) {
	base := nativeStringArgumentPlan(t)
	for _, tc := range []struct{ symbol, mode string }{
		{"Text::Text", "string-value"}, {"Text::Text", "string-const-ref"}, {"Text::Text", "string-view"},
		{"Text::replace", "string-value"}, {"Text::replace", "string-const-ref"}, {"Text::replace", "string-view"},
		{"Text::mutable_view", ""}, {"Text::mutable_string", ""},
		{"Text::throwing", ""}, {"Text::deleted", ""}, {"Text::hidden", ""},
	} {
		p := base
		s := cppbindings.DiscoverySelection{Name: "Invalid", Symbol: "string_arguments::" + tc.symbol, NoEscape: true, TrustReason: "Negative exact native string argument selection."}
		if tc.mode != "" {
			s.Signature = &cppbindings.DiscoverySignature{Parameters: []kir.Type{kir.TypeString}, ParameterPassing: []string{tc.mode}, Result: "string"}
			if tc.symbol == "Text::Text" {
				s.Signature.Result = "void"
			} else {
				s.ResultPassing = "const-ref-copy"
				s.ResultLifetime = "until-copy"
			}
		}
		p.Functions = []cppbindings.DiscoverySelection{s}
		out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeStringArgumentDirectory}})
		if err == nil || len(out) != 0 {
			t.Fatal("incompatible native argument accepted", tc)
		}
	}
	p := base
	p.Functions = append([]cppbindings.DiscoverySelection(nil), base.Functions[:1]...)
	p.Functions[0].NoEscape = false
	if out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeStringArgumentDirectory}}); err == nil || len(out) != 0 {
		t.Fatal("rvalue input accepted without nonescape promise")
	}
}

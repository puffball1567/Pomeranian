package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeSnapshotArgumentsRejections(t *testing.T) {
	path := nativeSnapshotArgumentCatalog(t)
	for _, body := range []string{
		`const a=CreateMove([uint64(1),uint64(2),uint64(3)]);ScalarU64Move(a,uint64(7));`,
		`const a=CreateMove([uint64(1),uint64(2),uint64(3)]);ArrayU64Const(a,[uint64(1),uint64(2),uint64(3)]);`,
		`CreateMove([uint64(1),uint64(2)]);`, `CreateConst("bad");`,
		`let a=CreateMove([uint64(1),uint64(2),uint64(3)]);ScalarU64Move(a,"bad");`,
		`let a=CreateMove([uint64(1),uint64(2),uint64(3)]);ArrayU64Const(a,["x","y","z"]);`,
		`let a=CreateMove([uint64(1),uint64(2),uint64(3)]);const callback=ScalarU64Move;callback(a,uint64(7));`,
	} {
		src := `import cpp {CreateMove,CreateConst,ScalarU64Move,ArrayU64Const} from "snapshots";function result():int64{` + body + `return 42;}`
		out, err := generateCPPImport(t, src, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid snapshot source accepted", body)
		}
	}
}
func TestCPPFrontendNativeSnapshotArgumentsDiscoveryGuards(t *testing.T) {
	base := nativeSnapshotArgumentPlan(t)
	for _, tc := range []struct{ symbol, mode string }{
		{"Carrier::Carrier", "value"}, {"Carrier::Carrier", "const-ref"}, {"Carrier::array", "value"}, {"Carrier::array", "const-ref"},
		{"Carrier::mutable_input", ""}, {"Carrier::volatile_input", ""}, {"Carrier::throwing", ""}, {"Carrier::deleted", ""}, {"Carrier::hidden", ""},
	} {
		p := base
		s := cppbindings.DiscoverySelection{Name: "Invalid", Symbol: "snapshot_arguments::" + tc.symbol, NoEscape: true, TrustReason: "Negative exact native snapshot category selection."}
		if tc.mode != "" {
			s.Signature = &cppbindings.DiscoverySignature{Parameters: []kir.Type{kir.ArrayType(3, kir.TypeU64)}, Result: kir.ArrayType(3, kir.TypeU64), ParameterPassing: []string{tc.mode}}
			if tc.symbol == "Carrier::Carrier" {
				s.Signature.Result = kir.TypeVoid
			}
		}
		p.Functions = []cppbindings.DiscoverySelection{s}
		out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeSnapshotArgumentDirectory}})
		if err == nil || len(out) != 0 {
			t.Fatal("incompatible native declaration accepted", tc)
		}
	}
	p := base
	p.Functions = append([]cppbindings.DiscoverySelection(nil), base.Functions[:1]...)
	p.Functions[0].NoEscape = false
	if out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeSnapshotArgumentDirectory}}); err == nil || len(out) != 0 {
		t.Fatal("rvalue accepted without nonescape promise")
	}
}

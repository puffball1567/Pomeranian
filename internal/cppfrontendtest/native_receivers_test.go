package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNativeReceiverQualifiers(t *testing.T) {
	data, err := generateCPPImport(t, nativeReceiverSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeReceiverCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, fn := range m.Functions {
		if strings.HasPrefix(fn.Name, "FinishThrough_") && fn.Parameters[0].Ownership != kir.OwnershipConsume {
			t.Fatal("forwarding must consume", fn)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t seed;while(std::cin>>seed){")
	for _, f := range collectionFixtures() {
		if f.name == "string" {
			continue
		}
		fn := functions["Evaluate_"+f.name]
		if fn.Symbol == "" {
			t.Fatal("missing evaluator", f.name)
		}
		fmt.Fprintf(&h, "{const auto r=%s(seed);for(auto v:r.%s)WriteValue(v);for(auto v:r.%s)WriteValue(v);for(auto v:r.%s)WriteValue(v);}", fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "tags"), collectionResultSlot(t, fn.Result, "state"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, uint64(seed))
		for _, f := range collectionFixtures() {
			if f.name == "string" {
				continue
			}
			xs := f.values(uint64(seed))
			for _, v := range []collectionValue{xs[0], xs[1], xs[1], xs[2], collectionToken(uint64(1)), collectionToken(uint64(2)), collectionToken(uint64(3)), collectionToken(uint64(4)), collectionToken(uint64(0)), collectionToken(uint64(4)), collectionToken(uint64(4))} {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d inputs × 11 payloads × 11 values = %d values/mode; four exact receiver overloads and four balanced logical native resources", len(lazyOwnerInputs()), len(lazyOwnerInputs())*121)
}

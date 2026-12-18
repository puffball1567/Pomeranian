package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func handwrittenNativeConsumingValues(xs []collectionValue) []collectionValue {
	// The model returns complete payload values and logical resource counts.
	// Native move counts are a separate C++ transport assertion below.
	indices := []int{0, 1, 2, 3, 4, 0, 1, 2, 3, 4}
	var out []collectionValue
	for _, i := range indices {
		out = append(out, xs[i])
	}
	return append(out, collectionToken(uint64(0)), collectionToken(uint64(12)), collectionToken(uint64(12)))
}
func TestCPPFrontendNativeConsumingArguments(t *testing.T) {
	raw, err := generateCPPImport(t, nativeConsumingSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeConsumingCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
		if strings.HasPrefix(f.Name, "Forward_") && f.Parameters[0].Ownership != kir.OwnershipConsume {
			t.Fatal("forwarding must consume", f)
		}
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
			t.Fatal("missing evaluator")
		}
		fmt.Fprintf(&h, "{const auto r=%s(seed);for(auto v:r.%s)WriteValue(v);for(auto v:r.%s)WriteValue(v);}", fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "state"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, uint64(seed))
		for _, f := range collectionFixtures() {
			if f.name == "string" {
				continue
			}
			for _, v := range handwrittenNativeConsumingValues(f.values(uint64(seed))) {
				fmt.Fprint(&want, v.token, " ")
			}
			fmt.Fprint(&want, "10 ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d observations × eleven payloads: %d Go-modeled payload/lifetime values plus %d native move-trace assertions per mode; twelve balanced heap resources and 10 moves per evaluation", len(lazyOwnerInputs()), len(lazyOwnerInputs())*11*13, len(lazyOwnerInputs())*11)
}

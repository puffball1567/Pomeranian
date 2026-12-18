package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func handwrittenNativeMemberTemplates(xs []collectionValue) []collectionValue {
	indices := []int{0, 1, 2, 3, 2, 2, 2, 4, 2}
	var out []collectionValue
	for _, i := range indices {
		out = append(out, xs[i])
	}
	return append(out, collectionToken(uint64(9223372036854775806)), collectionToken(uint64(0)), collectionToken(uint64(4)), collectionToken(uint64(4)))
}
func TestCPPFrontendNativeMemberTemplates(t *testing.T) {
	raw, err := generateCPPImport(t, nativeMemberTemplateSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeMemberTemplateCatalog(t)})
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
		if strings.HasPrefix(f.Name, "Observe_") && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("template observation did not infer borrowing")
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
			t.Fatal("missing typed evaluator")
		}
		fmt.Fprintf(&h, "{const auto r=%s(seed);for(auto v:r.%s)WriteValue(v);WriteValue(r.%s);for(auto v:r.%s)WriteValue(v);}", fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "tag"), collectionResultSlot(t, fn.Result, "state"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, uint64(seed))
		for _, f := range collectionFixtures() {
			if f.name == "string" {
				continue
			}
			for _, v := range handwrittenNativeMemberTemplates(f.values(uint64(seed))) {
				fmt.Fprint(&want, v.token, " ")
			}
			fmt.Fprint(&want, "3 ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d observations × eleven payload types: %d Go-modeled payload/tag/lifetime values and %d native move assertions per mode; four balanced heap resources and three native moves", len(lazyOwnerInputs()), len(lazyOwnerInputs())*11*13, len(lazyOwnerInputs())*11)
}

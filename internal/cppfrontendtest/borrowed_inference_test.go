package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendBorrowedInference(t *testing.T) {
	checkBorrowedInference(t, borrowedInferenceSource())
}

func checkBorrowedInference(t *testing.T, source string) {
	t.Helper()
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]kir.Function{}
	for _, f := range m.Functions {
		names[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for _, f := range collectionFixtures() {
		for _, name := range []string{"Inferred_", "FixedInferred_"} {
			fn, ok := names[name+f.name]
			if !ok {
				t.Fatal("missing inferred method evaluator", name, f.name)
			}
			args := "seed,n"
			if name == "FixedInferred_" {
				args = "seed"
			}
			fmt.Fprintf(&h, "{const auto r=%s(%s);", fn.Symbol, args)
			arrays := collectionResultSlot(t, fn.Result, "arrays")
			values := collectionResultSlot(t, fn.Result, "values")
			metrics := collectionResultSlot(t, fn.Result, "metrics")
			state := collectionResultSlot(t, fn.Result, "state")
			if name == "Inferred_" {
				fmt.Fprintf(&h, "for(const auto& a:r.%s)WriteValues(a);", arrays)
			} else {
				fmt.Fprintf(&h, "for(const auto& a:r.%s)for(auto v:a)WriteValue(v);", arrays)
			}
			fmt.Fprintf(&h, "for(auto v:r.%s)WriteValue(v);for(auto v:r.%s)WriteValue(v);for(auto v:r.%s)WriteValue(v);}", values, metrics, state)
		}
	}
	h.WriteString("std::cout<<'\\n';}}")
	count := 0
	for _, seed := range lazyOwnerInputs() {
		n := int(uint64(seed) % 6)
		fmt.Fprintln(&input, uint64(seed), n)
		for _, f := range collectionFixtures() {
			vs := borrowedInferenceReference(f, uint64(seed), n)
			expected := 10*n + n/2 + 43
			if len(vs) != expected {
				t.Fatal("inferred callback observation count", len(vs), expected)
			}
			count += len(vs)
			for _, v := range vs {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input observations × 12 payload types; %d complete values/mode; 17 algorithm families, exact floating bits/string bytes and persistent receiver counters", len(lazyOwnerInputs()), count)
}

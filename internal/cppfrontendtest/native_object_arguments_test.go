package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func handwrittenNativeObjectArguments(xs []collectionValue) []collectionValue {
	type cell struct{ value collectionValue }
	a, b := &cell{xs[0]}, &cell{xs[1]}
	v0, v1 := a.value, b.value
	b.value = xs[2]
	v2 := b.value
	a.value = b.value
	v3 := a.value
	b.value = xs[3]
	a.value = b.value
	v4 := a.value
	b.value = a.value
	snapshot := cell{a.value}
	a.value = xs[4]
	v5 := a.value
	a.value = snapshot.value
	v6 := a.value
	c, d := &cell{a.value}, &cell{b.value}
	return []collectionValue{v0, v1, v2, v3, v4, v5, v6, c.value, d.value, collectionToken(a == a), collectionToken(a == b), collectionToken(a == a), collectionToken(a == c), collectionToken(uint64(0)), collectionToken(uint64(5)), collectionToken(uint64(5)), collectionToken(uint64(0))}
}
func TestCPPFrontendNativeObjectArguments(t *testing.T) {
	raw, err := generateCPPImport(t, nativeObjectArgumentSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeObjectArgumentCatalog(t)})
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
		if strings.HasPrefix(f.Name, "Forward_") && (f.Parameters[0].Ownership != kir.OwnershipBorrowMut || f.Parameters[1].Ownership != kir.OwnershipBorrow) {
			t.Fatal("forwarded reference modes", f)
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
		fmt.Fprintf(&h, "{const auto r=%s(seed);for(auto v:r.%s)WriteValue(v);for(auto v:r.%s)WriteValue(v);for(auto v:r.%s)WriteValue(v);}", fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "identity"), collectionResultSlot(t, fn.Result, "state"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, uint64(seed))
		for _, f := range collectionFixtures() {
			if f.name == "string" {
				continue
			}
			for _, v := range handwrittenNativeObjectArguments(f.values(uint64(seed))) {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d observations × eleven payloads × seventeen values = %d complete values/mode; independent Go mutation/identity model, five balanced resources, zero native moves", len(lazyOwnerInputs()), len(lazyOwnerInputs())*187)
}

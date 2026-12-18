package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

// Independent Go value model: copies create independent values; mutation changes
// only the selected receiver; freeze/thaw preserve the replacement payload.
func handwrittenNativeOwnerResults(xs []collectionValue) []collectionValue {
	type owner struct{ value collectionValue }
	makeOwner := func(x collectionValue) owner { return owner{x} }
	a := makeOwner(xs[0])
	first := a.value
	b := makeOwner(a.value)
	a.value = xs[1]
	c := makeOwner(a.value)
	changed, copied, set := a.value, b.value, c.value
	frozen := makeOwner(xs[2])
	frozenValue := frozen.value
	d := frozen
	thawed := d.value
	d = makeOwner(xs[3])
	replaced := d.value
	e := makeOwner(makeOwner(xs[4]).value)
	return []collectionValue{first, changed, copied, set, frozenValue, thawed, replaced, e.value, collectionToken(uint64(0)), collectionToken(uint64(7)), collectionToken(uint64(7))}
}
func TestCPPFrontendNativeOwnerResults(t *testing.T) {
	raw, err := generateCPPImport(t, nativeOwnerResultSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeOwnerResultCatalog(t)})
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
			for _, v := range handwrittenNativeOwnerResults(f.values(uint64(seed))) {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Logf("%d inputs × eleven payloads × eleven complete values = %d values/mode; independent Go model and seven balanced logical resources", len(lazyOwnerInputs()), len(lazyOwnerInputs())*121)
}

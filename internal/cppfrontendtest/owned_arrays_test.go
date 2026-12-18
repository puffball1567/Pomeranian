package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedArrays(t *testing.T) {
	m := standardTextModule(t, ownedArraysFiles(), "main.kirsrc", sourcecompiler.Options{})
	if m.Memory != kir.MemoryHosted {
		t.Fatal("owning array lost hosted lifetime profile")
	}
	inferred := kir.InferOwnership(m)
	for _, f := range inferred.Functions {
		if len(f.Parameters) == 0 {
			continue
		}
		var want kir.OwnershipMode
		if strings.HasPrefix(f.Name, "Forward") {
			want = kir.OwnershipConsume
		}
		if strings.HasPrefix(f.Name, "Read") {
			want = kir.OwnershipBorrow
		}
		if strings.HasPrefix(f.Name, "Change") {
			want = kir.OwnershipBorrowMut
		}
		if want != "" && f.Parameters[0].Ownership != want {
			t.Fatal("array ownership inference", f.Name, f.Parameters[0].Ownership, want)
		}
	}
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("array owner transport changed", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]string{}
	for _, f := range m.Functions {
		functions[f.Name] = f.Symbol
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("\nint main(){std::uint64_t x,y;while(std::cin>>x>>y){")
	for _, f := range ownedArrayFamilies() {
		fmt.Fprintf(&h, "{const auto r=%s(x,y);std::cout<<r.F0<<' ';WriteValues(r.F1);}", functions["Run"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range ownedArrayFamilies() {
			fmt.Fprint(&want, "63 12 ")
			for _, v := range ownedArrayOracle(f.values(row[0])[0], f.values(row[1])[0]) {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × %d scalar payloads, twelve stored-value observations and one checked-operation mask", len(rows), len(ownedArrayFamilies()))
}

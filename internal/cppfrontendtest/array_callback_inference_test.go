package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendArrayCallbackInferenceTransport(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"matrix": arrayCallbackInferenceFiles(),
		"shapes": {"main.kirsrc": arrayCallbackInferenceShapes},
	} {
		t.Run(name, func(t *testing.T) {
			m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
			data, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			m, err = kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = kir.EmitCPP(m); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCPPFrontendArrayCallbackInference(t *testing.T) {
	checkArrayCallbackMatrix(t, arrayCallbackInferenceFiles())
}

func checkArrayCallbackMatrix(t *testing.T, files map[string]string) {
	t.Helper()
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
	b, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("noncanonical callback inference KIR", err)
	}
	if bytes.Contains(b, []byte("checked-value")) {
		t.Fatal("frontend checking marker escaped")
	}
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
	h.WriteString("int main(){std::uint64_t seed=0;std::uint32_t n=0;bool missing=false;while(std::cin>>seed>>n>>missing){")
	for _, f := range collectionFixtures() {
		fn := names["Run"+f.name]
		fixed := names["Fixed"+f.name]
		fmt.Fprintf(&h, "{const auto values=%s(seed,n);const auto needle=%s(seed,missing);const auto r=%s(values,needle);for(const auto& a:r.%s)WriteValues(a);for(const auto& v:r.%s)WriteValue(v);for(auto v:r.%s)WriteValue(v);const auto base=%s(seed,3);const std::array<%s,3> a={base.at(0),base.at(1),base.at(2)};const auto q=%s(a,needle);for(const auto& row:q.%s)for(const auto& v:row)WriteValue(v);for(const auto& v:q.%s)WriteValue(v);for(auto v:q.%s)WriteValue(v);}", names["Make"+f.name].Symbol, names["Needle"+f.name].Symbol, fn.Symbol, collectionResultSlot(t, fn.Result, "arrays"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "metrics"), names["Make"+f.name].Symbol, f.cpp, fixed.Symbol, collectionResultSlot(t, fixed.Result, "arrays"), collectionResultSlot(t, fixed.Result, "values"), collectionResultSlot(t, fixed.Result, "metrics"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	for _, row := range genericLoopInputs() {
		flag := 0
		if row.missing {
			flag = 1
		}
		fmt.Fprintln(&input, row.seed, row.n, flag)
		for _, f := range collectionFixtures() {
			fallback := f.find(row.seed, row.missing)
			arrayCallbackInferenceExpected(&want, f.values(row.seed)[:row.n], fallback, false)
			arrayCallbackInferenceExpected(&want, f.values(row.seed)[:3], fallback, true)
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h.String())...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("1024 inputs × twelve families, dynamic nine arrays/four values/eight metrics and fixed three arrays/two values/three metrics; independent generic Go map/fold models")
}

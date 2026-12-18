package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendCPPImportArraySpanSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {WordFixedSpan} from "demo";function result():int64{return int64(WordFixedSpan(["a","b"]));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "std::uint64_t word_fixed_span(std::span<const std::string,2>) noexcept;", true},
		{"mutable", "std::uint64_t word_fixed_span(std::span<std::string,2>) noexcept;", false},
		{"wrong extent", "std::uint64_t word_fixed_span(std::span<const std::string,3>) noexcept;", false},
		{"dynamic extent", "std::uint64_t word_fixed_span(std::span<const std::string>) noexcept;", false},
		{"borrowed elements", "std::uint64_t word_fixed_span(std::span<const std::string_view,2>) noexcept;", false},
		{"throwing", "std::uint64_t word_fixed_span(std::span<const std::string,2>);", false},
	})
}

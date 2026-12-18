package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendCPPImportFixedSpanSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {FixedSum} from "demo";function result():int64{return int64(FixedSum([uint64(1),uint64(2)]));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "std::uint64_t fixed_sum(std::span<const std::uint64_t,2>) noexcept;", true},
		{"wrong extent", "std::uint64_t fixed_sum(std::span<const std::uint64_t,3>) noexcept;", false},
		{"dynamic extent", "std::uint64_t fixed_sum(std::span<const std::uint64_t>) noexcept;", false},
		{"mutable", "std::uint64_t fixed_sum(std::span<std::uint64_t,2>) noexcept;", false},
		{"reference", "std::uint64_t fixed_sum(const std::span<const std::uint64_t,2>&) noexcept;", false},
	})
}

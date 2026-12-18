package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendCPPImportSpanResultSignature(t *testing.T) {
	for _, binding := range []struct{ name, symbol, extent string }{
		{"EmptySpanResult", "empty_span_result", ""},
		{"EmptyFixedResult", "empty_fixed_result", ",0"},
	} {
		cpp, err := generateCPPImport(t, "import cpp {"+binding.name+"} from \"demo\";function result():int64{return len("+binding.name+"());}", sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
		if err != nil {
			t.Fatal(err)
		}
		t.Run(binding.name, func(t *testing.T) {
			checkStringSignatures(t, cpp, []nativeStringSignature{
				{"exact", "std::span<const std::uint64_t" + binding.extent + "> " + binding.symbol + "() noexcept;", true},
				{"mutable", "std::span<std::uint64_t" + binding.extent + "> " + binding.symbol + "() noexcept;", false},
				{"wrong extent", "std::span<const std::uint64_t,1> " + binding.symbol + "() noexcept;", false},
				{"wrong element", "std::span<const std::int64_t" + binding.extent + "> " + binding.symbol + "() noexcept;", false},
				{"throwing", "std::span<const std::uint64_t" + binding.extent + "> " + binding.symbol + "();", false},
			})
		})
	}
}

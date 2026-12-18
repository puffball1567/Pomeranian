package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendCPPImportStringBufferSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {StringBuffer} from "demo";function result():int64{return int64(StringBuffer("a",uint64(7),"b"));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "std::uint64_t string_buffer(const char*,std::size_t,std::uint64_t,const char*,std::size_t) noexcept;", true},
		{"mutable", "std::uint64_t string_buffer(char*,std::size_t,std::uint64_t,const char*,std::size_t) noexcept;", false},
		{"signed count", "std::uint64_t string_buffer(const char*,std::int64_t,std::uint64_t,const char*,std::size_t) noexcept;", false},
		{"unsigned bytes", "std::uint64_t string_buffer(const unsigned char*,std::size_t,std::uint64_t,const char*,std::size_t) noexcept;", false},
		{"missing count", "std::uint64_t string_buffer(const char*,std::uint64_t,const char*,std::size_t) noexcept;", false},
		{"throwing", "std::uint64_t string_buffer(const char*,std::size_t,std::uint64_t,const char*,std::size_t);", false},
	})
}

package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendCPPImportBufferSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {ByteBuffer} from "demo";function result():int64{return int64(ByteBuffer([uint8(0),uint8(255),uint8(1)]));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "std::uint64_t byte_buffer(const std::uint8_t*,std::size_t) noexcept;", true},
		{"mutable", "std::uint64_t byte_buffer(std::uint8_t*,std::size_t) noexcept;", false},
		{"signed length", "std::uint64_t byte_buffer(const std::uint8_t*,std::int64_t) noexcept;", false},
		{"reversed", "std::uint64_t byte_buffer(std::size_t,const std::uint8_t*) noexcept;", false},
		{"missing length", "std::uint64_t byte_buffer(const std::uint8_t*) noexcept;", false},
		{"throwing", "std::uint64_t byte_buffer(const std::uint8_t*,std::size_t);", false},
	})
}

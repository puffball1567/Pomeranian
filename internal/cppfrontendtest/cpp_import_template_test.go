package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendCPPImportTemplateSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {Narrow} from "demo";function result():int64{return int64(Narrow(uint64(42)));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "template<class R,class T> R convert(T) noexcept;", true},
		{"overloaded", "template<class R,class T> R convert(T) noexcept; void convert(int);", true},
		{"not template", "std::uint32_t convert(std::uint64_t) noexcept;", false},
		{"wrong type arity", "template<class R> R convert(std::uint64_t) noexcept;", false},
		{"value parameter", "template<int R,class T> std::uint32_t convert(T) noexcept;", false},
		{"wrong return", "template<class R,class T> std::uint64_t convert(T) noexcept;", false},
		{"throwing", "template<class R,class T> R convert(T);", false},
		{"constraint", "template<class R,class T> requires(sizeof(R)>sizeof(T)) R convert(T) noexcept;", false},
	})
}

func TestCPPFrontendCPPImportTemplateConstantSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {Sequence} from "demo";function result():int64{return int64(Sequence(uint64(1))[0]);}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "template<class T,std::uint64_t N,bool B> std::array<T,N> sequence(T) noexcept;", true},
		{"wrong kind", "template<class T,class N,bool B> std::array<T,2> sequence(T) noexcept;", false},
		{"wrong shape", "template<class T,std::uint64_t N,bool B> std::array<T,N+1> sequence(T) noexcept;", false},
		{"constraint", "template<class T,std::uint64_t N,bool B> requires(N>2) std::array<T,N> sequence(T) noexcept;", false},
	})
}

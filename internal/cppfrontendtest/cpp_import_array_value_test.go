package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendCPPImportArrayValueSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {JoinWords} from "demo";function result():int64{return len(JoinWords(["a","b"],["c","d"])[0]);}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "std::array<std::string,2> join_words(std::array<std::string,2>,const std::array<std::string,2>&) noexcept;", true},
		{"borrowed result", "const std::array<std::string,2>& join_words(std::array<std::string,2>,const std::array<std::string,2>&) noexcept;", false},
		{"wrong extent", "std::array<std::string,3> join_words(std::array<std::string,2>,const std::array<std::string,2>&) noexcept;", false},
		{"mutable reference", "std::array<std::string,2> join_words(std::array<std::string,2>,std::array<std::string,2>&) noexcept;", false},
		{"wrong element", "std::array<std::string_view,2> join_words(std::array<std::string,2>,const std::array<std::string,2>&) noexcept;", false},
		{"throwing", "std::array<std::string,2> join_words(std::array<std::string,2>,const std::array<std::string,2>&);", false},
	})
}

package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendCPPImportReferenceResultSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {TextRef} from "demo";function result():int64{return len(TextRef("abc"));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "const std::string& text_ref(const std::string&) noexcept;", true},
		{"value", "std::string text_ref(const std::string&) noexcept;", false},
		{"mutable", "std::string& text_ref(const std::string&) noexcept;", false},
		{"rvalue", "const std::string&& text_ref(const std::string&) noexcept;", false},
		{"view", "std::string_view text_ref(const std::string&) noexcept;", false},
		{"throwing", "const std::string& text_ref(const std::string&);", false},
	})
}

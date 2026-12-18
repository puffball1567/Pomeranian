package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendCPPImportViewResultSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {EmptyBorrowedView} from "demo";function result():int64{return len(EmptyBorrowedView());}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "std::string_view empty_view() noexcept;", true},
		{"owning", "std::string empty_view() noexcept;", false},
		{"reference", "const std::string_view& empty_view() noexcept;", false},
		{"pointer", "const char* empty_view() noexcept;", false},
		{"throwing", "std::string_view empty_view();", false},
	})
}

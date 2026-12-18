package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendCPPImportStringTemplateSignature(t *testing.T) {
	cpp, err := generateCPPImport(t, `import cpp {CopyText} from "demo";function result():int64{return len(CopyText("abc"));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: cppImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	checkStringSignatures(t, cpp, []nativeStringSignature{
		{"exact", "template<class T> T copy_value(const T&) noexcept;", true},
		{"borrowed result", "template<class T> const T& copy_value(const T&) noexcept;", false},
		{"wrong argument", "template<class T> T copy_value(T) noexcept;", false},
		{"throwing", "template<class T> T copy_value(const T&);", false},
		{"constraint", "template<class T> requires(sizeof(T)==0) T copy_value(const T&) noexcept;", false},
	})
}

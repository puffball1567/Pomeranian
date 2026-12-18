package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeClassTemplatesPreflight(t *testing.T) {
	data, err := generateCPPImport(t, nativeClassTemplateSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeClassTemplateCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(n)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatal("class template transport", err)
	}
	if _, err := kir.EmitCPP(n); err != nil {
		t.Fatal(err)
	}
}

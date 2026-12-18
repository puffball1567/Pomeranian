package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendBorrowedOwnerCapturesPreflight(t *testing.T) {
	for i, source := range append([]string{borrowedOwnerCaptureSource(), borrowedOwnerCaptureScalar}, borrowedOwnerCaptureShapes()...) {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
			data, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			n, err := kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := kir.Encode(n)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable borrowed capture transport", err)
			}
			if _, err := kir.EmitCPP(n); err != nil {
				t.Fatal(err)
			}
		})
	}
}

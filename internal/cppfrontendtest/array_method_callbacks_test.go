package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendArrayMethodCallbacksTransport(t *testing.T) {
	for name, files := range map[string]map[string]string{"matrix": arrayMethodCallbackFiles(), "shapes": {"main.kirsrc": arrayMethodCallbackShapes}, "effects": {"main.kirsrc": arrayMethodCallbackEffects}} {
		t.Run(name, func(t *testing.T) {
			m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
			b, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			m, err = kir.Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := kir.Encode(m)
			if err != nil || !bytes.Equal(b, again) {
				t.Fatal("method callback transport", err)
			}
			if bytes.Contains(b, []byte("checked-value")) {
				t.Fatal("checking marker escaped")
			}
			if _, err = kir.EmitCPP(m); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestCPPFrontendArrayMethodCallbacks(t *testing.T) {
	checkArrayCallbackMatrix(t, arrayMethodCallbackFiles())
}

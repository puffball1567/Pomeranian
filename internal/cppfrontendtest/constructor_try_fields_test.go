package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendConstructorTryFields(t *testing.T) {
	m := classStaticSetterModule(t, constructorTryFieldSource(true), true)
	raw, _, err := kir.Encode(m)
	if err != nil || bytes.Contains(raw, []byte("constructor-try-leaf")) {
		t.Fatal("source initialization marker escaped", err)
	}
	checkClassStaticSetterMatrix(t, m, func(n, y uint64) []uint64 { v := handwrittenConstructorTryFields(n, y, true); return v[:] }, true)
}
func TestCPPFrontendConstructorTryFieldsStandalone(t *testing.T) {
	m := classStaticSetterModule(t, constructorTryFieldSource(false), false)
	checkClassStaticSetterMatrix(t, m, func(n, y uint64) []uint64 { v := handwrittenConstructorTryFields(n, y, false); return v[:] }, false)
}

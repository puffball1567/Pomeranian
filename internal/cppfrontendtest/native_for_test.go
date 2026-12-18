package cppfrontendtest

import (
	"bytes"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeForDifferential(t *testing.T) {
	checkDecisionConditionMatrix(t, "native_for", "clang++", "g++")
}

func TestCPPFrontendNativeForShape(t *testing.T) {
	const source = `function result():uint32 {
 let x:uint32 = 37
 let total:uint32 = 0
 for (let i:uint32 = 0; i < 32; i++) { total += x & 1; x >>= 1 }
 return total
 }`
	data, diagnostic, err := invoke(t, buildFrontend(t), source)
	if err != nil {
		t.Fatal(err, diagnostic)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	body := module.Functions[0].Body
	if len(body) != 4 || body[2].Op != "block" || len(body[2].Body) != 2 {
		t.Fatalf("expected one scoped initializer and loop: %s", data)
	}
	loop := body[2].Body[1]
	if loop.Op != "for" || loop.Condition == nil || loop.Condition.Operator != "<" || len(loop.Post) != 1 || loop.Post[0].Op != "assign" || len(loop.Body) != 2 || loop.LoopBodyStart != 0 {
		t.Fatalf("lost native for structure: %s", data)
	}
	code, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(code, []byte("for ([[maybe_unused]] std::uint32_t ")) || bytes.Contains(code, []byte("while (true)")) || bytes.Contains(code, []byte("bool l")) {
		t.Fatalf("unexpected generated loop: %s", code)
	}
}

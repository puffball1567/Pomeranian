package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendCLIArgumentBounds(t *testing.T) {
	binary := buildFrontend(t)
	const source = `function result():int64{return 42;}`
	for _, args := range [][]string{nil, {"--pointer-bits", "64"}, {"--data-model", "lp64"}, {"--pointer-bits", "64", "--data-model", "lp64"}, {"--library"}} {
		input := source
		if len(args) == 1 && args[0] == "--library" {
			input = `export c function Value():int64{return 42;}`
		}
		out, diagnostic, err := invoke(t, binary, input, args...)
		if err != nil || diagnostic != "" {
			t.Fatal(args, err, diagnostic)
		}
		if _, err := kir.Decode(out); err != nil {
			t.Fatal(args, err)
		}
	}
	for _, args := range [][]string{{"--source-file"}, {"--module-root"}, {"--cpp-prelude"}, {"--pointer-bits"}, {"--data-model"}, {"--unknown"}, {"--library", "--library"}, {"--pointer-bits", "64", "--pointer-bits", "64"}, {"--data-model", "lp64", "--data-model", "lp64"}} {
		out, diagnostic, err := invoke(t, binary, source, args...)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatal("invalid arguments accepted", args, err, diagnostic)
		}
	}
}

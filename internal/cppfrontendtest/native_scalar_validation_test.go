package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

const nativeScalarImports = `import cpp {Create32,Create64,Read32,Set32,Read64,Set64,Echo,I8} from "cells";`

var nativeScalarRejections = []struct {
	body           string
	frontendReject bool
}{
	{`let c=Create32(float64(1));return 0;`, true},
	{`let c=Create64(float32(1));return 0;`, true},
	{`let c=Create32(float32(1));Set32(c,float64(2));return 0;`, true},
	{`let c=Create64(float64(1));Set64(c,float32(2));return 0;`, true},
	// The frontend transports ownership metadata; KIR enforces these errors.
	{`const c=Create32(float32(1));Set32(c,float32(2));return 0;`, false},
	{`let c=Create64(float64(1));const moved=c;Read64(c);return 0;`, false},
	{`let c=Create32(float32(1));Set64(c,float64(2));return 0;`, true},
	{`const e=Echo();I8(e,int16(1));return 0;`, true},
	{`let c=Create32(float32(1));Set32(c,box(float32(2)));return 0;`, true},
}

func TestCPPFrontendNativeScalarsRejections(t *testing.T) {
	catalog := nativeScalarCatalog(t)
	for i, test := range nativeScalarRejections {
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "cpp"}, bytes.NewBufferString(nativeScalarImports+`function result():int64{`+test.body+`}`))
		if err == nil || len(b) != 0 {
			t.Fatal("invalid native scalar call accepted", i, err)
		}
	}
}

func TestCPPFrontendNativeScalarsCompilerMemory(t *testing.T) {
	catalog := nativeScalarCatalog(t)
	cases := []compilerMemoryCase{{nativeScalarSource, false}}
	for _, test := range nativeScalarRejections {
		cases = append(cases, compilerMemoryCase{nativeScalarImports + `function result():int64{` + test.body + `}`, test.frontendReject})
	}
	checkFrontendCompilerMemoryMode(t, cases, false, "--cpp-prelude", nativeControlPrelude(t, catalog))
}

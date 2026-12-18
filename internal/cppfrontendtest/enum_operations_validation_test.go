package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

var enumOperationsRejections = []struct {
	body           string
	frontendReject bool
}{
	{`let p=Create64(OneU8());return 0;`, true},
	{`let p=Create64(uint64(1));return 0;`, true},
	{`let p=Create64(OneU64());Set(p,OneI8());return 0;`, true},
	{`let p=Create64(OneU64());Exchange(p,uint64(1));return 0;`, true},
	{`const p=Create64(OneU64());Set(p,OneU64());return 0;`, false},
	{`let p=Create64(OneU64());const moved=Pass(p);Read(p);return 0;`, false},
	{`let p=Create64(OneU64());EchoU8(p,OtherOne());return 0;`, true},
	{`switch(OneU8()){case OtherOne():return 1;default:return 0;}`, true},
	{`switch(OneU8()){case uint8(1):return 1;default:return 0;}`, true},
	{`switch(OneU8()){case OneU8():return 1;}`, true},
	{`let p=Create64(OneU64());switch(Read(p)){case OneU64():{const moved=Pass(p);}break;default:break;}return int64(enumValue(Read(p)));`, false},
	{`let p=Create64(OneU64());SelectRef(p,OtherOne());return 0;`, true},
}

func TestCPPFrontendEnumOperationsRejections(t *testing.T) {
	catalog := enumOperationsCatalog(t)
	for i, tc := range enumOperationsRejections {
		source := enumOperationsSource() + `function Invalid():int64{` + tc.body + `}`
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "cpp"}, bytes.NewBufferString(source))
		if err == nil || len(b) != 0 {
			t.Fatal("invalid enum owner/switch source accepted", i, err)
		}
	}
}

func TestCPPFrontendEnumOperationsCompilerMemory(t *testing.T) {
	catalog := enumOperationsCatalog(t)
	cases := []compilerMemoryCase{{enumOperationsSource(), false}}
	for _, tc := range enumOperationsRejections {
		cases = append(cases, compilerMemoryCase{enumOperationsSource() + `function Invalid():int64{` + tc.body + `}`, tc.frontendReject})
	}
	checkFrontendCompilerMemoryMode(t, cases, false, "--cpp-prelude", nativeControlPrelude(t, catalog))
}

package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

const nativeEnumImports = `import cpp {OneU8,OtherOne,EchoU8} from "enums";type E=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;`

var nativeEnumRejections = []struct {
	body           string
	frontendReject bool
}{
	{`return OneU8()==OtherOne()?1:0;`, true},
	{`let a=OneU8();a=OtherOne();return 0;`, true},
	{`EchoU8(uint8(1));return 0;`, true},
	{`const bad=enumFromValue<E>(uint16(1));return 0;`, true},
	{`const bad=enumFromValue<uint8>(uint8(1));return 0;`, true},
	{`enumValue(uint8(1));return 0;`, true},
	{`const a=OneU8()+OneU8();return 0;`, true},
	{`const a=OneU8()&OneU8();return 0;`, true},
	{`const a=~OneU8();return 0;`, true},
	{`return int64(uint8(OneU8()));`, true},
	{`return OneU8()==uint8(1)?1:0;`, true},
	{`let a:E=uint8(1);return 0;`, true},
	{`switch(OneU8()){case OtherOne():return 1;default:return 0;}`, true},
	{`enumValue(OneU8(),OneU8());return 0;`, true},
}

func TestCPPFrontendNativeEnumsRejections(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	for i, test := range nativeEnumRejections {
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "cpp"}, bytes.NewBufferString(nativeEnumImports+`function result():int64{`+test.body+`}`))
		if err == nil || len(b) != 0 {
			t.Fatal("invalid native enum program accepted", i, err)
		}
	}
}
func TestCPPFrontendNativeEnumsCompilerMemory(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	cases := []compilerMemoryCase{{nativeEnumSource(), false}}
	cases = append(cases, compilerMemoryCase{nativeEnumLayoutSource, false})
	for _, test := range nativeEnumRejections {
		cases = append(cases, compilerMemoryCase{nativeEnumImports + `function result():int64{` + test.body + `}`, test.frontendReject})
	}
	checkFrontendCompilerMemoryMode(t, cases, false, "--cpp-prelude", nativeControlPrelude(t, catalog))
}

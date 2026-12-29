package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const fixedWidthSource = `function Evaluate(x:int64):int64 {
 let a:int8=-128;let b:uint8=255;let c:int16=-32768;let d:uint16=65535;
 let e:int32=-2147483648;let f:uint32=4294967295;
 let g:int64=-9223372036854775808;let h:uint64=18446744073709551615;
 a++;b++;c--;d--;e+=1;f+=1;g+=1;h+=1;
 return int64(a)+int64(b)+int64(c)+int64(d)+int64(e)+int64(f)+g+int64(h)+x;
}
function result():int64{return Evaluate(5);}`

type fixedInteger interface {
	~int8 | ~uint8 | ~int16 | ~uint16 | ~int32 | ~uint32 | ~int64 | ~uint64
}

func TestCPPFrontendFixedWidthDifferential(t *testing.T) {
	widths := []string{"int8", "uint8", "int16", "uint16", "int32", "uint32", "int64", "uint64"}
	var source strings.Builder
	source.WriteString(fixedWidthSource)
	var names []string
	for _, from := range widths {
		for _, to := range widths {
			name := fmt.Sprintf("Cast%d", len(names))
			names = append(names, name)
			fmt.Fprintf(&source, "function %s(x:int64):int64{return int64(%s(%s(x)));}\n", name, to, from)
		}
		name := fmt.Sprintf("Arithmetic%d", len(names))
		names = append(names, name)
		// Compound arithmetic follows C++: narrow operands compute in int and
		// convert back. Signed int32/int64 overflow is undefined, so their
		// input is reduced to keep the sequence in range.
		input := "x"
		if from == "int32" || from == "int64" {
			input = "x%100000000"
		}
		fmt.Fprintf(&source, `function %s(x:int64):int64{let v:%s=%s(%s);v+=3;v*=5;v-=7;v/=3;v%%=11;v^=5;v|=2;v&=31;v<<=2;v>>=1;v++;v--;return int64(-~(+v));}`, name, from, from, input)
	}
	values := []int64{-9223372036854775808, 9223372036854775807, -4294967297, -4294967296, -2147483649, -2147483648, -65537, -65536, -32769, -32768, -257, -256, -129, -128, 127, 128, 129, 255, 256, 257, 32767, 32768, 65535, 65536, 2147483647, 2147483648, 4294967295, 4294967296}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	checkIntegerMatrix(t, source.String(), "testdata/integer_operators/widths.cpp", names, values)
}

func TestCPPFrontendFixedWidthRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let x:int8=128;return 0;`, `let x:uint8=-1;return 0;`, `let x:int16=-32769;return 0;`,
		`let x:uint16=65536;return 0;`, `let x:int32=2147483648;return 0;`, `let x:uint32=4294967296;return 0;`,
		`let x:uint64=18446744073709551616;return 0;`, `return int64(true);`, `return int64(uint8());`,
		`return int64(int8(1,2));`, `let a=int8(1);let c:int16="1";return int64(c);`,
		`return "1";`, `let int32=1;return 0;`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid integer source accepted: %s: %v", body, err)
		}
	}
}

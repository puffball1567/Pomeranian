package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"testing"
)

const literalUpdatesSource = `function Evaluate(x:int64):int64 {
 let v:uint8=uint8(x);++v;
 let decrement:int16=int16(x);--decrement;
 const count=x&0b1111;
 for(let i:uint8=0;i<uint8(count);++i){if(i==2){continue;}v+=0o7;}
 let down:int8=3;while(down>0){--down;v^=uint8(down);}
 return int64(v)+int64(decrement)+0x1_000;
}
function result():int64{return Evaluate(5);}`

func literalUpdatesOracle(x int64) int64 {
	v := uint8(x)
	v++
	decrement := int16(x)
	decrement--
	count := x & 15
	for i := uint8(0); i < uint8(count); i++ {
		if i == 2 {
			continue
		}
		v += 7
	}
	down := int8(3)
	for down > 0 {
		down--
		v ^= uint8(down)
	}
	return int64(v) + int64(decrement) + 4096
}

func TestCPPFrontendLiteralUpdatesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, literalUpdatesSource, literalUpdatesOracle)
}

func TestCPPFrontendLiteralNormalization(t *testing.T) {
	frontend := buildFrontend(t)
	values := []uint64{0, 1, 7, 8, 15, 16, 127, 128, 255, 256, 32767, 32768, 65535, 65536, 2147483647, 2147483648, 4294967295, 4294967296, 9223372036854775807, 9223372036854775808, 18446744073709551615}
	cases := 0
	for _, value := range values {
		want := strconv.FormatUint(value, 10)
		spellings := []string{want, "000" + want}
		for _, base := range []struct {
			prefix string
			radix  int
		}{{"0x", 16}, {"0X", 16}, {"0b", 2}, {"0B", 2}, {"0o", 8}, {"0O", 8}, {"", 10}} {
			digits := strings.ToUpper(strconv.FormatUint(value, base.radix))
			var separated strings.Builder
			for i, c := range digits {
				if i > 0 {
					separated.WriteByte('_')
				}
				separated.WriteRune(c)
			}
			spellings = append(spellings, base.prefix+digits, base.prefix+separated.String())
		}
		for _, spelling := range spellings {
			cases++
			out, diagnostic, err := invoke(t, frontend, fmt.Sprintf("function result():uint64{return %s;}", spelling))
			if err != nil {
				t.Fatalf("%s: %v %s", spelling, err, diagnostic)
			}
			m, err := kir.Decode(out)
			if err != nil {
				t.Fatal(err)
			}
			expression := m.Functions[0].Body[0].Value
			if expression == nil || expression.Op != "constant" || expression.Type != kir.TypeU64 || expression.Value != want {
				t.Fatalf("%s: noncanonical literal %+v", spelling, expression)
			}
		}
	}
	t.Logf("%d literal spelling cases produce exact canonical uint64 KIR values", cases)
}

func TestCPPFrontendLiteralUpdateRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, literal := range []string{"0x", "0b", "0o", "0x_1", "0b_1", "0o_1", "1_", "1__2", "0xFF_", "0b102", "0o8", "0xGG", "12abc", "0x10000000000000000", "18_446_744_073_709_551_616", "1e3", "12n"} {
		out, diagnostic, err := invoke(t, frontend, "function result():uint64{return "+literal+";}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid literal accepted: %s: %v", literal, err)
		}
	}
	for _, body := range []string{
		`const x=1;++x;return x;`, `let x=true;--x;return 0;`, `++missing;return 0;`,
		`++x;let x=1;return x;`, `let x=1;return ++x;`, `let x=1;let y=--x;return y;`,
		`let x=1;++(x);return x;`, `let x=1;++++x;return x;`, `++1;return 0;`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid update accepted: %s: %v", body, err)
		}
	}
}

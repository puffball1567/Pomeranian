package cppfrontendtest

import (
	"fmt"
	"math/bits"
	"strings"
	"testing"
)

const bitShapeSource = `function Evaluate(x:int64):int64{
 const a=uint8(x);const b=uint16(x);const c=uint32(x);const d=uint64(x);
 const widths=[bitWidth(a),bitWidth(b),bitWidth(c),bitWidth(d)];
 const flags={a:hasSingleBit(a),b:hasSingleBit(b),c:hasSingleBit(c),d:hasSingleBit(d)};
 const ceil=(v:uint64):uint64=>bitCeil(v);
 bitFloor(a);
 return widths[0]+widths[1]+widths[2]+widths[3]+int64(bitFloor(a))+int64(bitFloor(b))+int64(bitFloor(c))+int64(bitFloor(d))+int64(bitCeil(uint8(a&127)))+int64(bitCeil(uint16(b&32767)))+int64(bitCeil(c&2147483647))+int64(ceil(d&9223372036854775807))+(flags.a?1:0)+(flags.b?1:0)+(flags.c?1:0)+(flags.d?1:0);
}function result():int64{return Evaluate(5);}`

func bitShapeOracle(v uint64) int64 {
	width := bits.Len64(v)
	var floor uint64
	if width > 0 {
		floor = uint64(1) << (width - 1)
	}
	single := int64(0)
	if v != 0 && v&(v-1) == 0 {
		single = 1
	}
	return int64(width) + int64(floor) + single
}
func bitCeilOracle(v uint64) uint64 {
	if v <= 1 {
		return 1
	}
	return uint64(1) << bits.Len64(v-1)
}

func TestCPPFrontendBitShapeDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, bitShapeSource, func(x int64) int64 {
		a, b, c, d := uint64(uint8(x)), uint64(uint16(x)), uint64(uint32(x)), uint64(x)
		return bitShapeOracle(a) + bitShapeOracle(b) + bitShapeOracle(c) + bitShapeOracle(d) + int64(bitCeilOracle(a&127)) + int64(bitCeilOracle(b&32767)) + int64(bitCeilOracle(c&2147483647)) + int64(bitCeilOracle(d&9223372036854775807))
	})
}

func TestCPPFrontendBitShapePowers(t *testing.T) {
	for _, width := range []int{8, 16, 32, 64} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			source := fmt.Sprintf(`function Evaluate(x:int64):int64{let total=x;for(let i=0;i<%d;i++){const p=uint%d(uint64(1)<<i);total+=int64(bitCeil(p))+int64(bitFloor(p))+bitWidth(p)+(hasSingleBit(p)?1:0)+int64(bitCeil(uint%d(p-1)));}return total+int64(bitCeil(uint%d(0)));}function result():int64{return Evaluate(5);}`, width, width, width, width)
			checkScalarLoopDifferential(t, source, func(x int64) int64 {
				total := x
				for i := 0; i < width; i++ {
					p := uint64(1) << i
					total += int64(p) + int64(p) + int64(i+1) + 1 + int64(bitCeilOracle(p-1))
				}
				return total + 1
			})
		})
	}
}

func TestCPPFrontendBitShapeRejections(t *testing.T) {
	for _, expr := range []string{`bitWidth(1)`, `bitFloor(true)`, `bitCeil(int8(-1))`, `hasSingleBit([1])`, `bitFloor()`, `bitCeil(uint8(1),uint8(2))`, `bitWidth({x:1})`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{const value=`+expr+`;return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid bit shape: %s", expr)
		}
	}
}

func TestCPPFrontendBitShapeSingleEvaluation(t *testing.T) {
	for _, op := range []string{"bitWidth", "bitFloor", "bitCeil", "hasSingleBit"} {
		out, d, e := invoke(t, buildFrontend(t), `function Value():uint8{return 7;}function result():int64{const value=`+op+`(Value());return 0;}`)
		if e != nil {
			t.Fatalf("%v %s", e, d)
		}
		if strings.Count(string(out), `"op":"call"`) != 1 {
			t.Fatal("argument duplicated")
		}
	}
}

func TestCPPFrontendBitShapeTraps(t *testing.T) {
	for _, width := range []int{8, 16, 32, 64} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			source := fmt.Sprintf(`function result():int64{return int64(bitCeil(uint%d(%d)));}`, width, (uint64(1)<<(width-1))+1)
			checkCPPFrontendTrap(t, source)
		})
	}
	checkCPPFrontendTrap(t, `function result():int64{bitCeil(uint8(255));return 0;}`)
}

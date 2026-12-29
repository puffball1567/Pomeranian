package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"math/bits"
	"strings"
	"testing"
)

const freestandingBitsSource = `function Evaluate(x:int64):int64{
 const a=uint8(x);const b=uint16(x);
 const transformed=rotateLeft(a,3)^rotateRight(a,1)^reverseBits(a)^reverseBytes(a);
 assert(popcount(a)<=8);
 return int64(transformed)+int64(reverseBytes(b))+popcount(a)+
  countLeadingZeros(a)+countTrailingZeros(a)+bitWidth(a)+
  int64(bitFloor(a))+int64(bitCeil(uint8(a&63)))+(hasSingleBit(a)?1:0);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendFreestandingBits(t *testing.T) {
	frontend := buildFrontend(t)
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: frontend, Emit: "cpp", Freestanding: true,
	}, strings.NewReader(freestandingBitsSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		a, b := uint8(x), uint16(x)
		transformed := bits.RotateLeft8(a, 3) ^ bits.RotateLeft8(a, -1) ^ bits.Reverse8(a) ^ a
		floor := uint8(0)
		if a != 0 {
			floor = 1 << (bits.Len8(a) - 1)
		}
		single := int64(0)
		if a != 0 && a&(a-1) == 0 {
			single = 1
		}
		return int64(transformed) + int64(bits.ReverseBytes16(b)) +
			int64(bits.OnesCount8(a)+bits.LeadingZeros8(a)+bits.TrailingZeros8(a)+bits.Len8(a)) +
			int64(floor) + int64(bitCeilOracle(uint64(a&63))) + single
	})
}

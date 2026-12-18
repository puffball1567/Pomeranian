package cppfrontendtest

import (
	"context"
	"encoding/binary"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const constantBytesComposition = `type Word=uint32;type Packet=[SIZE]uint8;
const SIZE:int64=len(TEXT);const TEXT:string="A\0\xffZ";
const HEADER:Packet=stringToBytes<SIZE>(TEXT);
const BIG:Word=fromBytesBE<Word>(HEADER);const LITTLE:Word=fromBytesLE<Word>(HEADER);
const ROUNDTRIP:string=stringFromBytes(toBytesBE(BIG));
const MATCH:boolean=ROUNDTRIP==TEXT;
const EMPTY:[0]uint8=stringToBytes<0>("");
const COUNT:uint8=fromBytesLE<uint8>(stringToBytes<1>("\x02"));
function Evaluate(x:int64):int64{
 staticAssert(MATCH);let copy=HEADER;copy[0]=uint8(x);
 const rows=repeat(x,fromBytesBE<uint16>(toBytesBE(uint16(COUNT))));
 const depth=flat([[[x]]],stringToBytes<1>("\x02")[0]);
 return int64(copy[0])+int64(BIG)+int64(LITTLE)+rows[1]+depth[0]+len(EMPTY);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendConstantBytesFreestanding(t *testing.T) {
	// Compile-time text comparisons disappear before the freestanding gate.
	source := constantBytesComposition
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 8}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		input := []byte{'A', 0, 255, 'Z'}
		copy := [4]byte{'A', 0, 255, 'Z'}
		copy[0] = byte(x)
		return int64(copy[0]) + int64(binary.BigEndian.Uint32(input)) + int64(binary.LittleEndian.Uint32(input)) + x + x
	})
}

func TestCPPFrontendConstantBytesCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{constantBytesComposition, false},
		{`const A:[1]uint8=stringToBytes<1>("ab");function result():int64{return 0;}`, true},
		{`const A:uint16=fromBytesLE<uint16>([uint8(1)]);function result():int64{return 0;}`, true},
		{`const A:string=stringFromBytes(B);const B:[1]uint8=stringToBytes<1>(A);function result():int64{return 0;}`, true},
	})
}

package cppfrontendtest

import (
	"encoding/binary"
	"strings"
	"testing"
)

const bitCastSource = `type Bytes=[8]uint8;
function Evaluate(x:int64):int64{
 let bytes=bitCast<Bytes>(x);const original=bytes;bytes[0]^=uint8(255);
 const changed=bitCast<int64>(bytes);const restored=bitCast<int64>(original);
 const small=bitCast<int8>(bitCast<[1]uint8>(int8(x)));
 const medium=bitCast<int16>(bitCast<[2]uint8>(int16(x)));
 const large=bitCast<int32>(bitCast<[4]uint8>(int32(x)));
 const signed=bitCast<int64>(bitCast<uint64>(x));
 return changed+restored+int64(small)+int64(medium)+int64(large)+signed;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendBitCastDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, bitCastSource, func(x int64) int64 {
		var bytes [8]byte
		binary.NativeEndian.PutUint64(bytes[:], uint64(x))
		bytes[0] ^= 255
		return int64(binary.NativeEndian.Uint64(bytes[:])) + x + int64(int8(x)) + int64(int16(x)) + int64(int32(x)) + x
	})
}

func TestCPPFrontendBitCastRejections(t *testing.T) {
	for _, value := range []string{`bitCast<int32>(int64(1))`, `bitCast<boolean>(uint8(1))`, `bitCast<uint16>(true)`, `bitCast<[3]uint8>(int32(1))`, `bitCast<int64>([int64(1),int64(2)])`, `bitCast<int64>({x:int64(1)})`, `bitCast<()=>int64>(int64(1))`, `bitCast<int64>()`, `bitCast<int64>(1,2)`, `bitCast<[0]uint8>(uint8(1))`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{const a=`+value+`;return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid bitCast: %s", value)
		}
	}
}

func TestCPPFrontendBitCastSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Value():int64{return 5;}function result():int64{return bitCast<int64>(bitCast<[8]uint8>(Value()));}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 1 {
		t.Fatalf("operand duplicated: %v %s", e, d)
	}
	checkCPPFrontendTrap(t, `function result():int64{return bitCast<int64>(bitCast<[8]uint8>(int64(1)/0));}`)
}

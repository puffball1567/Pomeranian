package cppfrontendtest

import (
	"encoding/binary"
	"strings"
	"testing"
)

const byteOrderSource = `function Evaluate(x:int64):int64{
 const le=toBytesLE(x);const be=toBytesBE(x);
 const flipped=fromBytesBE<int64>(le);
 const small=fromBytesLE<int8>(toBytesLE(int8(x)));
 const medium=fromBytesBE<int16>(toBytesBE(int16(x)));
 const large=fromBytesLE<int32>(toBytesLE(int32(x)));
 return fromBytesLE<int64>(le)+fromBytesBE<int64>(be)+flipped+int64(le[0])+int64(be[0])+int64(small)+int64(medium)+int64(large);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendByteOrderDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, byteOrderSource, func(x int64) int64 {
		var le, be [8]byte
		binary.LittleEndian.PutUint64(le[:], uint64(x))
		binary.BigEndian.PutUint64(be[:], uint64(x))
		return x + x + int64(binary.BigEndian.Uint64(le[:])) + int64(le[0]) + int64(be[0]) + int64(int8(x)) + int64(int16(x)) + int64(int32(x))
	})
}

func TestCPPFrontendByteOrderRejections(t *testing.T) {
	for _, value := range []string{`toBytesLE(true)`, `toBytesBE([uint8(1)])`, `toBytesLE()`, `toBytesBE(1,2)`, `fromBytesLE<int64>([uint8(1)])`, `fromBytesBE<boolean>([uint8(1)])`, `fromBytesLE<[1]uint8>([uint8(1)])`, `fromBytesLE<uint8>([int8(1)])`, `fromBytesBE<int64>(1)`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{const a=`+value+`;return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid byte conversion: %s", value)
		}
	}
}

func TestCPPFrontendByteOrderSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Value():int64{return 5;}function result():int64{return fromBytesLE<int64>(toBytesLE(Value()));}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 1 {
		t.Fatalf("repeated operand: %v %s", e, d)
	}
	checkCPPFrontendTrap(t, `function result():int64{return fromBytesBE<int64>(toBytesBE(int64(1)/0));}`)
}

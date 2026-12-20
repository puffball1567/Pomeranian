package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendConstantBytesRejections(t *testing.T) {
	for _, source := range []string{
		`const A:[1]uint8=stringToBytes<1>("");`, `const A:[1]uint8=stringToBytes<1>("ab");`,
		`const A:[1]uint8=stringToBytes<1>("日");`, `const A:[0]uint8=stringToBytes<0>("\0");`,
		`const A:[1]uint8=stringToBytes<1>(1);`, `const A:string=stringFromBytes([int8(1)]);`,
		`const A:uint16=fromBytesBE<uint16>([uint8(1)]);`, `const A:int8=fromBytesLE<int8>([true]);`,
		`const A:[1]uint8=toBytesLE(true);`, `const A:[2]uint8=toBytesBE(uint8(1));`,
		`const A:uint8=fromBytesLE<boolean>([uint8(1)]);`,
		`const A:[1]uint8=stringToBytes<1>(F());function F():string{return "a";}`,
		`const A:[1]uint8=toBytesLE(uint8(1));function toBytesLE(x:uint8):[1]uint8{return [x];}`,
		`const A:string=stringFromBytes([uint8(1)]);function stringFromBytes(x:[1]uint8):string{return "a";}`,
		`const A:string=stringFromBytes(B);const B:[1]uint8=stringToBytes<1>(A);`,
		`const A:[1]uint8=false?stringToBytes<1>(MISSING):[1];`,
		`const A:uint64=bitCast<uint64>(int32(-1));`,
		`function F():uint8{return 1;}function Bad():void{repeat(1,fromBytesLE<uint8>([true?uint8(1):F()]));}`,
		`function F():string{return "a";}function Bad():void{repeat(1,len(stringToBytes<1>(true?"a":F())));}`,
	} {
		out, d, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid byte constant accepted: %s", source)
		}
	}
	for _, source := range []string{
		`const A:uint64_t=bitCast<uint64_t>(int64_t(-1));`,
		`const A:[1]uint8=false?stringToBytes<1>("ab"):[1];`,
		`const A:[0]uint8=stringToBytes<0>("");const S:string=stringFromBytes(A);`,
		`type Bytes=[SIZE]uint8;const A:Bytes=stringToBytes<SIZE>(TEXT);const SIZE:int64=len(TEXT);const TEXT:string="abc";`,
	} {
		if _, d, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`); err != nil {
			t.Fatalf("valid byte constant rejected: %v %s", err, d)
		}
	}
}

func TestCPPFrontendConstantBytesCapacity(t *testing.T) {
	const prefix = `const A:[4096]uint8=repeat(uint8(255),4096);const S:string=stringFromBytes(A);const B:[4096]uint8=stringToBytes<4096>(S);`
	data, d, err := invoke(t, buildFrontend(t), prefix+`function Text():string{return S;}function result():int64{return 0;}`)
	if err != nil {
		t.Fatalf("capacity: %v %s", err, d)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Functions[0].Body[0].Value; got.Op != "string-literal" || got.Value != strings.Repeat("ff", 4096) {
		t.Fatal("byte capacity changed")
	}
	for _, source := range []string{
		`const A:[4097]uint8=stringToBytes<4097>("` + strings.Repeat("x", 4097) + `");`,
		`const A:[4096]uint8=stringToBytes<4096>("` + strings.Repeat("x", 4097) + `");`,
		`const H:string="` + strings.Repeat("x", 32768) + `";const A:[0]uint8=stringToBytes<0>(H+H+"x");`,
	} {
		out, d, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatal("byte conversion bypassed capacity")
		}
	}
}

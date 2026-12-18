package cppfrontendtest

import (
	"context"
	"encoding/binary"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
	"unsafe"
)

const freestandingLayoutSource = `type Packet={tag:uint8,value:int64};
function Evaluate(x:int64):int64{
 staticAssert(sizeOf<int64>()==8);
 staticAssert(offsetOf<Packet>(value)>=sizeOf<uint8>());
 const le=toBytesLE(x);const be=toBytesBE(x);
 let native=bitCast<[8]uint8>(x);native[0]^=uint8(1);
 return sizeOf<Packet>()+alignOf<Packet>()+offsetOf<Packet>(value)+
  fromBytesLE<int64>(le)+fromBytesBE<int64>(be)+bitCast<int64>(native)+
  int64(le[0])+int64(be[7]);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendFreestandingLayoutAndBytes(t *testing.T) {
	frontend := buildFrontend(t)
	for _, limits := range []struct {
		arrays, records uint64
	}{
		{0, 2}, {7, 2}, {8, 0}, {8, 1},
	} {
		options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true,
			FreestandingMaxArrayElements: limits.arrays, FreestandingMaxRecordFields: limits.records}
		if output, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingLayoutSource)); err == nil || len(output) != 0 {
			t.Fatalf("layout and byte operations accepted with limits %+v: %v", limits, err)
		}
	}
	options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true,
		FreestandingMaxArrayElements: 8, FreestandingMaxRecordFields: 2}
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingLayoutSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		type packet struct {
			tag   uint8
			value int64
		}
		var le, be, native [8]byte
		binary.LittleEndian.PutUint64(le[:], uint64(x))
		binary.BigEndian.PutUint64(be[:], uint64(x))
		binary.NativeEndian.PutUint64(native[:], uint64(x))
		native[0] ^= 1
		layout := int64(unsafe.Sizeof(packet{}) + unsafe.Alignof(packet{}) + unsafe.Offsetof(packet{}.value))
		return layout + int64(binary.LittleEndian.Uint64(le[:])) +
			int64(binary.BigEndian.Uint64(be[:])) + int64(binary.NativeEndian.Uint64(native[:])) +
			int64(le[0]) + int64(be[7])
	})
}

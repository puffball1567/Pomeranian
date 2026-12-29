package cppfrontendtest

import (
	"testing"
	"unsafe"
)

const layoutOffsetsSource = `type Inner={value:int64,a:uint8};
type Packet={tail:[3]uint16,body:Inner,a:uint8};
function offsetOf(x:int64):int64{return x+1;}
function Evaluate(x:int64):int64{
 const a=offsetOf<Packet>(a);const body=offsetOf<Packet>(body);
 const nested=offsetOf<Packet>(body.value);const tail=offsetOf<Packet>(tail);
 const own=offsetOf<Inner>(value);
 const second=offsetOf<Packet>(tail[1]);
 const valid=second==tail+sizeOf<uint16>() && nested==body+own && tail<sizeOf<Packet>() && body%alignOf<Inner>()==0;
 return offsetOf(x)+a+body+nested+tail+own+(valid?1:0);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendLayoutOffsetsDifferential(t *testing.T) {
	type inner struct {
		a     uint8
		value int64
	}
	type packet struct {
		a    uint8
		body inner
		tail [3]uint16
	}
	var p packet
	var i inner
	total := int64(unsafe.Offsetof(p.a)+unsafe.Offsetof(p.body)+(unsafe.Offsetof(p.body)+unsafe.Offsetof(i.value))+unsafe.Offsetof(p.tail)+unsafe.Offsetof(i.value)) + 2
	checkScalarLoopDifferential(t, layoutOffsetsSource, func(x int64) int64 { return x + total })
}

func TestCPPFrontendLayoutOffsetsRejections(t *testing.T) {
	for _, query := range []string{`offsetOf<int64>(x)`, `offsetOf<{}>(missing)`, `offsetOf<{a:int64}>(missing)`, `offsetOf<{a:int64}>(a.x)`, `offsetOf<{a:[2]int64}>(a[2])`, `offsetOf<{a:int64}>()`, `offsetOf<{a:int64}>(a,a)`, `offsetOf<{a:int64}>(a+1)`, `offsetOf<{cb:()=>int64}>(cb)`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{return `+query+`;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid field path: %s", query)
		}
	}
}

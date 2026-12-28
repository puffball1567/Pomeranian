package cppfrontendtest

import (
	"encoding/binary"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"strings"
	"testing"
	"unsafe"
)

const floatingBitsSource = `
type Real=float64;type Byte8=[8]uint8;type Byte4=[4]uint8;
type Packet={a:float32;b:float64;c:[2]float32};type Root={a:uint8;b:Packet;c:float32};
type View64={be:uint64;carried:uint64;direct:uint64;le:uint64;native:uint64;signed:uint64};
type View32={be:uint32;carried:uint32;direct:uint32;le:uint32;native:uint32;signed:uint32};
function Copy64(x:Real):Real{return x;}
function Copy32(x:float32):float32{return x;}
function Inspect64(bits:uint64):View64 {
 const value=bitCast<Real>(bits);const bytes=bitCast<Byte8>(value);
 const le=toBytesLE(bitCast<uint64>(value));const be=toBytesBE(bitCast<uint64>(value));
 const record={value:Copy64(value)};const array:[2]float64=[value,record.value];
 return {be:bitCast<uint64>(bitCast<Real>(fromBytesBE<uint64>(be))),
 carried:bitCast<uint64>(array[1]),direct:bitCast<uint64>(bitCast<Real>(value)),
 le:bitCast<uint64>(bitCast<Real>(fromBytesLE<uint64>(le))),
 native:bitCast<uint64>(bitCast<Real>(bytes)),signed:bitCast<uint64>(bitCast<Real>(bitCast<int64>(value)))};
}
function Inspect32(bits:uint32):View32 {
 const value=bitCast<float32>(bits);const bytes=bitCast<Byte4>(value);
 const le=toBytesLE(bitCast<uint32>(value));const be=toBytesBE(bitCast<uint32>(value));
 const record={value:Copy32(value)};const array:[2]float32=[value,record.value];
 return {be:bitCast<uint32>(bitCast<float32>(fromBytesBE<uint32>(be))),
 carried:bitCast<uint32>(array[1]),direct:bitCast<uint32>(bitCast<float32>(value)),
 le:bitCast<uint32>(bitCast<float32>(fromBytesLE<uint32>(le))),
 native:bitCast<uint32>(bitCast<float32>(bytes)),signed:bitCast<uint32>(bitCast<float32>(bitCast<int32>(value)))};
}
function Byte64(bits:uint64,index:int64):uint8 {return bitCast<Byte8>(bitCast<Real>(bits))[index];}
function Byte32(bits:uint32,index:int64):uint8 {return bitCast<Byte4>(bitCast<float32>(bits))[index];}
function Next(count:Box<int64>):float64{const old=boxRead(count);boxWrite(count,old+1);return 1.0;}
function Once():int64{let count:Box<int64>=box(0);const bits=bitCast<uint64>(Next(count));const calls=boxRead(count);return calls+(bits==uint64(4607182418800017408)?10:0);}
function Layout():int64 {
 staticAssert(sizeOf<float32>()==4 && sizeOf<Real>()==8);
 return sizeOf<float32>()+alignOf<float32>()+sizeOf<Real>()+alignOf<Real>()
  +sizeOf<[3]float32>()+alignOf<[3]float32>()+sizeOf<Packet>()+alignOf<Packet>()
  +sizeOf<Root>()+alignOf<Root>()+offsetOf<Root>(b.b)+offsetOf<Root>(c);
}
function result():int64{return Layout();}`

func handwrittenFloatingLayout() int64 {
	type packet struct {
		a float32
		b float64
		c [2]float32
	}
	type root struct {
		a uint8
		b packet
		c float32
	}
	var p packet
	var r root
	return int64(unsafe.Sizeof(float32(0)) + unsafe.Alignof(float32(0)) + unsafe.Sizeof(float64(0)) + unsafe.Alignof(float64(0)) + unsafe.Sizeof([3]float32{}) + unsafe.Alignof([3]float32{}) + unsafe.Sizeof(p) + unsafe.Alignof(p) + unsafe.Sizeof(r) + unsafe.Alignof(r) + unsafe.Offsetof(r.b) + unsafe.Offsetof(p.b) + unsafe.Offsetof(r.c))
}

func handwrittenFloatingBits(wide uint64, narrow uint32, index int) string {
	x, y := math.Float64frombits(wide), math.Float32frombits(narrow)
	var native64, le64, be64 [8]byte
	var native32, le32, be32 [4]byte
	binary.NativeEndian.PutUint64(native64[:], math.Float64bits(x))
	binary.NativeEndian.PutUint32(native32[:], math.Float32bits(y))
	binary.LittleEndian.PutUint64(le64[:], math.Float64bits(x))
	binary.BigEndian.PutUint64(be64[:], math.Float64bits(x))
	binary.LittleEndian.PutUint32(le32[:], math.Float32bits(y))
	binary.BigEndian.PutUint32(be32[:], math.Float32bits(y))
	copy64, copy32 := func(v float64) float64 { return v }, func(v float32) float32 { return v }
	// Keep the six paths independent of compiler output: BE, value copy,
	// identity, LE, native bytes, and a signed bit-pattern round trip.
	a := [6]uint64{math.Float64bits(math.Float64frombits(binary.BigEndian.Uint64(be64[:]))), math.Float64bits(copy64(x)), math.Float64bits(x), math.Float64bits(math.Float64frombits(binary.LittleEndian.Uint64(le64[:]))), math.Float64bits(math.Float64frombits(binary.NativeEndian.Uint64(native64[:]))), uint64(int64(math.Float64bits(x)))}
	b := [6]uint32{math.Float32bits(math.Float32frombits(binary.BigEndian.Uint32(be32[:]))), math.Float32bits(copy32(y)), math.Float32bits(y), math.Float32bits(math.Float32frombits(binary.LittleEndian.Uint32(le32[:]))), math.Float32bits(math.Float32frombits(binary.NativeEndian.Uint32(native32[:]))), uint32(int32(math.Float32bits(y)))}
	var out strings.Builder
	for _, v := range a {
		fmt.Fprint(&out, v, " ")
	}
	for _, v := range b {
		fmt.Fprint(&out, v, " ")
	}
	fmt.Fprintln(&out, native64[index], native32[index%4], 11, handwrittenFloatingLayout())
	return out.String()
}

func TestCPPFrontendFloatingBitsDifferential(t *testing.T) {
	m := floatingClassificationModule(t, floatingBitsSource)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	h := fmt.Sprintf(`
#include <iostream>
int main(){std::uint64_t a;std::uint32_t b;std::int64_t i;while(std::cin>>a>>b>>i){auto x=%s(a);auto y=%s(b);
`, symbols["Inspect64"], symbols["Inspect32"])
	for _, prefix := range []string{"x", "y"} {
		for i := 0; i < 6; i++ {
			h += fmt.Sprintf("std::cout<<%s.F%d<<' ';", prefix, i)
		}
	}
	h += fmt.Sprintf("std::cout<<static_cast<unsigned>(%s(a,i))<<' '<<static_cast<unsigned>(%s(b,i%%4))<<' '<<%s()<<' '<<%s()<<'\\n';}}\n", symbols["Byte64"], symbols["Byte32"], symbols["Once"], symbols["Layout"])
	cpp = append(cpp, []byte(h)...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	values := floatingClassificationInputs()
	for i, v := range values {
		fmt.Fprintln(&input, v.wide, v.narrow, i%8)
		want.WriteString(handwrittenFloatingBits(v.wide, v.narrow, i%8))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d independent Go rows per active mode; exact NaN payloads, six paths per width, native bytes, explicit LE/BE transport, once-only effects and native floating layouts", len(values))
}

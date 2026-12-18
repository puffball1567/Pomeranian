package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendFloatingBitsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{floatingBitsSource, false}}
	for _, expression := range []string{
		`bitCast<float64>(uint32(1))`, `bitCast<float32>(float64(1.0))`,
		`bitCast<boolean>(float32(1.0))`, `bitCast<[3]uint8>(float32(1.0))`,
		`bitCast<float64>("bytes")`, `bitCast<{a:float32}>(float32(1.0))`,
		`toBytesLE(float32(1.0))`, `fromBytesLE<float32>([uint8(0),uint8(0),uint8(0),uint8(0)])`,
		`sizeOf<()=>float64>()`, `offsetOf<{value:float64}>(missing)`,
	} {
		cases = append(cases, compilerMemoryCase{`function result():int64{const value=` + expression + `;return 0;}`, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}

func TestCPPFrontendFloatingBitsRejectsUnrelatedShapes(t *testing.T) {
	for _, source := range []string{
		`function result():int64{const x=bitCast<float32>(uint32(1));return fromBytesLE<float32>(bitCast<[4]uint8>(x));}`,
		`function result():int64{const x=bitCast<float64>(uint64(1));const y=bitCast<complex128>(x);return 0;}`,
		`function result():int64{return sizeOf<{callback:()=>float64}>();}`,
	} {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("unsupported native representation emitted an artifact", err)
		}
	}
}

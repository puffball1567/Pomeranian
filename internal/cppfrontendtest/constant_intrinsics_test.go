package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendConstantIntrinsicsDifferential(t *testing.T) {
	source, cases := constantIntrinsicProgram()
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true}
	encoded, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if len(module.Functions) != 2 {
		t.Fatal("constant intrinsics created runtime functions")
	}
	for _, test := range module.Functions[0].Body[0].Cases {
		if test.Default {
			continue
		}
		value := test.Body[0].Value
		if value.Op == "convert" {
			value = &value.Arguments[0]
		}
		if value.Op == "select" {
			value = &value.Arguments[0]
		}
		if value.Op != "constant" {
			t.Fatalf("intrinsic was not folded: %+v", value)
		}
	}
	options.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	values := []int64{-9223372036854775808, -1, 9223372036854775807, int64(len(cases))}
	for i := range cases {
		values = append(values, int64(i))
	}
	checkFreestandingInputs(t, cpp, "source_fn_0", func(index int64) int64 {
		if index < 0 || index >= int64(len(cases)) {
			return 123
		}
		return cases[index].want
	}, values)
	t.Logf("%d independently checked constant intrinsic expressions", len(cases))
}

func TestCPPFrontendConstantIntrinsicRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, expression := range []string{
		`bitCeil(uint8(129))`, `bitCeil(uint16(32769))`, `bitCeil(uint32(2147483649))`, `bitCeil(uint64(9223372036854775809))`,
		`popcount(int8(-1))`, `countLeadingZeros()`, `countTrailingZeros(uint8(1),uint8(2))`,
		`bitWidth(1)`, `bitFloor(true)`, `bitCeil()`, `hasSingleBit(int64(1))`,
		`reverseBits(1)`, `reverseBytes(uint8(1),uint8(2))`, `rotateLeft(uint8(1))`, `rotateRight(uint8(1),true)`,
		`min()`, `max(true,false)`, `min(uint8(1),uint16(2))`,
		`max(1,1/0)`, `min(1,1/0)`, `saturatingMul(0,1/0)`, `rotateLeft(uint8(1),1/0)`,
		`false?bitCeil(uint8(255)):max(1,true)`,
		`saturatingAdd(uint8(1),uint16(2))`, `saturatingSub(true,false)`, `saturatingMul(1)`,
		`min(MISSING,1)`, `max(1,F())`,
	} {
		source := `const VALUE:int64=int64(` + expression + `);function F():int64{return 1;}function result():int64{return 0;}`
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid constant intrinsic accepted: %s (%v %s)", expression, err, diagnostic)
		}
	}
	for _, source := range []string{
		`const VALUE:int64=max(1,VALUE);`,
		`const VALUE:int64=min(1,2);function min(a:int64,b:int64):int64{return a+b;}`,
		`const VALUE:uint8=bitCeil(uint8(2));type A=[VALUE]int64;function bitCeil(a:uint8):uint8{return 7;}`,
		`const VALUE:int64=1;const popcount:int64=2;const X:int64=popcount(uint8(1));`,
	} {
		out, diagnostic, err := invoke(t, frontend, source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid constant dependency accepted: %s (%v %s)", source, err, diagnostic)
		}
	}
}

func TestCPPFrontendConstantIntrinsicExtents(t *testing.T) {
	source := strings.NewReplacer(
		"WIDTH:Count=BASE+1", "WIDTH:Count=min(Count(BASE+1),Count(3))",
		"ROWS:uint8=true?2:0", "ROWS:uint8=bitCeil(uint8(2))",
		"ZERO:int64=DELTA-3", "ZERO:int64=saturatingSub(DELTA,int64(3))",
		"DELTA:int64=3", "DELTA:int64=max(1,3)",
		"return Evaluate(5);", "staticAssert(WIDTH==uint16(3));return Evaluate(5);").Replace(constantExtentsSource)
	checkConstantExtentsDifferential(t, source)
}

func TestCPPFrontendConstantIntrinsicLibrary(t *testing.T) {
	source := strings.NewReplacer("[3]int64", "[SIZE]int64", "[3]uint8", "[SIZE]uint8", "<3>", "<SIZE>").Replace(arrayLibrarySource)
	source += `const SIZE:int64=min(MAXIMUM,bitWidth(uint8(7)));const MAXIMUM:int64=saturatingAdd(2,2);`
	checkArrayLibraryDifferential(t, source)
}

func TestCPPFrontendConstantIntrinsicsCompilerMemory(t *testing.T) {
	source, _ := constantIntrinsicProgram()
	checkFrontendCompilerMemory(t, source)
}

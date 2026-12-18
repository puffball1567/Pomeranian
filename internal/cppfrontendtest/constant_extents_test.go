package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const constantExtentsSource = `
type Buffer=Later;type Later=int64[WIDTH];
type Count=Scalar;type Scalar=uint16;
type Packet={data:Buffer,tag:int64};
type Transform=(data:int64[WIDTH])=>Buffer;
function Evaluate(x:int64):int64 {
 let data:Buffer=[x,x+1,x+2];const original=data;
 data=Change(data);
 let packet:Packet={data:data,tag:x};
 let grid:Buffer[ROWS]=[packet.data,original];
 for(let i=0;i<int64(WIDTH);i++){grid[0][i]+=i;}
 { const WIDTH=7;
 let local:int64[WIDTH]=[1,2,3];
 const empty:int64[ZERO]=[];
 return grid[0][0]+grid[0][1]+grid[1][2]+packet.tag+len(local)+WIDTH+len(empty);
 }
}
function Change(data:int64[WIDTH],delta:int64=DELTA):int64[WIDTH] {
 data[0]+=delta;return data;
}
const WIDTH:Count=BASE+1;
const ROWS:uint8=true?2:0;
const ZERO:int64=DELTA-3;
const DELTA:int64=3;
const BASE:Count=2;
function result():int64{return Evaluate(5);}
`

func TestCPPFrontendConstantExtentsDifferential(t *testing.T) {
	checkConstantExtentsDifferential(t, constantExtentsSource)
}

func checkConstantExtentsDifferential(t *testing.T, source string) {
	t.Helper()
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", Freestanding: true,
		FreestandingMaxArrayElements: 16, FreestandingMaxRecordFields: 16}
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		type buffer = [3]int64
		data := buffer{x, x + 1, x + 2}
		original := data
		change := func(a buffer, delta int64) buffer { a[0] += delta; return a }
		data = change(data, 3)
		packet := struct {
			data buffer
			tag  int64
		}{data, x}
		grid := [2]buffer{packet.data, original}
		for i := int64(0); i < 3; i++ {
			grid[0][i] += i
		}
		local := buffer{1, 2, 3}
		return grid[0][0] + grid[0][1] + grid[1][2] + packet.tag + int64(len(local)) + 7
	})
}

func TestCPPFrontendConstantExtentResolution(t *testing.T) {
	frontend := buildFrontend(t)
	chain := "type End=uint16;const SIZE:Count0=1;"
	for i := 0; i < 1024; i++ {
		target := "End"
		if i != 1023 {
			target = fmt.Sprintf("Count%d", i+1)
		}
		chain += fmt.Sprintf("type Count%d=%s;", i, target)
	}
	for _, source := range []string{
		chain + `type A=int64[SIZE];function result():int64{const a:A=[42];return a[0];}`,
		`type A=uint8[MAX];const MAX:uint64=4096;function Use(a:A):int64{return len(a);}function result():int64{return 0;}`,
		`type A=int64[WIDTH][WIDTH];const WIDTH:int64=64;function Use(a:A):int64{return len(a);}function result():int64{return 0;}`,
		`const SIZE:uint8=uint8(255)+uint8(2);function result():int64{const a:int64[SIZE]=[42];return a[0];}`,
		`type F=(a:int64[SIZE])=>int64[SIZE];const SIZE:int64=1;function Copy(a:int64[SIZE]):int64[SIZE]{return a;}function result():int64{const f:F=Copy;return f([42])[0];}`,
		`const SIZE:int64=3;function result():int64{const a=stringToBytes<SIZE>("abc");return int64(a[2]);}`,
	} {
		encoded, diagnostic, err := invoke(t, frontend, source)
		if err != nil {
			t.Fatalf("constant extent resolution: %v %s", err, diagnostic)
		}
		if _, err := kir.Decode(encoded); err != nil {
			t.Fatal(err)
		}
	}
	encoded, diagnostic, err := invokeLibrary(t, frontend, `export function Copy(a:int64[SIZE]):int64[SIZE]{return a;}const SIZE:int64=BASE+1;const BASE:int64=2;`)
	if err != nil {
		t.Fatalf("library extent: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(module, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(artifact.Header), "::std::array<::std::int64_t, 3>") {
		t.Fatalf("extent missing from public header: %s", artifact.Header)
	}
}

func TestCPPFrontendConstantExtentRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`const N:int64=-1;type A=int64[N];`,
		`const N:boolean=true;type A=int64[N];`,
		`const N:uint64=18446744073709551615;type A=int64[N];`,
		`const N:int64=4097;type A=int64[N];`,
		`const N:int64=65;type A=int64[N][N];`,
		`type A=int64[MISSING];`,
		`function Use(N:int64):int64{let a:int64[N]=[1];return a[0];}`,
		`function Use():int64{const N=1;let a:int64[N]=[1];return a[0];}`,
		`const N:Count=1;type Count=A;type A=int64[N];`,
		`const N:Count=1;type Count=Other;type Other=Count;`,
		`const N:int64=M;const M:int64=N;type A=int64[N];`,
		`const N:int64=1;const N:int64=2;type A=int64[N];`,
		`const N:int64=1;type A=int64[N];function Use():A{return [1,2];}`,
		`const N:int64=-1;function Use():int64{const a=stringToBytes<N>("a");return 0;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid extent accepted: %s (%v %s)", source, err, diagnostic)
		}
	}
}

func TestCPPFrontendConstantExtentsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemory(t, constantExtentsSource)
}

func TestCPPFrontendConstantExtentsLibrary(t *testing.T) {
	source := strings.NewReplacer(
		"int64[3]", "int64[TRIPLE]", "uint8[2][2]", "uint8[PAIR][PAIR]",
		"boolean[2]", "boolean[PAIR]", "int64[0]", "int64[EMPTY]",
		"uint8[3]", "uint8[TRIPLE]", "<3>", "<TRIPLE>").Replace(arrayLibrarySource)
	source += `const TRIPLE:int64=PAIR+1;const PAIR:int64=2;const EMPTY:uint8=0;`
	checkArrayLibraryDifferential(t, source)
}

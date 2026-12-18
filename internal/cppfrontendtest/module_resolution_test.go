package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const moduleResolutionSource = `
type Packet={name:string;data:Row;ready:boolean};
type Row=Later;type Later=int64[WIDTH];
type Count=LaterCount;type LaterCount=uint16;
const ROW:Row=[3,-7,9];
const WIDTH:Count=Count(BASE+1);
const BASE:Count=2;
const DEFAULT:Packet={data:ROW,name:"\0\xff",ready:true};
const COPIES:Packet[HEIGHT]=repeat(DEFAULT,2);
const HEIGHT:int64=len(ROW)-1;
const TEXT:string=COPIES[1].name;
const TOTAL:int64=len(COPIES)*int64(WIDTH);
type Bytes=uint8[TOTAL];
function Default(p:Packet=DEFAULT):Packet{p.data[0]+=1;return p;}
function Evaluate(x:int64):string{
 let table=COPIES;table[0].data[1]+=x;table[1].name+=formatInteger(x);
 const saved=COPIES;
 const bytes:Bytes=[1,2,3,4,5,6];
 const read=(i:int64):int64=>ROW[i];
 {const WIDTH=9;const local:int64[WIDTH]=[4,5,6];return §${table[0].data[1]}|${table[1].name}|${saved[0].data[1]}|${TEXT}|${Default().data[0]}|${read(2)}|${bytes[5]}|${len(local)}|${WIDTH}§;}
}function result():int64{return len(Evaluate(0));}`

func TestCPPFrontendModuleResolutionDifferential(t *testing.T) {
	checkTemplateOutput(t, templateSource(moduleResolutionSource), func(x int64) string {
		type packet struct {
			name  string
			data  [3]int64
			ready bool
		}
		base := packet{"\x00\xff", [3]int64{3, -7, 9}, true}
		table := [2]packet{base, base}
		saved := table
		table[0].data[1] += x
		table[1].name += fmt.Sprint(x)
		defaultValue := base
		defaultValue.data[0]++
		bytes := [6]uint8{1, 2, 3, 4, 5, 6}
		local := [3]int64{4, 5, 6}
		return fmt.Sprintf("%d|%s|%d|%s|%d|%d|%d|%d|9", table[0].data[1], table[1].name, saved[0].data[1], saved[1].name, defaultValue.data[0], base.data[2], bytes[5], len(local))
	}, false)
}

func TestCPPFrontendModuleResolutionFreestanding(t *testing.T) {
	const source = `type Row=int64[WIDTH];type Table=Row[HEIGHT];
const TABLE:Table=[ROW,ROW];const ROW:Row=[3,-7,9];
const WIDTH:uint8=uint8(len(SEED));const HEIGHT:int64=len(ROW)-1;
const SEED:boolean[3]=[true,false,true];const CHECK:boolean=SEED[0];
function Evaluate(x:int64):int64{staticAssert(CHECK);let table=TABLE;table[0][1]+=x;let sum:int64=0;for(const row of table){for(const n of row){sum+=n;}}return sum;}
function result():int64{return Evaluate(5);}`
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 16}
	data, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Functions) != 2 || m.Memory == kir.MemoryHosted {
		t.Fatal("declarations introduced runtime functions or hosted memory")
	}
	opts.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		row := [3]int64{3, -7, 9}
		table := [2][3]int64{row, row}
		table[0][1] += x
		var sum int64
		for _, r := range table {
			for _, n := range r {
				sum += n
			}
		}
		return sum
	})
}

func TestCPPFrontendModuleResolutionDeclarationOrder(t *testing.T) {
	declarations := []string{`type Row=int64[SIZE];`, `const TABLE:Row=[4,7];`, `const SIZE:Count=Count(len(SEED));`, `type Count=uint8;`, `const SEED:boolean[2]=[true,false];`, `const VALUE:int64=TABLE[1];`}
	var visit func(int)
	count := 0
	visit = func(index int) {
		if index < len(declarations) {
			for i := index; i < len(declarations); i++ {
				declarations[index], declarations[i] = declarations[i], declarations[index]
				visit(index + 1)
				declarations[index], declarations[i] = declarations[i], declarations[index]
			}
			return
		}
		data, d, err := invoke(t, buildFrontend(t), strings.Join(declarations, "")+`function result():int64{return VALUE;}`)
		if err != nil {
			t.Fatalf("order %d: %v %s", count, err, d)
		}
		m, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Functions) != 1 || m.Functions[0].Body[0].Value.Value != "7" {
			t.Fatal("declaration order changed folded value")
		}
		count++
	}
	visit(0)
	t.Logf("%d declaration permutations preserve the folded result", count)
}

func TestCPPFrontendModuleResolutionAlternatingChain(t *testing.T) {
	var source strings.Builder
	for i := 0; i < 256; i++ {
		fmt.Fprintf(&source, "type T%d=int64[N%d];const A%d:T%d=[%d];const N%d:int64=len(A%d);", i, i, i, i, i, i, i+1)
	}
	source.WriteString(`const A256:int64[1]=[256];const RESULT:int64=A0[0]+int64(len(A255));function result():int64{return RESULT;}`)
	data, d, err := invoke(t, buildFrontend(t), source.String())
	if err != nil {
		t.Fatalf("alternating type/value chain: %v %s", err, d)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Functions[0].Body[0].Value.Value != "1" {
		t.Fatal("chain result mismatch")
	}
}

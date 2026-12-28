package cppfrontendtest

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

var extentExpressionsSource = strings.NewReplacer(
	"[WIDTH]", "[BASE + 1]", "[ROWS]", "[uint8(1) << 1]", "[ZERO]", "[DELTA - 3]",
).Replace(constantExtentsSource)

func TestCPPFrontendExtentExpressionsDifferential(t *testing.T) {
	checkConstantExtentsDifferential(t, extentExpressionsSource)
}

func TestCPPFrontendExtentExpressionsLibrary(t *testing.T) {
	source := strings.NewReplacer(
		"[3]", "[PAIR + 1]", "[2]", "[PAIR * 1]", "[0]", "[PAIR - PAIR]",
		"<3>", `<(len("abc"))>`,
	).Replace(arrayLibrarySource)
	source += `const PAIR:uint16=2;`
	checkArrayLibraryDifferential(t, source)
}

func TestCPPFrontendExtentExpressionsForms(t *testing.T) {
	frontend := buildFrontend(t)
	forms := []string{
		`N + 1`, `2 * 2 - 1`, `(7 - 1) / 2`, `7 % 4`,
		`0b100 - 0o1`, `0x000f & 0b0011`, `1 | 2`, `7 ^ 4`,
		`12 >> 2`, `~(-4)`, `-(-3)`, `+(3)`,
		`uint8(uint8(255) + uint8(4))`, `int8(127) + int8(4) + int8(-128)`,
		`N > 1 ? 3 : 1 / 0`, `(true || false) ? 3 : 1 / 0`,
		`(false && 1 / 0 == 0) ? 4 : 3`,
		`len(TEXT)`, `len([1, 2, 3])`, `len(toBytesLE(uint16(7))) + 1`,
		`len(stringToBytes<(N + 1)>(TEXT))`, `len(slice(TEXT, 0, N)) + 1`,
		`{count: uint8(3)}.count`, `[1, 3, 2][1]`,
		`min(4, 3)`, `max(1, 3)`, `checkedAdd(1, 2).value`,
		`parseInteger<uint8>("3").value`, `len(toSorted([3, 2, 1]))`,
	}
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		forms = append(forms, typ+`(2) + `+typ+`(1)`)
	}
	for _, extent := range forms {
		t.Run(extent, func(t *testing.T) {
			source := `const N:uint16=2; const TEXT:string="abc";
type A=[$SIZE]int64;
type Callback=(a:[$SIZE]int64)=>[$SIZE]int64;
function Copy(a:[$SIZE]int64):[$SIZE]int64{return a;}
function result():int64{
 const a:[$SIZE]int64=[1,2,3];
 const f:Callback=Copy;
 const bytes=stringToBytes<($SIZE)>(TEXT);
 return f(a)[0]+int64(bytes[2]);
}`
			actual, d, err := invoke(t, frontend, strings.ReplaceAll(source, "$SIZE", extent))
			if err != nil {
				t.Fatalf("extent expression: %v %s", err, d)
			}
			expected, d, err := invoke(t, frontend, strings.ReplaceAll(source, "$SIZE", "3"))
			if err != nil {
				t.Fatalf("literal control: %v %s", err, d)
			}
			if !bytes.Equal(actual, expected) {
				t.Fatalf("constant extent differs from literal KIR:\n%s\n%s", actual, expected)
			}
		})
	}
}

func TestCPPFrontendExtentExpressionsDeclarationOrder(t *testing.T) {
	declarations := []string{
		`type Grid=[len(SEED)][int64(COUNT) + 1]int64;`,
		`const SEED:[int64(COUNT)]int64=repeat(7,COUNT);`,
		`const COUNT:Small=uint8(BASE + 1);`,
		`type Small=uint8;`,
		`const BASE:int64=1;`,
	}
	// Rotations and their reversals cover forward type/value dependencies without
	// hard-coding a preferred source declaration order in the resolver.
	for shift := range declarations {
		ordered := append(append([]string{}, declarations[shift:]...), declarations[:shift]...)
		for _, reverse := range []bool{false, true} {
			if reverse {
				for i, j := 0, len(ordered)-1; i < j; i, j = i+1, j-1 {
					ordered[i], ordered[j] = ordered[j], ordered[i]
				}
			}
			source := strings.Join(ordered, "\n") + `function result():int64{const g:Grid=[[1,2,3],[4,5,6]];return g[1][2];}`
			out, d, err := invoke(t, buildFrontend(t), source)
			if err != nil || len(out) == 0 {
				t.Fatalf("order shift=%d reverse=%v: %v %s", shift, reverse, err, d)
			}
		}
	}
}

func TestCPPFrontendExtentExpressionsAliasConversions(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`type A=[Count(3)]int64;type Count=uint8;`,
		`type A=[Count(N)+Count(1)]int64;type Count=Small;type Small=uint8;const N:uint16=2;`,
		`type Count=Small;type Small=uint8;type A=[Count(N)+Count(1)]int64;const N:uint16=2;`,
		`type A=[true?3:Count(1)]int64;type Count=uint8;`,
	} {
		out, d, err := invoke(t, frontend, source+`function result():int64{const a:A=[1,2,3];return a[2];}`)
		if err != nil || len(out) == 0 {
			t.Fatalf("extent alias conversion: %v %s", err, d)
		}
	}
	for _, source := range []string{
		`type A=[Count(1)]int64;type Count=A;`,
		`type A=[true?3:Count(1)]int64;type Count=A;`,
	} {
		out, d, err := invoke(t, frontend, source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || !strings.Contains(d, "cyclic") {
			t.Fatalf("extent alias conversion cycle accepted: %v %s", err, d)
		}
	}
}

func TestCPPFrontendExtentExpressionsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{source: extentExpressionsSource},
		{source: templateSource(extentExpressionStringsSource)},
		{source: `type A=[1/0]int64;function result():int64{return 0;}`, reject: true},
		{source: `type A=[len(C)]int64;const C:A=[1];function result():int64{return 0;}`, reject: true},
		{source: `function len(text:string):int64{return 3;}type A=[len("abc")]int64;function result():int64{return 0;}`, reject: true},
		{source: `import cpp {Add as len} from "demo";type A=[len("abc")]int64;function result():int64{return 0;}`, reject: true},
		{source: `type A=[Count(3)]int64;type Count=uint8;function result():int64{const a:A=[1,2,3];return a[2];}`},
	})
}

const extentExpressionStringsSource = `
type Bytes=[len(WORD)]uint8;
type Strings=[uint8(uint8(255)+uint8(3))]string;
type Matrix=[len(toBytesLE(uint16(7)))][WIDTH-1]int64;
const WORD:string="abc";const WIDTH:uint16=3;
const TABLE:[checkedAdd(1,1).value]int64=[7,9];
function Evaluate(x:int64):string {
 const bytes:Bytes=stringToBytes<len(WORD)>(WORD);
 const parsed:Bytes=stringToBytes<(parseInteger<uint8>("3").value)>(WORD);
 let labels:Strings=[formatInteger(x),formatInteger(x+1)];
 const saved=labels;labels[0]+="!";
 const grid:Matrix=[[x,x+1],[x+2,x+3]];
 const empty:[true?0:1/0]int64=[];
 return §${stringFromBytes(bytes)}|${parsed[2]}|${labels[0]}|${saved[0]}|${grid[1][1]}|${TABLE[1]}|${len(empty)}§;
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendExtentExpressionsStrings(t *testing.T) {
	checkTemplateOutput(t, templateSource(extentExpressionStringsSource), func(x int64) string {
		bytes := [3]byte{'a', 'b', 'c'}
		parsed := [3]byte{'a', 'b', 'c'}
		labels := [2]string{fmt.Sprint(x), fmt.Sprint(x + 1)}
		saved := labels
		labels[0] += "!"
		grid := [2][2]int64{{x, x + 1}, {x + 2, x + 3}}
		table := [2]int64{7, 9}
		return fmt.Sprintf("%s|%d|%s|%s|%d|%d|0", string(bytes[:]), parsed[2], labels[0], saved[0], grid[1][1], table[1])
	}, false)
}

func TestCPPFrontendExtentExpressionsNativeImports(t *testing.T) {
	source := templateSource(`import cpp {Reset,Calls,AppendText} from "demo";
type Labels=[len("AB")]string;
function Evaluate(x:int64):string {
 Reset();
 let labels:Labels=[AppendText(formatInteger(x),"A"),AppendText(formatInteger(x+1),"B")];
 const saved=labels;labels[0]+="!";
 const bytes:[1+2]uint8=stringToBytes<(1+2)>("ABC");
 return §${Calls()}|${labels[0]}|${saved[0]}|${labels[1]}|${stringFromBytes(bytes)}§;
}function result():int64{return len(Evaluate(5));}`)
	checkTemplateOutput(t, source, func(x int64) string {
		calls := 0
		appendText := func(a, b string) string { calls++; return a + b }
		labels := [2]string{appendText(fmt.Sprint(x), "A"), appendText(fmt.Sprint(x+1), "B")}
		saved := labels
		labels[0] += "!"
		bytes := [3]byte{'A', 'B', 'C'}
		return fmt.Sprintf("%d|%s|%s|%s|%s", calls, labels[0], saved[0], labels[1], string(bytes[:]))
	}, true)
}

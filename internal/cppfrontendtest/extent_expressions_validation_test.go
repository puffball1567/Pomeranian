package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendExtentExpressionsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`type A=[N + 1]int64;`,
		`function Use(N:int64):int64{const a:[N+1]int64=[1];return len(a);}`,
		`function Use():int64{const N=0;const a:[N+1]int64=[1];return len(a);}`,
		`function Value():int64{return 3;}type A=[Value()]int64;`,
		`function Value():int64{return 3;}type A=[true?3:Value()]int64;`,
		`function Value():int64{return 3;}type A=[len([Value()])]int64;`,
		`type A=[true?3:N]int64;`,
		`type A=[(true || N>0)?3:4]int64;`,
		`type A=[(false && N>0)?4:3]int64;`,
		`type A=[4096+1]int64;`, `type A=[-(1+1)]int64;`,
		`type A=[uint64(18446744073709551615)]int64;`,
		`type A=[true]int64;`, `type A=["3"]int64;`,
		`type A=[true?3:"bad"]int64;`,
		`type A=[1/0]int64;`, `type A=[1%0]int64;`,
		`type A=[1<<(-1)]int64;`, `type A=[checkedAdd(1,"x").value]int64;`,
		`type A=[len(C)+1]int64;const C:A=[1];`,
		`const N:int64=M+1;const M:int64=N-1;type A=[N+1]int64;`,
		`type A=[len(MISSING)]int64;`,
		`type A=[64+1][64+1]int64;`,
		`function Use():int64{const a:[1+1]int64=[1];return len(a);}`,
		`function Use():int64{const a=stringToBytes<(1/0)>("x");return len(a);}`,
		`function Value():int64{return 3;}function Use():int64{const a=stringToBytes<(true?3:Value())>("abc");return len(a);}`,
		`type A=[]int64;`, `type A=[1+]int64;`, `type A=[(1+2] int64;`,
		`type A=[1,2]int64;`, `type A=[1;2]int64;`,
		`function Use():int64{const a=stringToBytes<>("x");return len(a);}`,
		`function Use():int64{const a=stringToBytes<(1+2]>("abc");return len(a);}`,
		`type A=[len(stringToBytes<1>(""))]int64;`,
	} {
		out, d, err := invoke(t, frontend, source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid extent expression accepted: %s (%v %s)", source, err, d)
		}
	}
}

func TestCPPFrontendExtentExpressionsLimits(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`type Empty=[2-2]int64;function Use(a:Empty):int64{return len(a);}`,
		`type Full=[uint16(4095)+uint16(1)]int64;function Use(a:Full):int64{return len(a);}`,
		`type Grid=[32*2][128/2]int64;function Use(a:Grid):int64{return len(a);}`,
		`type Deep=[1+0][1+0][1+0][1+0][1+0][1+0][1+0][1+0]int64;function Use(a:Deep):int64{return len(a);}`,
	} {
		out, d, err := invoke(t, frontend, source+`function result():int64{return 0;}`)
		if err != nil || len(out) == 0 {
			t.Fatalf("valid boundary: %v %s", err, d)
		}
	}
	// Constant type-expression recursion has its own cap: each nested generic
	// starts a parser, so ordinary per-parser expression limits are insufficient.
	value := "0"
	for range 40 {
		value = `len(stringToBytes<(` + value + `)>(""))`
	}
	out, d, err := invoke(t, frontend, `type A=[`+value+`]int64;function result():int64{return 0;}`)
	if err == nil || len(out) != 0 || !strings.Contains(d, "type-expression nesting limit") {
		t.Fatalf("constant type-expression recursion was not bounded: %v %s", err, d)
	}
}

func TestCPPFrontendExtentExpressionsBuiltinShadowing(t *testing.T) {
	frontend := buildFrontend(t)
	for _, declaration := range []string{
		`function len(text:string):int64{return 3;}`,
		`export function len(text:string):int64{return 3;}`,
		`const len=(text:string):int64=>3;`,
		`export const len=(text:string):int64=>3;`,
		`import cpp {Add as len} from "demo";`,
		`import cpp {Reset, Add as len, Calls} from "demo";`,
	} {
		for _, shape := range []string{
			`type A=[len("abc")]int64;`,
			`type A=[true?3:len("abc")]int64;`,
			`function Use():int64{const a=stringToBytes<(len("abc"))>("abc");return len(a);}`,
		} {
			for _, reverse := range []bool{false, true} {
				source := declaration + shape
				if reverse {
					source = shape + declaration
				}
				out, err := generateCPPImport(t, source+`function result():int64{return 0;}`, sourcecompiler.Options{Emit: "kir", CPPBindings: cppImportCatalog(t)})
				d := ""
				if err != nil {
					d = err.Error()
				}
				if err == nil || len(out) != 0 || !strings.Contains(d, "array length cannot call a runtime function: len") {
					t.Fatalf("shadowed runtime builtin was evaluated: %v %s", err, d)
				}
			}
		}
	}
	for _, source := range []string{
		`function len(value:int64):int64{return value;}type A=[1+2]int64;function result():int64{return len(5);}`,
		`const len:int64=3;type A=[len]int64;function result():int64{const a:A=[1,2,3];return a[2];}`,
	} {
		out, d, err := invoke(t, frontend, source)
		if err != nil || len(out) == 0 {
			t.Fatalf("unrelated extent affected by shadowed name: %v %s", err, d)
		}
	}
}

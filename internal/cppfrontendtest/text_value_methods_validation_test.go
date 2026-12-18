package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func textValueCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(textValueMethodFiles(), false)
	for _, s := range []string{
		`function result():int64{return len(" \t x \r\n".trimAscii().trimAsciiStart().trimAsciiEnd());}`,
		`function result():int64{return len("".split(""));}`,
		`function result():int64{return len("a\0\xff日本"["split"]("").join(""));}`,
		`function result():int64{return len("a,b,".splitN(",",-9223372036854775808).join());}`,
		`function result():int64{const a:[0]string=[];return len(a.join());}`,
		`function result():int64{const a:Array<string>=[];return len(a["join"]("\0"));}`,
		`function result():int64{const a:[2]string=["a","b"];return len(a.join("-"));}`,
		`function result():int64{const split=1;const join=2;return len("a,b".split(",").join())+split+join;}`,
		`function split(this:string,n:int64):int64{return n;}function result():int64{return "value".split(42);}`,
		`type Text=string;type Words=Array<Text>;function F(s:Text):Words{return s.split(":");}function result():int64{return len(F("a:b").join());}`,
		`function result():int64{" x ".trimAscii();"a,b".split(",");"a,b".splitN(",",0);const a:Array<string>=["a"];a.join();return 0;}`,
		`function result():int64{const m=new Map<string,Array<string>>().set("a","x:y".split(":"));return len(m.get("a").value.join("|"));}`,
	} {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, s := range []string{
		`function result():int64{return len("x".split());}`,
		`function result():int64{return len("x".split(1));}`,
		`function result():int64{return len("x".split(",",1));}`,
		`function result():int64{return len("x".splitN(","));}`,
		`function result():int64{return len("x".splitN(",",uint8(1)));}`,
		`function result():int64{return len("x".trimAscii(1));}`,
		`function result():int64{const a:Array<int64>=[1];return len(a.join());}`,
		`function result():int64{const a:Array<string>=["a"];return len(a.join(1));}`,
		`function result():int64{const a:Array<string>=["a"];return len(a.join("",","));}`,
		`function result():int64{const s="x";const f=s.split;return 0;}`,
		`function result():int64{const a:Array<string>=["a"];const f=a.join;return 0;}`,
		`function result():int64{"x".trimAscii?.();return 0;}`,
		`function result():int64{return len("x".split<string>(","));}`,
		`function result():int64{const a:Array<string>=["a"];return len(a.join<string>());}`,
		`function split(this:int64,n:int64):int64{return n;}function result():int64{return len("x".split(","));}`,
	} {
		add(map[string]string{"main.kirsrc": s}, true)
	}
	return inputs
}

func testTextValueInputs(t *testing.T) {
	inputs := textValueCompilerInputs(t)
	accepted := 0
	for i, c := range inputs {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid text method accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid text method rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(inputs), accepted, len(inputs)-accepted)
	for _, s := range []string{`function result():int64{return len("x".trimAscii());}`, `function result():int64{return len("a,b".split(",").join());}`} {
		if out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
			t.Fatal("text allocation escaped hosted profile")
		}
	}
}

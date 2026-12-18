package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func textTransformCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(textTransformFiles(), false)
	for _, method := range []string{"toLowerAscii", "toUpperAscii", "stripPrefix", "stripSuffix", "cut", "cutLast"} {
		arg := `":"`
		if method == "toLowerAscii" || method == "toUpperAscii" {
			arg = ""
		}
		value := `"Az:tail".` + method + `(` + arg + `)`
		if method == "cut" || method == "cutLast" {
			value += `.before`
		}
		add(map[string]string{"main.kirsrc": `function result():int64{return len(` + value + `);}`}, false)
	}
	for _, source := range []string{
		`function result():int64{return len("Az"["toLowerAscii"]().toUpperAscii());}`,
		`function result():int64{type Text=string;const s:Text="a:b";return len(s.cut(":").after);}`,
		`function result():int64{const cut=1;const toLowerAscii=2;return len("A".cut(":").before)+cut+toLowerAscii;}`,
		`function cut(this:string,n:int64):int64{return n;}function result():int64{return "value".cut(42);}`,
		`function result():int64{const items:Array<{found:boolean,before:string,after:string}>=["a:b".cut(":"),"x".cutLast(":")];return len(items.map((r:{found:boolean,before:string,after:string}):string=>r.before).join("|"));}`,
		`function result():int64{const m=new Map<string,{found:boolean,before:string,after:string}>().set("x","a:b".cut(":"));return len(m.get("x").value.after);}`,
		`function Identity<T extends comparable>(value:T):T{return value;}function result():int64{return len(Identity("AZ".toLowerAscii()));}`,
		`function result():int64{"AZ".toLowerAscii();"az".toUpperAscii();"abc".stripPrefix("a");"abc".stripSuffix("c");"a:b".cut(":");"a:b".cutLast(":");return 0;}`,
	} {
		add(map[string]string{"main.kirsrc": source}, false)
	}
	for _, method := range []string{"stripPrefix", "stripSuffix", "cut", "cutLast"} {
		for _, args := range []string{"", "1", `":",":"`} {
			add(map[string]string{"main.kirsrc": `function result():int64{"abc".` + method + `(` + args + `);return 0;}`}, true)
		}
	}
	for _, source := range []string{
		`function result():int64{return len("A".toLowerAscii(1));}`,
		`function result():int64{return len("a".toUpperAscii("x"));}`,
		`function result():int64{const s="x";const f=s.cut;return 0;}`,
		`function result():int64{const s="x";const f=s.toLowerAscii;return 0;}`,
		`function result():int64{"a:b".cut?.(":");return 0;}`,
		`function result():int64{"A".toLowerAscii?.();return 0;}`,
		`function result():int64{return len("x".cut<string>(":").before);}`,
		`function result():int64{return len("x".toUpperAscii<string>());}`,
		`function result():int64{const r:{found:boolean,before:string}="a:b".cut(":");return len(r.before);}`,
		`function result():int64{const r:{found:int64,before:string,after:string}="a:b".cutLast(":");return r.found;}`,
		`function result():int64{const a:Array<string>=["x"];a.cut(":");return 0;}`,
		`function cut(this:int64,s:string):int64{return 0;}function result():int64{return len("x".cut(":").before);}`,
		`function cut(this:string,s:string):int64{return 0;}function result():int64{const cut=1;return "x".cut(":");}`,
	} {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	return inputs
}

func testTextTransformInputs(t *testing.T) {
	inputs := textTransformCompilerInputs(t)
	accepted := 0
	for i, c := range inputs {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid text transform accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid text transform rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(inputs), accepted, len(inputs)-accepted)
	for _, source := range []string{`function result():int64{return len("A".toLowerAscii());}`, `function result():int64{return len("a:b".cut(":").before);}`} {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
			t.Fatal("allocating text transform escaped hosted profile")
		}
	}
}

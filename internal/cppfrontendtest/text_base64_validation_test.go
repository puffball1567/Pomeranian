package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func textBase64CompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(source string, reject bool) {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	dir := writeSourceModules(t, textBase64Files())
	inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	for _, method := range []string{"encodeBase64", "decodeBase64", "encodeBase64Url", "decodeBase64Url"} {
		add(`function result():int64{return "QQ==".`+method+`().value.length;}`, false)
		for _, body := range []string{
			`"QQ==".` + method + `(1);`,
			`const f="QQ==".` + method + `;`,
			`"QQ==".` + method + `?.();`,
			`"QQ==".` + method + `<string>();`,
			`const a:Array<string>=["x"];a.` + method + `();`,
			`const r:{ok:int64,value:string}="QQ==".` + method + `();`,
		} {
			add(`function result():int64{`+body+`return 0;}`, true)
		}
	}
	for _, s := range []string{
		`import {encodeBase64,decodeBase64,encodeBase64Url,decodeBase64Url} from "std/text";function result():int64{return decodeBase64(encodeBase64("x").value).value.length+decodeBase64Url(encodeBase64Url("y").value).value.length;}`,
		`function encodeBase64(this:string,n:int64):int64{return n;}function result():int64{return "x".encodeBase64(42);}`,
		`function result():int64{const encodeBase64=1;const decodeBase64Url=2;return "Zg".decodeBase64Url().value.length+encodeBase64+decodeBase64Url;}`,
		`function result():int64{const m=new Map<string,{ok:boolean,value:string}>().set("x","Zg==".decodeBase64());return m.get("x").value.value.length;}`,
		`class Packet{value:string;}function result():int64{const p=new Packet("Zg".decodeBase64Url().value);return p.value.encodeBase64Url().value.length;}`,
		`function Identity<T extends comparable>(v:T):T{return v;}function result():int64{return Identity("x".encodeBase64()).value.length;}`,
		`function result():int64{const s="x";s.encodeBase64();s.decodeBase64();s.encodeBase64Url();s.decodeBase64Url();return 0;}`,
	} {
		add(s, false)
	}
	for _, s := range []string{
		`function result():int64{const r:string="x".encodeBase64();return r.length;}`,
		`import {decodeBase64} from "std/text";function result():int64{return decodeBase64(42).value.length;}`,
		`function decodeBase64(this:int64):string{return "x";}function result():int64{return "QQ==".decodeBase64().length;}`,
		`function encodeBase64Url(this:string):int64{return 42;}function result():int64{const encodeBase64Url=1;return "x".encodeBase64Url();}`,
	} {
		add(s, true)
	}
	return inputs
}

func testTextBase64Inputs(t *testing.T) {
	cases := textBase64CompilerInputs(t)
	accepted := 0
	for i, c := range cases {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid Base64 conversion accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid Base64 conversion rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(cases), accepted, len(cases)-accepted)
	for _, method := range []string{"encodeBase64", "decodeBase64", "encodeBase64Url", "decodeBase64Url"} {
		if out, err := generateCPPImport(t, `function result():int64{return "QQ==".`+method+`().value.length;}`, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
			t.Fatal("hosted Base64 storage accepted as freestanding")
		}
	}
}

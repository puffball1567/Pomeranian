package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func textHexCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(textHexFiles(), false)
	for _, source := range []string{
		`function result():int64{return "A\0\xff".encodeHex().value.decodeHex().value.length;}`,
		`function result():int64{type Text=string;const s:Text="aAFF";return s["decodeHex"]().value.length;}`,
		`import {encodeHex as encode,decodeHex as decode} from "std/text";function result():int64{return decode(encode("x").value).value.length;}`,
		`function encodeHex(this:string,n:int64):int64{return n;}function result():int64{return "x".encodeHex(42);}`,
		`function result():int64{const encodeHex=1;const decodeHex=2;return "00".decodeHex().value.length+encodeHex+decodeHex;}`,
		`function result():int64{const m=new Map<string,{ok:boolean,value:string}>().set("x","00".decodeHex());return m.get("x").value.value.length;}`,
		`class Packet{value:string;}function result():int64{const p=new Packet("00ff".decodeHex().value);return p.value.encodeHex().value.length;}`,
		`function Identity<T extends comparable>(v:T):T{return v;}function result():int64{return Identity("x".encodeHex()).value.length;}`,
		`function result():int64{"x".encodeHex();"00".decodeHex();return 0;}`,
	} {
		add(map[string]string{"main.kirsrc": source}, false)
	}
	for _, method := range []string{"encodeHex", "decodeHex"} {
		for _, source := range []string{
			`function result():int64{"x".` + method + `(1);return 0;}`,
			`function result():int64{const f="x".` + method + `;return 0;}`,
			`function result():int64{"x".` + method + `?.();return 0;}`,
			`function result():int64{"x".` + method + `<string>();return 0;}`,
			`function result():int64{const a:Array<string>=["x"];a.` + method + `();return 0;}`,
			`function result():int64{const r:{ok:int64,value:string}="x".` + method + `();return r.ok;}`,
		} {
			add(map[string]string{"main.kirsrc": source}, true)
		}
	}
	for _, source := range []string{
		`function result():int64{const r:string="x".encodeHex();return r.length;}`,
		`import {decodeHex} from "std/text";function result():int64{return decodeHex(42).value.length;}`,
		`function decodeHex(this:int64):string{return "x";}function result():int64{return "00".decodeHex().length;}`,
		`function encodeHex(this:string):int64{return 42;}function result():int64{const encodeHex=1;return "x".encodeHex();}`,
	} {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	return inputs
}

func testTextHexInputs(t *testing.T) {
	inputs := textHexCompilerInputs(t)
	accepted := 0
	for i, c := range inputs {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid hex conversion accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid hex conversion rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(inputs), accepted, len(inputs)-accepted)
	for _, source := range []string{`function result():int64{return "x".encodeHex().value.length;}`, `function result():int64{return "00".decodeHex().value.length;}`} {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
			t.Fatal("hosted hex storage accepted as freestanding")
		}
	}
}

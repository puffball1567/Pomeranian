package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func integerAlignmentCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(source string, reject bool) {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	dir := writeSourceModules(t, integerAlignmentFiles())
	inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	for i, name := range []string{"tryBitCeil", "tryAlignUp", "tryAlignDown", "isAligned"} {
		args := `uint16(42)`
		if i != 0 {
			args += `,uint16(16)`
		}
		result := name + `(` + args + `)`
		if i == 3 {
			result = `(` + result + `?uint16(1):uint16(0))`
		} else {
			result += `.value`
		}
		add(`function result():int64{return int64(`+result+`);}`, false)
		bad := []string{"", args + `,uint16(1)`, `int16(1)`, `true`, `1.0`, `"x"`}
		if i != 0 {
			bad = append(bad, `uint16(1)`, `uint16(1),uint32(2)`, `int16(1),int16(2)`)
		}
		for _, params := range bad {
			add(`function result():int64{`+name+`(`+params+`);return 0;}`, true)
		}
		add(`function result():int64{`+name+`<uint16>(`+args+`);return 0;}`, true)
		add(`function result():int64{const f=`+name+`;return 0;}`, true)
	}
	for _, source := range []string{
		`type Offset=uint64;function result():int64{return int64(tryAlignUp(Offset(41),2).value);}`,
		`function isAligned(n:uint64,a:uint64):boolean{return true;}function result():int64{return isAligned(uint64(0),uint64(0))?42:0;}`,
		`const Has=(n:uint64):boolean=>isAligned(n,uint64(16));function result():int64{return [uint64(32)].some(Has)?42:0;}`,
		`function result():int64{const rows:Array<{ok:boolean,value:uint64}>=[tryBitCeil(uint64(37))];return int64(rows.at(0).value.value);}`,
		`class Offset{value:uint64;}function result():int64{return int64(new Offset(tryAlignDown(uint64(42),uint64(16)).value).value);}`,
		`function result():int64{tryBitCeil(uint64(1));tryAlignUp(uint64(1),uint64(0));tryAlignDown(uint64(1),uint64(3));isAligned(uint64(0),uint64(0));return 0;}`,
	} {
		add(source, false)
	}
	for _, source := range []string{
		`function F<T extends integer>(v:T,a:T):{ok:boolean,value:T}{return tryAlignUp(v,a);}function result():int64{return 0;}`,
		`function F<T extends signedInteger>(v:T):{ok:boolean,value:T}{return tryBitCeil(v);}function result():int64{return 0;}`,
		`function F<T>(v:T,a:T):boolean{return isAligned(v,a);}function result():int64{return 0;}`,
		`function result():int64{const r:{overflow:boolean,value:uint64}=tryBitCeil(uint64(1));return int64(r.value);}`,
		`function result():int64{const r:uint64=tryAlignDown(uint64(1),uint64(2));return int64(r);}`,
	} {
		add(source, true)
	}
	return inputs
}

func testIntegerAlignmentInputs(t *testing.T) {
	cases := integerAlignmentCompilerInputs(t)
	accepted := 0
	for i, c := range cases {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid alignment accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid alignment rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(cases), accepted, len(cases)-accepted)
}

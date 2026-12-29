package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

const floatingNeighborReadOnlyOwnerSource = `function Step(count:Box<int64>):float64{boxWrite(count,1);return 1.0;}function result():float64{const count:Box<int64>=box(0);return copySign(Step(count),Step(count));}`

func floatingNeighborCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var cases []standardTextCompilerInput
	addFiles := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add := func(source string, reject bool) { addFiles(map[string]string{"main.kirsrc": source}, reject) }
	addFiles(floatingNeighborFiles(), false)
	addFiles(floatingNeighborEffectsFiles(), false)
	for i, name := range []string{"copySign", "nextAfter", "nextUp", "nextDown"} {
		args := `float32(1.0)`
		if i < 2 {
			args += `,float32(-0.0)`
		}
		add(`function result():float32{return `+name+`(`+args+`);}`, false)
		bad := []string{``, args + `,float32(1.0)`, `true`, `"x"`, `[1.0]`}
		if i < 2 {
			bad = append(bad, `1.0`, `float32(1.0),float64(1.0)`, `int64(1),int64(2)`, `1.0,true`)
		} else {
			bad = append(bad, `int64(1)`)
		}
		for _, params := range bad {
			add(`function result():int64{`+name+`(`+params+`);return 0;}`, true)
		}
		add(`function result():int64{`+name+`<float32>(`+args+`);return 0;}`, true)
		add(`function result():int64{const f=`+name+`;return 0;}`, true)
	}
	for _, source := range []string{
		`type F=float32;function result():F{return copySign(F(1.0),-0.0);}`,
		`function result():float32{return nextAfter(1.0,2.0);}`,
		`function nextUp(v:int64):int64{return v+1;}function result():int64{return nextUp(41);}`,
		`function result():int64{const nextDown=(v:int64):int64=>v+2;return nextDown(40);}`,
		`function result():float64{const step=(v:float64):float64=>nextUp(v);const values:[2]float64=[0.0,1.0];return values.map(step)[0];}`,
		`class Value{v:float32;}function result():float32{return new Value(nextDown(float32(1.0))).v;}`,
		`function result():int64{copySign(1.0,-1.0);nextAfter(1.0,2.0);nextUp(1.0);nextDown(1.0);return 0;}`,
		`const X:float64=nextUp(1.0);function result():float64{return X;}`,
	} {
		add(source, false)
	}
	for _, source := range []string{
		`function F<T extends number>(a:T,b:T):T{return nextAfter(a,b);}function result():int64{return 0;}`,
		`function F<T extends ordered>(a:T):T{return nextUp(a);}function result():int64{return 0;}`,
		`function F<T>(a:T):T{return nextDown(a);}function result():int64{return 0;}`,
		`function result():string{return nextUp(float64(1.0));}`,
	} {
		add(source, true)
	}
	return cases
}

func testFloatingNeighborInputs(t *testing.T) {
	cases := floatingNeighborCompilerInputs(t)
	accepted := 0
	for i, c := range cases {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid neighbor accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid neighbor rejected", err)
			}
		})
	}
	t.Run("ReadOnlyOwner", func(t *testing.T) {
		_, err := standardTextGenerateOwnerRejection(t)
		if err == nil {
			t.Fatal("KIR accepted mutation through a readonly owner")
		}
	})
	t.Logf("%d frontend graphs: %d accepted / %d rejected; one additional KIR ownership rejection", len(cases), accepted, len(cases)-accepted)
}

func standardTextGenerateOwnerRejection(t *testing.T) ([]byte, error) {
	t.Helper()
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": floatingNeighborReadOnlyOwnerSource})
	out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp"}, nil)
	if len(out) != 0 {
		t.Fatal("ownership rejection emitted partial C++")
	}
	return out, err
}

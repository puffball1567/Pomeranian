package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func testTypeDelimiterModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"values.kirsrc": `type Items=Array<int64>;export function make(n:int64):Items{const build=(x:int64):Array<int64>=>[x,x>>1];return build(n);}`,
		"main.kirsrc":   `import {make} from "./values.kirsrc";type Items=Array<int64>;function Identity<T>(value:T):T{return value;}function result():int64{const xs:Array<int64>=Identity<Array<int64>>(make(12));const ys:Items=xs;return arrayRead(ys,0).value+arrayRead(ys,1).value;}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	n := int64(12)
	values := []int64{n, n >> 1}
	copy := append([]int64(nil), values...)
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", copy[0]+copy[1]), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

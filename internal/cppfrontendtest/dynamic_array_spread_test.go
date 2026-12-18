package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func handwrittenDynamicArraySpread() int64 {
	left := []int64{1, 2}
	right := []int64{4, 5}
	joined := append([]int64(nil), left...)
	joined = append(joined, 3)
	joined = append(joined, right...)
	copy := append([]int64(nil), joined...)
	copy[2] = 99
	if len(joined) == 5 && joined[0] == 1 && joined[2] == 3 && joined[4] == 5 && copy[2] == 99 && left[1] == 2 {
		return 42
	}
	return 0
}

func TestCPPFrontendDynamicArraySpread(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `function join<T>(left:Array<T>,middle:T,right:Array<T>):Array<T>{return [...left,middle,...right];}
function clone<T>(items:Array<T>):Array<T>{const copy=[...items];return copy;}
function result():int64{const left:Array<int64> = [1,2];const right:Array<int64> = [4,5];const joined=join(left,3,right);const copy=clone(joined);const changed=arrayWrite(copy,2,99);if(len(joined)==5&&arrayRead(joined,0).value==1&&arrayRead(joined,2).value==3&&arrayRead(joined,4).value==5&&arrayRead(changed.value,2).value==99&&arrayRead(left,1).value==2){return 42;}return 0;}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", module.Entry)
	checkMapNativeModes(t, append(cpp, []byte(harness)...), "", fmt.Sprintf("%d\n", handwrittenDynamicArraySpread()), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	if _, err := kir.EmitGo(module, "generated"); err == nil {
		t.Fatal("owning dynamic-array KIR unexpectedly accepted Go output")
	}
}

func TestCPPFrontendDynamicArraySpreadRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function result():int64{const numbers:Array<int64> = [1];const flags:Array<boolean> = [true];const mixed:Array<int64> = [...numbers,...flags];return 0;}`,
		`function bad<T>(items:Array<T>):Array<T>{const copy:Array<int64>=[...items];return copy;}function result():int64{return 0;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Errorf("invalid dynamic-array spread accepted: %s: %v", source, err)
		}
	}
}

package cppfrontendtest

import (
	"context"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const restOverloadPair = `function F(...values:Array<int64>):int64{return len(values);}function F(value:boolean):int64{return value?7:9;}`

func restOverloadCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{restOverloadFiles()}
	for _, s := range []string{
		`function Drop(...xs:Array<int64>):void{}function Drop(...xs:Array<string>):void{}function result():int64{const xs:Array<int64>=[];Drop(...xs);Drop("x");return 42;}`,
		restOverloadPair + `function result():int64{return F()+F(1,2)+F(true);}`,
		`function F(values:Array<int64>):int64{return 40+len(values);}function F(...values:Array<int64>):int64{return len(values);}function result():int64{const values:Array<int64>=[1,2];const f:(values:Array<int64>)=>int64=F;return f(values);}`,
		`function F(flag:boolean=true,...values:Array<string>):int64{return flag?42:len(values);}function F(n:int64,...values:Array<int64>):int64{return n+len(values);}function result():int64{return F();}`,
		`function Id(x:int64):int64{return x;}function F(flag:boolean,f:(v:int64)=>int64,...values:Array<int64>):int64{return f(len(values));}function F(tag:string,f:(v:string)=>string,...values:Array<string>):string{return f(tag);}function result():int64{return F(true,Id,1,2);}`,
		restOverloadPair + `function result():int64{return F(` + strings.TrimSuffix(strings.Repeat("1,", 64), ",") + `);}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": s})
	}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, s := range []string{
		`function F(...xs:Array<int64>):int64{return len(xs);}function F(...ys:Array<int64>):int64{return 1;}function result():int64{return 0;}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function F(...xs:Array<string>):int64{return len(xs);}function result():int64{return F();}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function F(...xs:Array<string>):int64{return len(xs);}function result():int64{return F(...[]);}`,
		`function F(x:int64):int64{return x;}function F(...xs:Array<int64>):int64{return len(xs);}function result():int64{return F(1);}`,
		`function F(flag:boolean=true,...xs:Array<string>):int64{return len(xs);}function F(n:int64=1,...xs:Array<int64>):int64{return len(xs);}function result():int64{return F();}`,
		`function F(tag:boolean,...xs:Array<int64>):int64{return len(xs);}function F(tag:string,...xs:Array<string>):int64{return len(xs);}function result():int64{const xs:Array<int64>=[1];return F(...xs);}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function F(...xs:Array<string>):int64{return len(xs);}function result():int64{return F(1,"x");}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function F(...xs:Array<string>):int64{return len(xs);}function result():int64{return F(...1);}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function F(...xs:Array<string>):int64{return len(xs);}function result():int64{const xs:[2]float64=[1.0,2.0];return F(...xs);}`,
		`function F(...xs:Array<int64>):int64{return len(xs);}function F(...xs:Array<string>):int64{return len(xs);}function result():int64{const f:(xs:Array<int64>)=>int64=F;return 0;}`,
		`function F<T>(...xs:Array<T>):int64{return len(xs);}function F(n:boolean):int64{return 1;}function result():int64{return 0;}`,
		restOverloadPair + `function result():int64{return F<int64>(1);}`,
		restOverloadPair + `function result():int64{return F(` + strings.TrimSuffix(strings.Repeat("1,", 65), ",") + `);}`,
		`export c function F(...xs:Array<int64>):int64{return len(xs);}function F(n:boolean):int64{return 1;}function result():int64{return 0;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testRestOverloadRejections(t *testing.T) {
	for i, c := range restOverloadCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			var status *exec.ExitError
			if !errors.As(err, &status) || status.ExitCode() != 1 || len(out) != 0 || diag == "" {
				t.Fatal("invalid rest overload not rejected normally", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid rest overload rejected", i, err, diag)
		}
	}
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": restOverloadPair + `function result():int64{return F(1,2);}`})
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Freestanding: true}, nil); err == nil || len(out) != 0 {
		t.Fatal("allocating rest overload escaped freestanding profile")
	}
}

func testRestOverloadMemory(t *testing.T) {
	inputs := restOverloadCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: 7 accepted graphs and %d rejected signature/ambiguity/spread/type/capacity cases", len(inputs), len(inputs)-7)
}

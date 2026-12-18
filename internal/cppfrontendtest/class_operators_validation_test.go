package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func classOperatorRejectedSources() []string {
	return []string{
		`class W{value:int64;operator ==(x:W):W{return x;}}function result():int64{return 0;}`,
		`class W{value:int64;operator !():int64{return this.value;}}function result():int64{return 0;}`,
		`class W{value:int64;operator *(x:W,y:W):W{return x;}}function result():int64{return 0;}`,
		`class W{value:int64;operator *():W{return this;}}function result():int64{return 0;}`,
		`class W{value:int64;operator +(x:W=new W(1)):W{return x;}}function result():int64{return 0;}`,
		`class W{value:int64;operator +<T>(x:T):W{return this;}}function result():int64{return 0;}`,
		`class W{value:int64;static operator +(x:W):W{return x;}}function result():int64{return 0;}`,
		`class W{value:int64;operator &&(x:W):boolean{return true;}}function result():int64{return 0;}`,
		`class W{value:int64;operator +=(x:W):W{return x;}}function result():int64{return 0;}`,
		`class W{value:int64;operator +(x:W):W{return x;}operator +(x:W):W{return this;}}function result():int64{return 0;}`,
		`class W{value:string;operator +(x:W):W{return x;}}function result():int64{return 0;}`,
		`class W{value:int64;operator +(x:W):W{this.value=7;return x;}}function result():int64{return 0;}`,
		`class W{value:int64;operator +(x:W):W{return x;}}class Other{value:int64;}function result():int64{const a=new W(1);const b=new Other(2);return (a+b).value;}`,
		`class W{value:int64;operator +(x:W):W{return x;}}function result():int64{let a=new W(1);a+=new W(2);return a.value;}`,
		`class W{value:int64;operator +(x:W):W{return x;}}function result():int64{const a=new W(1);return (1+a).value;}`,
		`class W{value:int64;operator +(x:int64):W{return new W(this.value+x);}}function result():int64{let a=new W(1);a++;return a.value;}`,
		`class W{value:int64;operator +(x:int64):W{return new W(this.value+x);}}function result():int64{let a=new W(1);++a;return a.value;}`,
	}
}
func TestCPPFrontendClassOperatorRejections(t *testing.T) {
	for _, s := range classOperatorRejectedSources() {
		root := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(root, "main.kirsrc"), Emit: "cpp"}, nil); err == nil || len(out) != 0 {
			t.Fatal("invalid class operator accepted", s)
		}
	}
}
func TestCPPFrontendClassOperatorCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	sources := append([]string{classOperatorsDefinition + classOperatorsEvaluation, `class W{value:int64;operator +(b:W):W{return new W(this.value+b.value);}}function result():int64{return (new W(20)+new W(22)).value;}`}, classOperatorRejectedSources()...)
	for i, s := range sources {
		root := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{path: filepath.Join(root, "main.kirsrc"), reject: i >= 2})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler module graphs: valid operator lowering and ordinary rejected declarations/calls; instrumented compiler transport and diagnostics match byte-for-byte", len(cases))
}

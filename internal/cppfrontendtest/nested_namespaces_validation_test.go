package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func nestedNamespaceRejectedSources() []string {
	return []string{
		`namespace A{namespace B{function f():int64{return 42;}}}function result():int64{return B.f();}`,
		`namespace A{function f():int64{return 42;}namespace B{}}function result():int64{return A.B.f();}`,
		`namespace A{function B():int64{return 42;}namespace B{}}function result():int64{return 42;}`,
		`namespace A{namespace B{}function B():int64{return 42;}}function result():int64{return 42;}`,
		`namespace A{namespace B{function run(B:int64):int64{return B;}}}function result():int64{return 42;}`,
		`namespace A{namespace B{function f():int64{return 42;}}function run():int64{const B=1;return B;}}function result():int64{return 42;}`,
		`namespace A{namespace B{function run<B>(value:B):B{return value;}}}function result():int64{return 42;}`,
		`namespace A{function f():int64{return 42;}namespace B{namespace f{}function run():int64{return f();}}}function result():int64{return 42;}`,
		`namespace A{namespace B{namespace box{}function run():int64{const value=box(42);return boxRead(value);}}}function result():int64{return 42;}`,
		`namespace A{function Width():int64{return 3;}namespace B{function f(value:[Width()]int64):int64{return value[0];}}}function result():int64{return 42;}`,
		`type Width=int64;namespace A{function Width(x:int64):int64{return x+1;}namespace B{function f(value:[Width(2)]int64):int64{return value[0];}}}function result():int64{return 42;}`,
		`namespace A.B{function f():int64{return 42;}}function result():int64{const value=A.B;return 42;}`,
		`namespace A..B{function f():int64{return 42;}}function result():int64{return 42;}`,
		`namespace A.B{function f():int64{return 42;}`,
		`namespace ` + strings.Repeat("N.", 16) + `Last{}function result():int64{return 42;}`,
		`namespace ` + strings.Repeat("N", 128) + `.` + strings.Repeat("M", 128) + `{}function result():int64{return 42;}`,
	}
}

func TestCPPFrontendNestedNamespaceRejections(t *testing.T) {
	for _, source := range nestedNamespaceRejectedSources() {
		root := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(root, "main.kirsrc"), Emit: "cpp"}, nil)
		if err == nil || len(out) != 0 {
			t.Fatal("invalid nested namespace accepted", source)
		}
	}
}

func TestCPPFrontendNestedNamespaceCompilerMemory(t *testing.T) {
	sources := append([]string{nestedNamespacesSource, `namespace A.B.C{function f():int64{return 42;}}function result():int64{return A.B.C.f();}`}, nestedNamespaceRejectedSources()...)
	var inputs []standardTextCompilerInput
	for i, source := range sources {
		root := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		inputs = append(inputs, standardTextCompilerInput{path: filepath.Join(root, "main.kirsrc"), reject: i >= 2})
	}
	checkFrontendModuleMemoryCases(t, inputs)
	t.Logf("%d accepted/rejected module graphs preserve ordinary output/diagnostics under ASan/UBSan and Valgrind", len(inputs))
}

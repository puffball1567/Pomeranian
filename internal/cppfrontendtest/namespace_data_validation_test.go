package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func namespaceDataRejectedSources() []string {
	return []string{
		`namespace N{type Word=int64;type Word=uint64;}`,
		`namespace N{const Value:int64=1;const Value:int64=2;}`,
		`namespace N{type Value=int64;const Value:int64=2;}`,
		`namespace N{const Value:int64=2;type Value=int64;}`,
		`namespace N{type Value=int64;function Value():int64{return 42;}}`,
		`namespace N{function Value():int64{return 42;}type Value=int64;}`,
		`namespace N{const Value:int64=2;function Value():int64{return 42;}}`,
		`namespace N{function Value():int64{return 42;}const Value:int64=2;}`,
		`namespace N{type Child=int64;namespace Child{}}`,
		`namespace N{const Child:int64=1;namespace Child{}}`,
		`namespace N{type A=B;type B=A;}`,
		`namespace N{const A:int64=B;const B:int64=A;}`,
		`namespace N{type Row=[Width]int64;const Width:int64=sizeOf<Row>();}`,
		`namespace N{function Value():int64{return 42;}const Result:int64=Value();}`,
		`namespace N{const Value=42;}`,
		`namespace N{let Value:int64=42;}`,
		`namespace N{const Value:Box<int64>=box(42);}`,
		`namespace N{export type Word=int64;}`,
		`namespace N{export const Value:int64=42;}`,
		`namespace N{type Word=int64;namespace Child{}}type Missing=N.Child.Word;`,
		`namespace N{const Value:int64=42;}type Missing=N.Value;`,
		`namespace N{function Value():int64{return 42;}}type Missing=N.Value;`,
		`namespace N{type Missing=Unknown;}`,
		`namespace N{const Value:int64=Unknown;}`,
		`namespace N{type Row=[-1]int64;}`,
		`namespace N{const Width:int64=2;type Row=[Width]int64;const Data:Row=[1];}`,
		`namespace N{type Word=int64;const Value:Word=true;}`,
		`type Word=int64;namespace N{namespace Word{}type Value=Word;}`,
	}
}

func TestCPPFrontendNamespaceDataRejections(t *testing.T) {
	for _, source := range namespaceDataRejectedSources() {
		root := writeSourceModules(t, map[string]string{"main.kirsrc": source + `function result():int64{return 42;}`})
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(root, "main.kirsrc"), Emit: "cpp"}, nil)
		if err == nil || len(out) != 0 {
			t.Fatal("invalid namespace data accepted", source)
		}
	}
}

func TestCPPFrontendNamespaceDataCompilerMemory(t *testing.T) {
	sources := append([]string{namespaceDataSource, `namespace N{type Word=int64;const Value:Word=42;}function result():int64{return N.Value;}`, namespaceDataTypeShadowSource}, namespaceDataRejectedSources()...)
	var inputs []standardTextCompilerInput
	for i, source := range sources {
		if i >= 3 {
			source += `function result():int64{return 42;}`
		}
		root := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		inputs = append(inputs, standardTextCompilerInput{path: filepath.Join(root, "main.kirsrc"), reject: i >= 3})
	}
	checkFrontendModuleMemoryCases(t, inputs)
	t.Logf("%d compiler graphs preserve ordinary output/diagnostics under ASan/UBSan and Valgrind", len(inputs))
}

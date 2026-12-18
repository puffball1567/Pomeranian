package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

const boundOwnerBoundedSource = `class Host{owner:Box<int64>;Use(token:BoundedBox<int64>,n:int64):BoundedBox<int64>{boxWriteChecked(token,n);boxWrite(this.owner,n);return token;}}
function result():int64{const use=(new Host(box(0))).Use;let score=0;{const token=tryBox(0);const held=use(token,42);score=boxReadChecked(held).value==42?42:0;}const last=tryBox(42);return score==42&&boxHas(last)&&boxReadChecked(last).value==42?42:0;}`
const boundOwnerNativeSource = `import cpp {Create,Read as NativeRead,Add} from "counter";import cpp {Live,Released} from "native_stats";type Native=CppObject<"native_counter.hpp","native_fixture::Counter">;
class Host{owner:Box<int64>;Use(native:Native,n:int64):Native{Add(native,n);boxWrite(this.owner,NativeRead(native));return native;}}
function result():int64{const freed=Released();const use=(new Host(box(0))).Use;let score=0;{const native=Create(40);const held=use(native,2);score=NativeRead(held)==42?42:0;}return score==42&&Released()-freed==1&&Live()==0?42:0;}`

func TestCPPFrontendBoundOwnerMethodsShapes(t *testing.T) {
	for i, source := range boundOwnerMethodsShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendBoundOwnerMethodsRejections(t *testing.T) {
	for i, source := range boundOwnerMethodsBadSources() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid owning bound method accepted", i, err)
		}
		if !strings.Contains(err.Error(), "KIR") && !strings.Contains(err.Error(), "frontend") {
			t.Fatal("unrelated source rejection", i, err)
		}
	}
}
func TestCPPFrontendBoundOwnerMethodsResources(t *testing.T) {
	for i, source := range []string{boundOwnerBoundedSource, boundOwnerNativeSource} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", freshArgumentsOptions(t))
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendBoundOwnerMethodsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(source string, reject bool) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	for _, source := range append([]string{boundOwnerMethodsSource(), boundOwnerScalarSource, boundOwnerBoundedSource, boundOwnerNativeSource}, boundOwnerMethodsShapes()...) {
		add(source, false)
	}
	for i, source := range boundOwnerMethodsBadSources() {
		add(source, i >= 6)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeControlCatalog(t)))
	t.Logf("%d bound owner-method compiler graphs", len(cases))
}

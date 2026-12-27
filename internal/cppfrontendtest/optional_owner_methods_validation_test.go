package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

const optionalOwnerBoundedSource = `class Host{owner:Box<int64>;Use(token:BoundedBox<int64>,n:int64):BoundedBox<int64>{boxWriteChecked(token,n);boxWrite(this.owner,n);return token;}}
function result():int64{const use=(new Host(box(0))).Use;const token:BoundedBox<int64>=tryBox(0);use?.(token,42);const last=tryBox(42);return boxHas(last)&&boxReadChecked(last).value==42?42:0;}`
const optionalOwnerNativeSource = `import cpp {Create,Read as NativeRead,Add} from "counter";import cpp {Live,Released} from "native_stats";type Native=CppObject<"native_counter.hpp","native_fixture::Counter">;
class Host{owner:Box<int64>;Use(native:Native,n:int64):Native{Add(native,n);boxWrite(this.owner,NativeRead(native));return native;}}
function result():int64{const freed=Released();const use=(new Host(box(0))).Use;const native=Create(40);use?.(native,2);return Released()-freed==1&&Live()==0?42:0;}`

func TestCPPFrontendOptionalOwnerMethodsShapes(t *testing.T) {
	for i, source := range optionalOwnerMethodsShapes() {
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
func TestCPPFrontendOptionalOwnerMethodsRejections(t *testing.T) {
	for i, source := range optionalOwnerMethodsBadSources() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid optional owning call accepted", i, err)
		}
		if !strings.Contains(err.Error(), "KIR") && !strings.Contains(err.Error(), "frontend") {
			t.Fatal("unrelated rejection", i, err)
		}
	}
}
func TestCPPFrontendOptionalOwnerMethodsResources(t *testing.T) {
	for i, source := range []string{optionalOwnerBoundedSource, optionalOwnerNativeSource} {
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
func TestCPPFrontendOptionalOwnerMethodsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(source string, reject bool) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	for _, source := range append([]string{optionalOwnerMethodsSource(), optionalOwnerScalarSource, optionalOwnerBoundedSource, optionalOwnerNativeSource}, optionalOwnerMethodsShapes()...) {
		add(source, false)
	}
	for i, source := range optionalOwnerMethodsBadSources() {
		add(source, i >= 6)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeControlCatalog(t)))
	t.Logf("%d optional owner-method compiler graphs", len(cases))
}

package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

const temporaryFieldBoundedSource = `type Resource={owner:Box<int64>,spare:Box<int64>};function Fresh():Resource{return {owner:box(0),spare:box(99)};}
class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Fill(v:Box<int64>,token:BoundedBox<int64>,n:int64):Box<int64>{boxWrite(v,n);boxWriteChecked(token,boxRead(v));return v;}}
function result():int64{const p=new Host(box(2));let held:Box<int64>=box(0);let score=0;{let token:BoundedBox<int64>=tryBox(0);held=p.Fill(Fresh().owner,token,p.Read()+40);score=boxRead(held)==42&&boxReadChecked(token).value==42?42:0;}const last=tryBox(42);return score==42&&boxRead(held)==42&&boxHas(last)&&boxReadChecked(last).value==42?42:0;}`
const temporaryFieldNativeSource = `import cpp {Create,Read as NativeRead,Add} from "counter";import cpp {Live,Released} from "native_stats";type Native=CppObject<"native_counter.hpp","native_fixture::Counter">;
type Resource={owner:Box<int64>,spare:Box<int64>};function Fresh():Resource{return {owner:box(0),spare:box(99)};}
class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Transfer(v:Box<int64>,native:Native,n:int64):Native{Add(native,n);boxWrite(v,NativeRead(native));return native;}}
function result():int64{const freed=Released();const p=new Host(box(2));let score=0;{const native=Create(40);const held=p.Transfer(Fresh().owner,native,p.Read());score=NativeRead(held)==42?42:0;}return score==42&&Released()-freed==1&&Live()==0?42:0;}`

func TestCPPFrontendTemporaryFieldMethodsShapes(t *testing.T) {
	for i, source := range temporaryFieldMethodsShapes() {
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
func TestCPPFrontendTemporaryFieldMethodsRejections(t *testing.T) {
	for i, source := range temporaryFieldMethodsBadSources() {
		data, diag, err := invoke(t, buildFrontend(t), source)
		if err != nil || diag != "" || len(data) == 0 {
			t.Fatal("unexpected frontend rejection", i, err, diag)
		}
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "KIR") {
			t.Fatal("unsafe temporary field call accepted", i, err)
		}
	}
}
func TestCPPFrontendTemporaryFieldMethodsResources(t *testing.T) {
	for i, source := range []string{temporaryFieldBoundedSource, temporaryFieldNativeSource} {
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
func TestCPPFrontendTemporaryFieldMethodsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(source string) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), false})
	}
	for _, source := range append([]string{temporaryFieldMethodsSource(), temporaryFieldScalarSource, temporaryFieldBoundedSource, temporaryFieldNativeSource}, temporaryFieldMethodsShapes()...) {
		add(source)
	}
	for _, source := range temporaryFieldMethodsBadSources() {
		add(source)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeControlCatalog(t)))
	t.Logf("%d temporary field-method compiler graphs", len(cases))
}

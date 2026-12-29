package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

const namedOwnerMethodBoundedSource = `class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Borrow(v:BoundedBox<int64>,n:int64):int64{return boxReadChecked(v).value+n;}Mutate(v:BoundedBox<int64>,n:int64):void{boxWriteChecked(v,n);boxWrite(this.owner,boxReadChecked(v).value);}Pass(v:BoundedBox<int64>,n:int64):BoundedBox<int64>{return v;}}
function result():int64{let p=new Host(box(2));let score=0;{let token:BoundedBox<int64>=tryBox(40);const before=p.Borrow(token,p.Read());p.Mutate(token,p.Read()+40);const after=boxReadChecked(token).value;const held=(new Host(box(0))).Pass(token,p.Read());score=before==42&&after==42&&boxReadChecked(held).value==42?42:0;}const last=tryBox(42);return score==42&&boxHas(last)&&boxReadChecked(last).value==42?42:0;}`

const namedOwnerMethodNativeSource = `import cpp {Create,Read as NativeRead,Add} from "counter";import cpp {Live,Released} from "native_stats";type Native=CppObject<"native_counter.hpp","native_fixture::Counter">;
class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Borrow(v:Native,n:int64):int64{return NativeRead(v)+n;}Mutate(v:Native,n:int64):void{Add(v,n);boxWrite(this.owner,NativeRead(v));}Pass(v:Native,n:int64):Native{return v;}}
function result():int64{const freed=Released();let p=new Host(box(2));let score=0;{let value=Create(40);const before=p.Borrow(value,p.Read());p.Mutate(value,p.Read());const after=NativeRead(value);const held=(new Host(box(0))).Pass(value,p.Read());score=before==42&&after==42&&NativeRead(held)==42?42:0;}return score==42&&Released()-freed==1&&Live()==0?42:0;}`

func TestCPPFrontendNamedOwnerMethodsShapes(t *testing.T) {
	for i, source := range namedOwnerMethodsShapes() {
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

func TestCPPFrontendNamedOwnerMethodsRejections(t *testing.T) {
	for i, source := range namedOwnerMethodsBadSources() {
		data, diag, err := invoke(t, buildFrontend(t), source)
		if err != nil || diag != "" || len(data) == 0 {
			t.Fatal("unexpected frontend rejection", i, err, diag)
		}
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "KIR") {
			t.Fatal("invalid named owner method accepted", i, err)
		}
	}
}

func TestCPPFrontendNamedOwnerMethodsResources(t *testing.T) {
	for i, source := range []string{namedOwnerMethodBoundedSource, namedOwnerMethodNativeSource} {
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

func TestCPPFrontendNamedOwnerMethodsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(source string) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), false})
	}
	for _, source := range append([]string{namedOwnerMethodsSource(), namedOwnerMethodScalarSource, namedOwnerMethodBoundedSource, namedOwnerMethodNativeSource}, namedOwnerMethodsShapes()...) {
		add(source)
	}
	for _, source := range namedOwnerMethodsBadSources() {
		add(source)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeControlCatalog(t)))
	t.Logf("%d named owner-method compiler graphs", len(cases))
}

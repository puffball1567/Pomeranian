package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

const fieldOwnerMethodBoundedSource = `class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Mix(v:Box<int64>,token:BoundedBox<int64>,n:int64):int64{boxWriteChecked(token,n);boxWrite(v,boxReadChecked(token).value);boxWrite(this.owner,boxRead(v));return this.Read();}Take(v:Box<int64>,token:BoundedBox<int64>,n:int64):BoundedBox<int64>{boxWriteChecked(token,boxRead(v));return token;}}
function result():int64{let p=new Host(box(2));let source:{owner:Box<int64>}={owner:box(0)};let score=0;{let token:BoundedBox<int64> =tryBox(0);const value=p.Mix(source.owner,token,p.Read()+40);const held=(new Host(box(0))).Take(source.owner,token,p.Read());score=value==42&&boxRead(source.owner)==42&&boxReadChecked(held).value==42?42:0;}const last=tryBox(42);return score==42&&boxHas(last)&&boxReadChecked(last).value==42?42:0;}`

const fieldOwnerMethodNativeSource = `import cpp {Create,Read as NativeRead,Add} from "counter";import cpp {Live,Released} from "native_stats";type Native=CppObject<"native_counter.hpp","native_fixture::Counter">;
class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Mix(v:Box<int64>,native:Native,n:int64):int64{Add(native,n);boxWrite(v,NativeRead(native));boxWrite(this.owner,boxRead(v));return this.Read();}Take(v:Box<int64>,native:Native,n:int64):Native{const delta=boxRead(v)-NativeRead(native);Add(native,delta);return native;}}
function result():int64{const freed=Released();let p=new Host(box(2));let source:{owner:Box<int64>}={owner:box(0)};let score=0;{let native=Create(40);const value=p.Mix(source.owner,native,p.Read());const held=(new Host(box(0))).Take(source.owner,native,p.Read());score=value==42&&boxRead(source.owner)==42&&NativeRead(held)==42?42:0;}return score==42&&Released()-freed==1&&Live()==0?42:0;}`

func TestCPPFrontendFieldOwnerMethodsShapes(t *testing.T) {
	for i, source := range fieldOwnerMethodsShapes() {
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

func TestCPPFrontendFieldOwnerMethodsRejections(t *testing.T) {
	for i, source := range fieldOwnerMethodsBadSources() {
		data, diag, err := invoke(t, buildFrontend(t), source)
		if err != nil || diag != "" || len(data) == 0 {
			t.Fatal("unexpected frontend rejection", i, err, diag)
		}
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "KIR") {
			t.Fatal("invalid projected owner method accepted", i, err)
		}
	}
}

func TestCPPFrontendFieldOwnerMethodsResources(t *testing.T) {
	for i, source := range []string{fieldOwnerMethodBoundedSource, fieldOwnerMethodNativeSource} {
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

func TestCPPFrontendFieldOwnerMethodsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(source string) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), false})
	}
	for _, source := range append([]string{fieldOwnerMethodsSource(), fieldOwnerMethodScalarSource, fieldOwnerMethodBoundedSource, fieldOwnerMethodNativeSource}, fieldOwnerMethodsShapes()...) {
		add(source)
	}
	for _, source := range fieldOwnerMethodsBadSources() {
		add(source)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeControlCatalog(t)))
	t.Logf("%d projected owner-method compiler graphs", len(cases))
}

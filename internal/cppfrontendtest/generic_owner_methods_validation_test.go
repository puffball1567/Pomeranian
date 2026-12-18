package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

const genericOwnerMethodBoundedSource = `class Host{owner:Box<int64>;
 Borrow<T>(v:BoundedBox<int64>,value:T):int64{return boxReadChecked(v).value;}
 Mutate<T>(v:BoundedBox<int64>,value:T):int64{boxWriteChecked(v,42);return boxReadChecked(v).value;}
 Take<T>(v:BoundedBox<int64>,value:T):int64{const owned=v;return boxReadChecked(owned).value;}}
function result():int64{const p=new Host(box(0));const a=p.Borrow<string>(tryBox(42),"value\0");const b=(new Host(box(0))).Mutate<int64>(tryBox(0),40);const c=p.Take<boolean>(tryBox(42),true);const last=tryBox(42);return a==42&&b==42&&c==42&&boxHas(last)&&boxReadChecked(last).value==42?42:0;}`

const genericOwnerMethodNativeSource = `import cpp {Create,Read as NativeRead,Add} from "counter";import cpp {Live,Released} from "native_stats";
type Native=CppObject<"native_counter.hpp","native_fixture::Counter">;
class Host{owner:Box<int64>;
 Borrow<T>(v:Native,value:T):int64{return NativeRead(v);}
 Mutate<T>(v:Native,value:T):int64{Add(v,2);return NativeRead(v);}
 Take<T>(v:Native,value:T):int64{const owned=v;return NativeRead(owned);}}
function result():int64{const before=Released();const p=new Host(box(0));const a=p.Borrow<string>(Create(42),"value\0");const b=(new Host(box(0))).Mutate<int64>(Create(40),40);const c=p.Take<boolean>(Create(42),true);return a==42&&b==42&&c==42&&Released()-before==3&&Live()==0?42:0;}`

func TestCPPFrontendGenericOwnerMethodsShapes(t *testing.T) {
	for i, source := range genericOwnerMethodsShapes() {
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

func TestCPPFrontendGenericOwnerMethodsRejections(t *testing.T) {
	for i, source := range genericOwnerMethodsBadSources() {
		data, diag, err := invoke(t, buildFrontend(t), source)
		if err != nil || diag != "" || len(data) == 0 {
			t.Fatal("unexpected frontend rejection", i, err, diag)
		}
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "KIR") {
			t.Fatal("invalid generic owner method accepted", i, err)
		}
	}
}

func TestCPPFrontendGenericOwnerMethodsResources(t *testing.T) {
	for i, source := range []string{genericOwnerMethodBoundedSource, genericOwnerMethodNativeSource} {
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

func TestCPPFrontendGenericOwnerMethodsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(source string) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), false})
	}
	for _, source := range append([]string{genericOwnerMethodsSource(), genericOwnerMethodScalarSource, genericOwnerMethodBoundedSource, genericOwnerMethodNativeSource}, genericOwnerMethodsShapes()...) {
		add(source)
	}
	for _, source := range genericOwnerMethodsBadSources() {
		add(source)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeControlCatalog(t)))
	t.Logf("%d generic owner-method compiler graphs", len(cases))
}

package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func borrowedInferenceBadPrograms() []string {
	return []string{
		`class H{owner:Box<int64>;Copy<T extends integer>(v:T):T{return v;}}function result():int64{let h=new H(box(0));const xs:Array<string>=["a"];xs.map(h.Copy);return 0;}`,
		`class H{owner:Box<int64>;Copy<T extends floating>(v:T):T{return v;}}function result():int64{let h=new H(box(0));const xs:[1]int64=[1];xs.map(h.Copy);return 0;}`,
		`class H{owner:Box<int64>;Index<T,I extends unsignedInteger>(v:T,i:I):T{return v;}}function result():int64{let h=new H(box(0));const xs:[1]int64=[1];xs.map(h.Index);return 0;}`,
		`class H{owner:Box<int64>;Copy<P,T=P>(v:T):T{return v;}}function result():int64{let h=new H(box(0));const xs:[1]int64=[1];xs.map(h.Copy<int8>);return 0;}`,
		`class H{owner:Box<int64>;Make<U>(v:int64):Array<U>{return [];}}function result():int64{let h=new H(box(0));const xs:[1]int64=[1];xs.map(h.Make);return 0;}`,
		`class H{owner:Box<int64>;Copy<T>(v:T):T{boxWrite(this.owner,1);return v;}}function result():int64{const h=new H(box(0));const xs:[1]int64=[1];xs.map(h.Copy);return 0;}`,
		`class H{owner:Box<int64>;Copy<T>(v:T):T{return v;}}function result():int64{const xs:[1]int64=[1];xs.map((new H(box(0))).Copy);return 0;}`,
		`class H{owner:Box<int64>;Make<T>(v:T):Box<int64>{return box(1);}}function result():int64{let h=new H(box(0));const xs:[1]int64=[1];xs.map(h.Make);return 0;}`,
		`class H{owner:Box<int64>;Copy<T>(v:T):T{return v;}}function Run<T extends comparable>(xs:Array<T>):Array<T>{let h=new H(box(0));return xs.map(h.Copy);}function result():int64{return 0;}`,
	}
}
func TestCPPFrontendBorrowedInferenceShapes(t *testing.T) {
	for i, s := range borrowedInferenceShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", sourcecompiler.Options{})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendBorrowedInferenceRejections(t *testing.T) {
	for i, s := range borrowedInferenceBadPrograms() {
		out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid inferred borrowed method accepted", i, err)
		}
	}
}
func TestCPPFrontendBorrowedInferenceCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	for _, s := range append(append([]string{borrowedInferenceSource(), borrowedInferenceScalar}, borrowedInferenceShapes()...), borrowedInferenceBadPrograms()...) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		p := filepath.Join(d, "main.kirsrc")
		_, _, err := invoke(t, buildFrontend(t), "", "--source-file", p)
		cases = append(cases, standardTextCompilerInput{p, err != nil})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d valid/invalid compiler graphs; invalid programs never execute", len(cases))
}

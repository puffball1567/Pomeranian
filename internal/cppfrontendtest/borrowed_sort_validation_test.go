package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func borrowedSortBadPrograms() []string {
	p := borrowedSortScalarHost
	return []string{
		p + `function result():int64{const method=(new SortCounter(box(0))).Compare;const xs:[2]int64=[1,2];xs.toSorted((a:int64,b:int64):uint64=>uint64(method(a,b)));return 0;}`,
		p + `function result():int64{const key=(new SortCounter(box(0))).Key;const xs:Array<int64>=[1,2];xs.toSortedBy((v:int64,i:int64):float64=>float64(key(v,i)));return 0;}`,
		p + `function result():int64{const method=(new SortCounter(box(0))).Compare;const xs:[2]int64=[1,2];xs.toSorted((a:int64,b:int64,i:int64):int64=>method(a,b)+i);return 0;}`,
		p + `function result():int64{const owner=new SortCounter(box(0));const method=owner.Compare;const xs:[2]int64=[1,2];xs.toSorted(method);return owner.calls;}`,
		p + `function result():int64{const owner=new SortCounter(box(0));const xs:[2]int64=[1,2];xs.toSorted(owner.Compare);return 0;}`,
		p + `function result():int64{const xs:[2]int64=[1,2];xs.toSorted((new SortCounter(box(0))).Compare);return 0;}`,
		p + `function Run(flag:boolean):void{const a=(new SortCounter(box(0))).Compare;const b=(new SortCounter(box(0))).Compare;const selected=flag?a:b;const xs:[2]int64=[1,2];xs.toSorted(selected);}function result():int64{Run(true);return 0;}`,
		`class C{owner:Box<int64>;Take(a:int64,b:int64):int64{const taken=this;return a+b;}}function result():int64{const f=(new C(box(0))).Take;const xs:[2]int64=[1,2];xs.toSorted(f);return 0;}`,
	}
}
func TestCPPFrontendBorrowedSortShapes(t *testing.T) {
	for i, s := range borrowedSortShapes() {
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
func TestCPPFrontendBorrowedSortRejections(t *testing.T) {
	for i, s := range borrowedSortBadPrograms() {
		out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid borrowed sort accepted", i, err)
		}
	}
}
func TestCPPFrontendBorrowedSortCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	for _, s := range append(append([]string{borrowedSortSource(), borrowedSortWidthsSource(), borrowedSortScalar}, borrowedSortShapes()...), borrowedSortBadPrograms()...) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		p := filepath.Join(d, "main.kirsrc")
		_, _, err := invoke(t, buildFrontend(t), "", "--source-file", p)
		cases = append(cases, standardTextCompilerInput{p, err != nil})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d valid/invalid compiler graphs; invalid programs never execute", len(cases))
}

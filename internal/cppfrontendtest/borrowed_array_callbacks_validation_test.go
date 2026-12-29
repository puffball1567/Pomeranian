package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func borrowedArrayBadPrograms() []string {
	p := borrowedArrayCounter
	return []string{
		p + `function result():int64{const owner=new Counter(box(0));const before=owner.Before;const xs:[1]int64=[1];const ys=xs.map(before);return owner.Read(0);}`,
		`class Counter{owner:Box<int64>;Take(n:int64):int64{const old=this;return boxRead(old.owner);}}function result():int64{const f=(new Counter(box(0))).Take;const xs:[1]int64=[1];xs.map(f);return 0;}`,
		`class Counter{owner:Box<int64>;Reset(n:int64):int64{this=new Counter(box(n));return n;}}function result():int64{const f=(new Counter(box(0))).Reset;const xs:[1]int64=[1];xs.map(f);return 0;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:Array<Box<int64>>=[box(1)];xs.map((v:int64):int64=>before(v));return 0;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:[2]int64=[1,2];xs.toSorted((a:int64,b:int64):uint64=>uint64(before(a)-b));return 0;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:[2]int64=[1,2];xs.map((n:int64):Box<int64>=>box(before(n)));return 0;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:[1]int64=[1];xs.map((n:boolean):int64=>before(n?1:0));return 0;}`,
		p + `function result():int64{const owner=new Counter(box(0));const xs:[1]int64=[1];xs.map(owner.Before);return 0;}`,
		p + `function result():int64{const xs:[1]int64=[1];xs.map((new Counter(box(0))).Before);return 0;}`,
		p + `function Bad():(n:int64)=>int64{const before=(new Counter(box(0))).Before;const f=(n:int64):int64=>before(n);return f;}function result():int64{return 0;}`,
	}
}
func TestCPPFrontendBorrowedArrayCallbacksShapes(t *testing.T) {
	for i, s := range borrowedArrayPrograms() {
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
func TestCPPFrontendBorrowedArrayCallbacksRejections(t *testing.T) {
	for i, s := range borrowedArrayBadPrograms() {
		out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid borrowed array callback accepted", i, err)
		}
	}
}
func TestCPPFrontendBorrowedArrayCallbacksCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	for _, s := range append(append([]string{borrowedArrayMatrixSource(), borrowedArrayOrderSource}, borrowedArrayPrograms()...), borrowedArrayBadPrograms()...) {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		path := filepath.Join(d, "main.kirsrc")
		_, _, err := invoke(t, buildFrontend(t), "", "--source-file", path)
		cases = append(cases, standardTextCompilerInput{path, err != nil})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d positive/invalid compiler graphs; invalid programs never executed", len(cases))
}

// This formerly rejected program now uses the dedicated synchronous transport.
func TestCPPFrontendBorrowedArrayCallbacksPromoted(t *testing.T) {
	source := optionalOwnerCell + `function result():int64{const before=Make(0).Before;const values:int64[2]=[1,2];const out=values.map((n:int64):int64=>before(n));return 0;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "0\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

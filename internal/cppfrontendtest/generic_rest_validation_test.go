package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func genericRestFrontendRejections() []string {
	var sources []string
	for _, expression := range []string{
		`Gather()`, `Gather(...[])`, `Gather(...[],...[])`,
		`Gather(1,"invalid")`, `Gather<int8>(128)`, `Gather<uint8>(-1)`,
		`Gather<int64>("invalid")`, `Gather(1,...flags)`, `Gather(...fixed,"invalid")`, `Gather(...1)`,
		`Fixed(1,"invalid")`, `Fixed(int8(1),128)`, `Fixed(...values)`,
		`Different(1)`, `Different<int64>(1,2,"invalid")`, `Gather<int64,boolean>(1)`,
		`Matches<boolean>("invalid",true)`,
	} {
		sources = append(sources, genericRestHelpers+`function result():int64{const flags:Array<boolean> = [true];const values:Array<int64> = [1];const fixed:[2]int64=[1,2];`+expression+`;return 0;}`)
	}
	for _, declaration := range []string{
		`function Sum<T extends unsignedInteger>(...values:Array<T>):T{let sum:T=uint8(0);return sum;}`,
		`function Bad<T>(n:T=1,...values:Array<T>):T{return n;}`,
		`export function Bad<T>(...values:Array<T>):Array<T>{return values;}`,
		`function Bad<T>(...values:Array<T>):Array<T>{return values;}function Bad(n:int64):int64{return n;}`,
	} {
		sources = append(sources, declaration+`function result():int64{return 0;}`)
	}
	sources = append(sources, genericRestHelpers+`function result():int64{const f:(xs:Array<int64>)=>Array<int64> = Gather;return 0;}`)
	sources = append(sources, genericRestHelpers+`function result():int64{return len(Gather<int64>(`+strings.TrimSuffix(strings.Repeat("1,", 65), ",")+`));}`)
	sources = append(sources, `function Sum<T extends unsignedInteger>(head:T,...values:Array<T>):T{return head;}function result():int64{return Sum(int64(1));}`)
	return sources
}

func genericRestCompilerCases() []compilerMemoryCase {
	cases := []compilerMemoryCase{{genericRestEffectsSource, false}, {genericRestSource(), false}}
	for _, source := range genericRestFrontendRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	return cases
}

func testGenericRestRejections(t *testing.T) {
	for i, source := range genericRestFrontendRejections() {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err == nil || len(out) != 0 {
			t.Fatal("invalid generic rest accepted", i, err)
		}
	}
	for _, source := range []string{
		genericRestHelpers + `function result():int64{let owner=box(1);return len(Gather(owner));}`,
	} {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err == nil || len(out) != 0 {
			t.Fatal("unsupported rest element storage accepted", err)
		}
	}
	for _, source := range []string{
		genericRestHelpers + `function result():int64{return len(Gather<int64>());}`,
		genericRestHelpers + `function result():int64{return len(Fixed(int8(1),2,3));}`,
		genericRestHelpers + `function result():int64{const nested:Array<int64> = [1];return len(Gather(nested));}`,
	} {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(out) == 0 {
			t.Fatal("invalid positive control", err)
		}
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
			t.Fatal("allocating rest accepted in freestanding profile")
		}
	}
	for _, count := range []int{0, 1, 64} {
		source := genericRestHelpers + `function result():int64{return len(Gather<int64>(` + strings.TrimSuffix(strings.Repeat("1,", count), ",") + `));}`
		m := floatingClassificationModule(t, source)
		if m.Entry == "" {
			t.Fatal("missing rest limit entry", fmt.Sprint(count))
		}
	}
}

func testGenericRestNestedCopy(t *testing.T) {
	m := floatingClassificationModule(t, genericRestHelpers+`function result():int64{
let original:Array<int64>=[40,2];const copies=Gather(original);
original=arrayWrite(original,0,99).value;const inner=arrayRead(copies,0).value;
assert(arrayRead(original,0).value==99);assert(arrayRead(inner,0).value==40);
return arrayRead(inner,0).value+arrayRead(inner,1).value;}`)
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
}

func testGenericRestCompilerMemory(t *testing.T) {
	cases := genericRestCompilerCases()
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d raw inputs: valid scalar/string/aggregate rest uses and ordinary inference/type/limit errors", len(cases))
}

package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendIntegerMapGenericsCLI(t *testing.T) {
	var out, diag bytes.Buffer
	err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/integer-map-generics.kirsrc"}, nil, &out, &diag)
	if err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
func TestCPPFrontendIntegerMapGenericsEffects(t *testing.T) {
	source := integerMapOperations + `import cpp {Reset,Step,Trace,Calls} from "enums";
function Evaluate(x:uint64,y:uint64):[8]uint64{Reset();const m=Put(Put(Empty<uint8,uint64>(),enumValue(Step(uint8(1))),uint64(enumValue(Step(uint8(2))))),enumValue(Step(uint8(3))),uint64(enumValue(Step(uint8(4)))));const trace=Trace();const calls=Calls();const got=Get(m,enumValue(Step(uint8(1))));const removed=Remove(m,enumValue(Step(uint8(3))));return [trace,calls,got.ok?1:0,got.value,uint64(len(removed)),Has(removed,uint8(3))?1:0,Trace(),Calls()];}function result():int64{return 42;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: discoverEnumCatalog(t)})
	checkMapNativeModes(t, enumMapKeyChecked(nativeEnumHarness(t, m)), "0 0\n", "1234 4 1 2 1 0 123413 6 0\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
}

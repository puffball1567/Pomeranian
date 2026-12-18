package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeTemporaryMutation(t *testing.T) {
	source := `import cpp {Create,Read,Add} from "counter";
import cpp {Live,Released} from "native_stats";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;
function Inspect(c:Counter):int64{Add(c,2);return Read(c);}
function result():int64{
 const before=Released();Add(Create(1),2);const observed=Inspect(Create(40));
 let i=0;while(i<2){Add(Create(i),boxRead(box(2)));i++;}
 return observed==42&&Released()-before==4&&Live()==0?42:0;
}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: nativeControlCatalog(t)})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	// This regression exercises the existing concrete native-call profile.
	if bytes.Contains(data, []byte(`"snapshotArguments"`)) {
		t.Fatal("native profile unexpectedly depends on instance snapshots")
	}
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
}

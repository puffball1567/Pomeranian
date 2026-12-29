package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendDynamicCollectionsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{dynamicCollectionSource(), false}}
	for _, body := range []string{
		`toReversed(xs,1);`, `slice(xs,0,1,2);`, `slice(xs,true);`, `slice(xs,1.0);`, `slice(xs,int32(0));`,
		`indexOf(xs);`, `lastIndexOf(xs,true);`, `includes(xs,"1");`, `indexOf(xs,1,true);`, `lastIndexOf(xs,1,uint64(0));`,
		`includes(xs,1,0,1);`, `slice<int64>(xs);`, `toReversed<int64>(xs);`, `indexOf<int64>(xs,1);`,
		`xs.length=1;`, `const f=xs.length();`, `const value=slice(xs);return value[0];`,
	} {
		cases = append(cases, compilerMemoryCase{`function result():int64{let xs:Array<int64> = [1,2];` + body + `return 0;}`, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected compiler inputs", len(cases))
}

func TestCPPFrontendDynamicCollectionsOwnership(t *testing.T) {
	helpers := `function Read(value:Box<int64>):int64{return boxRead(value);}
function Tick(value:Box<int64>):int64{boxWrite(value,boxRead(value)+1);return boxRead(value);}
function Drop(value:Box<int64>):int64{let taken=value;return boxRead(taken);}
function MakeDrop(value:Box<int64>):Array<int64>{let taken=value;return [boxRead(taken)];}
function Pair(left:Box<int64>,right:Box<int64>):int64{boxWrite(left,1);return boxRead(right);}`
	source := helpers + `
function Last():int64{let owner:Box<int64>=box(3);const xs:Array<int64> = [1,2,3];const values=slice(xs,Read(owner)-2,Drop(owner));return values.length+arrayRead(values,0).value;}
function First():int64{let owner:Box<int64>=box(7);const values=toReversed(MakeDrop(owner));return arrayRead(values,0).value;}
function result():int64{const record={length:5};return Last()+First()+record.length;}`
	cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "16\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	for _, body := range []string{
		`let owner:Box<int64>=box(1);const values=slice(xs,Drop(owner),Read(owner));return values.length;`,
		`let owner:Box<int64>=box(1);return indexOf(xs,Drop(owner),Drop(owner));`,
		`const owner:Box<int64>=box(1);return indexOf(xs,Tick(owner),Tick(owner));`,
		`let owner:Box<int64>=box(1);const view=boxRef(owner);return lastIndexOf(xs,Tick(owner),0);`,
		`let owner:Box<int64>=box(1);return indexOf(xs,Tick(owner),Tick(owner))+Tick(owner);`,
		`let owner:Box<int64>=box(1);return indexOf(xs,Pair(owner,owner),0);`,
	} {
		out, err := generateCPPImport(t, helpers+`function result():int64{const xs:Array<int64> = [1,2,3];`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid collection ownership emitted an artifact", err)
		}
	}
}

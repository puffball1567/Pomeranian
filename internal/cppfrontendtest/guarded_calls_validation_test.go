package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func guardedCallRejections() []string {
	var sources []string
	for _, body := range []string{
		`a?Hit(1):0;`, `a?1:Hit(2);`, `a&&12;`, `a||"bad";`, `a&&Hit;`, `a?Hit(1):null;`,
		`1&&Hit(1);`, `0?Hit(1):Hit(2);`, `"yes"||Hit(1);`,
		`true?Hit(1):Missing();`, `false&&Missing();`, `true||Hit("bad");`,
		`const value=a?Hit(1):Hit(2);`, `const value=a&&Hit(1);`,
		`a?Hit(1):Num(2)+1;`, `a&&(Num(1)+1);`, `a??Hit(1);`,
		`const cb=(flag:boolean):void=>flag?1:2;`, `const cb=(flag:boolean):void=>!flag;`,
		`a?(x=1):Hit(1);`, `defer a?Hit(1):Hit(2);`, `for(;false;a?Hit(1):0){}`,
		`true;`, `x+1;`, `a==b;`, `Text(1).length;`,
		strings.Repeat("a?Hit(1):", 70) + `Hit(2);`,
	} {
		sources = append(sources, guardedCallsCore+`function Check(x:int64,a:boolean,b:boolean):void{`+body+`}function result():int64{return 0;}`)
	}
	return sources
}

func testGuardedCallsRejections(t *testing.T) {
	for i, source := range guardedCallRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid guarded call", i, err)
		}
	}
	const owners = `function Consume(owner:Box<int64>):void{let taken=owner;boxRead(taken);}function Read(owner:Box<int64>):void{boxWrite(owner,boxRead(owner)+1);}`
	for _, body := range []string{
		`let owner:Box<int64>=box(1);flag&&Consume(owner);return boxRead(owner);`,
		`let owner:Box<int64>=box(1);flag?Consume(owner):Consume(owner);return boxRead(owner);`,
		`let owner:Box<int64>=box(1);const cb=(a:boolean):void=>a?Read(owner):Read(owner);cb(flag);return 0;`,
		`let owner:Box<int64>=box(1);const view=boxRef(owner);flag&&Read(owner);return refRead(view);`,
		`let changed=1;const cb=(a:boolean):void=>a?Read(box(changed)):Read(box(changed));cb(flag);return 0;`,
	} {
		out, err := generateCPPImport(t, owners+`function Check(flag:boolean):int64{`+body+`}function result():int64{return Check(true);}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("guarded call weakened ownership/capture rules", err)
		}
	}
}

func testGuardedCallsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{guardedCallsSource(), false}, {guardedCallsOwnershipSource, false}}
	for _, source := range guardedCallRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected raw frontend sources; rejected sources exit normally with status 1", len(cases))
}

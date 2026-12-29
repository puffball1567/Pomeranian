package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendBoundedBoxesRejections(t *testing.T) {
	capacity := uint32(2)
	prelude := `function change(p:BoundedBox<int64>):boolean{return boxWriteChecked(p,2);}function take(p:BoundedBox<int64>):BoundedBox<int64>{return p;}`
	for i, test := range []struct{ body, want string }{
		{`tryBox();return 0;`, "requires one scalar"}, {`tryBox(1,2);return 0;`, "requires one scalar"},
		{`const p=tryBox(1);boxWriteChecked(p,2);return 0;`, "read-only local"},
		{`const p:BoundedBox<int64>=tryBox(1);change(p);return 0;`, "read-only local"},
		{`let p:BoundedBox<int64>=tryBox(1);const q=take(p);boxHas(p);return 0;`, "used after consume"},
		{`let p:BoundedBox<int64>;return 0;`, "expected '='"},
		{`let p=tryBox(1);const r={p:p};return 0;`, "aggregate storage"},
		{`let p=tryBox(1);const r=[p];return 0;`, "array requires"},
		{`boxWriteChecked(tryBox(1),2);return 0;`, "requires a variable"},
		{`let p=tryBox(1);boxRead(p);return 0;`, "requires a Box"},
		{`let p=tryBox(1);boxRef(p);return 0;`, "boxRef requires"},
		{`let p=tryBox(1);boxWriteChecked(p,true);return 0;`, "payload mismatch"},
		{`let p:BoundedBox<uint8> = tryBox(256);return 0;`, "out of range"},
		{`const f=change;return 0;`, "ownership signature"},
		{`const p=tryBox(1);const f=():boolean=>boxHas(p);f();return 0;`, "ownership signature"},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := generateCPPImport(t, prelude+`function result():int64{`+test.body+`}`, sourcecompiler.Options{Emit: "cpp", BoxSlots: &capacity})
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("rejection=%v, want %q: %s", err, test.want, test.body)
			}
		})
	}
	out, err := generateCPPImport(t, `function result():int64{const p=tryBox(1);return 0;}`, sourcecompiler.Options{Emit: "cpp"})
	if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "boxSlots") {
		t.Fatalf("missing build capacity accepted: %v", err)
	}
}

func TestCPPFrontendBoundedBoxesCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{boundedBoxSource, false},
		{`type Byte=BoundedBox<uint8>;function pass(p:Byte):Byte{return p;}function result():int64{const p:Byte=tryBox(255);const q=pass(p);return int64(boxReadChecked(q).value);}`, false},
		{`type Bad=BoundedBox<string>;function result():int64{return 0;}`, true},
		{`function result():int64{let p=tryBox(1);boxWriteChecked(p,true);return 0;}`, true},
		{`function result():int64{const p:BoundedBox<uint8> = tryBox(256);return 0;}`, true},
	})
}

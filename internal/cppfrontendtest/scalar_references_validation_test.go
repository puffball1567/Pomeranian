package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendScalarReferencesRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prelude := `type View=Ref<int64>;function put(p:Box<int64>):void{boxWrite(p,9);}function take(p:Box<int64>):int64{const q=p;return boxRead(q);}function read(r:View):int64{const found=refRead(r);return found.value;}function both(p:Box<int64>,r:View):int64{boxWrite(p,3);return read(r);}`
	cases := []struct{ body, want string }{
		{`const r:Ref<Array<string>> =null;return 0;`, "Box requires a concrete"},
		{`const r:Ref<Box<int64> > =null;return 0;`, "Box requires a concrete"},
		{`const r=boxRef(1);return 0;`, "requires a Box variable"},
		{`const r=boxRef(box(1));return 0;`, "not a temporary or selected projection"},
		{`const r=boxRef();return 0;`, "incorrect argument count"},
		{`const p:Box<int64>=box(1);const r=boxRef(p,p);return 0;`, "incorrect argument count"},
		{`const p:Box<int64>=box(1);const r=boxRef<int64>(p);return 0;`, "not type arguments"},
		{`const r=null;return 0;`, "contextual function signature"},
		{`const r:View=null;refHas(r,r);return 0;`, "incorrect argument count"},
		{`refRead(1);return 0;`, "requires a Ref value"},
		{`const r:View=null;refEqual(r,1);return 0;`, "matching Ref payloads"},
		{`const a:Ref<int64> =null;const b:Ref<uint8> =null;refEqual(a,b);return 0;`, "matching Ref payloads"},
		{`let p:Box<int64>=box(1);let r=boxRef(p);return 0;`, "Ref locals require const"},
		{`let p:Box<int64>=box(1);const r=boxRef(p);boxWrite(p,2);return read(r);`, "live read-only reference"},
		{`let p:Box<int64>=box(1);const r=boxRef(p);put(p);return read(r);`, "live read-only reference"},
		{`let p:Box<int64>=box(1);const r=boxRef(p);return take(p);`, "live read-only reference"},
		{`let p:Box<int64>=box(1);const r=boxRef(p);const moved=p;return read(r);`, "live read-only reference"},
		{`let p:Box<int64>=box(1);const r=boxRef(p);p=box(2);return read(r);`, "live read-only reference"},
		{`let p:Box<int64>=box(1);const moved=p;return read(boxRef(p));`, "used after consume"},
		{`let p:Box<int64>=box(1);const r=boxRef(p);const copy=r;put(p);return read(copy);`, "live read-only reference"},
		{`let p:Box<int64>=box(1);return both(p,boxRef(p));`, "incompatible within one expression"},
		{`const p:Box<int64>=box(1);const r=boxRef(p);const a=[r];return 0;`, "array requires"},
		{`const p:Box<int64>=box(1);const r=boxRef(p);const a={r:r};return 0;`, "Ref fields require"},
		{`const p:Box<int64>=box(1);const r=boxRef(p);const f=read;return 0;`, "Ref function values require"},
		{`const p:Box<int64>=box(1);const r=boxRef(p);const f=():int64=>refRead(r).value;return f();`, "Ref captures require"},
		{`const p:Box<int64>=box(1);const r=boxRef(p);while(false){const moved=p;}return 0;`, "live read-only reference"},
		{`const p:Box<int64>=box(1);const r=boxRef(p);switch(1){default:put(p);return read(r);}`, "live read-only reference"},
		{`const p:Box<int64>=box(1);const r=boxRef(p);const s:View=true?r:null;put(p);return read(s);`, "live read-only reference"},
		{`const p:Box<int64>=box(1);const r=boxRef(p);r=null;return 0;`, "assignment to const"},
	}
	for i, c := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp"}, strings.NewReader(prelude+`function result():int64{`+c.body+`}`))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error=%v, want %q; output=%s", err, c.want, out)
			}
		})
	}
	for _, source := range []string{
		`function escape(p:Box<int64>):Ref<int64>{return boxRef(p);}function result():int64{return 0;}`,
		`function escape():Ref<int64>{const p:Box<int64>=box(1);return boxRef(p);}function result():int64{return 0;}`,
	} {
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "kir"}, strings.NewReader(source))
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "borrowed references cannot escape") {
			t.Fatalf("reference result escape: %v %s", err, out)
		}
	}
}

func TestCPPFrontendScalarReferencesCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{scalarReferenceSource, false},
		{`function read(r:Ref<uint64>):uint64{const n=refRead(r);return n.value;}function result():int64{const p:Box<uint64> =box(18446744073709551615);const r=boxRef(p);const empty:Ref<uint64> =null;return int64(read(r))+int64(read(empty));}`, false},
		{`function result():int64{const r=boxRef(box(1));return 0;}`, true},
		{`type Bad={r:Ref<int64>};function result():int64{return 0;}`, true},
	})
}

package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedBorrowsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prelude := `function set(p:Box<int64>,n:int64):void{boxWrite(p,n);}function forward(p:Box<int64>):void{set(p,9);}function read(p:Box<int64>):int64{return boxRead(p);}function bump(p:Box<int64>):int64{boxWrite(p,3);return read(p);}function both(a:Box<int64>,b:Box<int64>):int64{boxWrite(a,1);boxWrite(b,2);return 0;}function mixed(a:Box<int64>,b:Box<int64>):int64{boxWrite(a,1);return read(b);}function drain(p:Box<int64>):int64{const q=p;return read(q);}`
	for i, c := range []struct{ code, want string }{
		{`boxWrite();return 0;`, "exactly two arguments"},
		{`let p=box(1);boxWrite(p);return 0;`, "exactly two arguments"},
		{`let p=box(1);boxWrite(p,2,3);return 0;`, "exactly two arguments"},
		{`boxWrite(1,2);return 0;`, "requires a Box"},
		{`boxWrite(box(1),2);return 0;`, "Box variable"},
		{`let p=box(1);boxWrite(p,true);return 0;`, "payload type mismatch"},
		{`let p:Box<uint8> = box(1);boxWrite(p,256);return 0;`, "out of range"},
		{`let p=box(1);boxWrite<int64>(p,2);return 0;`, "not type arguments"},
		{`let p=box(1);const x=boxWrite(p,2);return 0;`, "void call cannot be used as a value"},
		{`const p=box(1);boxWrite(p,2);return 0;`, "read-only local"},
		{`const p:Box<int64>=box(1);set(p,2);return 0;`, "read-only local"},
		{`const p:Box<int64>=box(1);forward(p);return 0;`, "read-only local"},
		{`let p:Box<int64>=box(1);const q=p;forward(q);return 0;`, "read-only local"},
		{`let p:Box<int64>=box(1);const q=p;forward(p);return 0;`, "used after consume"},
		{`let p:Box<int64>=box(1);return both(p,p);`, "incompatible within one expression"},
		{`let p:Box<int64>=box(1);return mixed(p,p);`, "incompatible within one expression"},
		{`let p:Box<int64>=box(1);return bump(p)+read(p);`, "incompatible within one expression"},
		{`let p:Box<int64>=box(1);return read(p)+bump(p);`, "incompatible within one expression"},
		{`let p:Box<int64>=box(1);set(p,read(p)+1);return 0;`, "incompatible within one expression"},
		{`let p:Box<int64>=box(1);boxWrite(p,bump(p));return 0;`, "incompatible within one expression"},
		{`let p:Box<int64>=box(1);boxWrite(p,drain(p));return 0;`, "incompatible within one expression"},
		{`const r={p:box(1)};boxWrite(r.p,2);return 0;`, "read-only local"},
		{`const r:{p:Box<int64>}={p:box(1)};set(r.p,2);return 0;`, "read-only local"},
		{`const f=set;return 0;`, "ownership signature"},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp"}, strings.NewReader(prelude+`function result():int64{`+c.code+`}`))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("rejection=%v, want %q; output=%s", err, c.want, out)
			}
		})
	}
}

func TestCPPFrontendOwnedBorrowsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{ownedBorrowSource, false},
		{`function put(p:Box<uint64>):void{boxWrite(p,18446744073709551615);}function result():int64{let p:Box<uint64> = box(0);put(p);return int64(boxRead(p));}`, false},
		{`function result():int64{let p=box(1);boxWrite(p,true);return 0;}`, true},
		{`function result():int64{boxWrite(box(1),2);return 0;}`, true},
	})
}

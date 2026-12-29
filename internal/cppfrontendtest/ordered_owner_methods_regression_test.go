package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

// A completed mutation followed by a value read is valid with ordered binary
// operands. It must no longer be classified as a held-borrow conflict.
func TestCPPFrontendOrderedOwnerMethodRegression(t *testing.T) {
	source := ownedMethodCell + `function Change(p:Cell):int64{p.Put(1);return p.Read();}function result():int64{let p=new Cell(box(0));return Change(p)+p.Read();}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "2\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

// A projected field's completed mutation may precede a fresh value read in
// the next ordered operand; the field borrow is no longer held over that read.
func TestCPPFrontendOrderedOwnerFieldRegression(t *testing.T) {
	source := fieldOwnerMethodCell + `function result():int64{let p=Make(40);let source={owner:box(int64(0))};return p.Mutate(source.owner,p.Read()+2)+boxRead(source.owner);}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "84\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendOrderedOwnerCallRegression(t *testing.T) {
	for _, c := range []struct{ source, want string }{
		{`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Step():int64{boxWrite(this.owner,1);return 1;}Put(v:int64):void{boxWrite(this.owner,v);}}function result():int64{let p=new Cell(box(0));p.Put(p.Step()+p.Read());return p.Read();}`, "2\n"},
		{`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Step(v:int64):int64{boxWrite(this.owner,v);return v;}}function result():int64{let p=new Cell(box(0));return p.Step(p.Read())+p.Read();}`, "0\n"},
	} {
		m := standardTextModule(t, map[string]string{"main.kirsrc": c.source}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", c.want, []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}

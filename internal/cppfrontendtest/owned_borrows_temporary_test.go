package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

// Concrete fresh owners are staged for the full call, then released. Their
// mutable borrow has no surviving alias and follows the stable-call contract.
func TestCPPFrontendOwnedBorrowsFreshTemporary(t *testing.T) {
	source := `function set(p:Box<int64>,n:int64):void{boxWrite(p,n);}function put(p:Box<int64>,n:int64):int64{boxWrite(p,n);return boxRead(p);}function result():int64{set(box(1),2);return put(box(0),42);}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

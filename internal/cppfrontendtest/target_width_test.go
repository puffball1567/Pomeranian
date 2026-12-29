package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The signed word is reduced so that signed arithmetic stays within range;
// signed overflow is undefined in C++.
const targetWidthSource = `type Word=isize;type Unsigned=usize;
function Work(x:Word):Word{return (x+3)*2;}
function Evaluate(x:int64):int64{
 let w:Word=isize(x%1000000);let u:Unsigned=usize(x);let ptr:uintptr=uintptr(usize(w));
 const rows:[2]Word=[w,w+1];const info={value:w,bits:ptr};
 const cb=(v:Word):Word=>v+1;
 return int64(Work(w))+int64(u>>3)+int64(rows[1])+int64(info.bits)+int64(cb(w));
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendTargetWidthDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, targetWidthSource, func(x int64) int64 {
		w, u := int(x%1000000), uint(x)
		ptr := uintptr(uint(w))
		rows := [2]int{w, w + 1}
		work := func(v int) int { return (v + 3) * 2 }
		cb := func(v int) int { return v + 1 }
		return int64(work(w)) + int64(u>>3) + int64(rows[1]) + int64(ptr) + int64(cb(w))
	}, "--pointer-bits", strconv.Itoa(strconv.IntSize))
}

func TestCPPFrontendTargetWidthProfiles(t *testing.T) {
	frontend := buildFrontend(t)
	for _, bits := range []int{32, 64} {
		data, d, e := invoke(t, frontend, targetWidthSource, "--pointer-bits", strconv.Itoa(bits))
		if e != nil {
			t.Fatalf("%v %s", e, d)
		}
		m, e := kir.Decode(data)
		if e != nil || m.PointerBits != uint16(bits) {
			t.Fatalf("target metadata: %v", e)
		}
		found := false
		for _, f := range m.Functions {
			if f.Name == "Work" {
				found = true
				if string(f.Parameters[0].Type) != "i"+strconv.Itoa(bits) {
					t.Fatal("wrong alias width")
				}
			}
		}
		if !found {
			t.Fatal("Work missing")
		}
		source := `export function Add(x:isize,y:usize):isize{return x+isize(y);}`
		out, d, e := invoke(t, frontend, source, "--library", "--pointer-bits", strconv.Itoa(bits))
		if e != nil {
			t.Fatalf("%v %s", e, d)
		}
		lib, e := kir.Decode(out)
		if e != nil {
			t.Fatal(e)
		}
		artifact, e := kir.EmitLibrary(lib, kir.BackendCPP, "sample")
		if e != nil {
			t.Fatal(e)
		}
		for _, code := range [][]byte{artifact.Source, artifact.Header} {
			if !strings.Contains(string(code), "CHAR_BIT == "+strconv.Itoa(bits)) {
				t.Fatal("missing pointer-width guard")
			}
		}
		if bits != strconv.IntSize {
			dir := t.TempDir()
			path := filepath.Join(dir, "mismatch.cpp")
			if e := os.WriteFile(path, artifact.Header, 0600); e != nil {
				t.Fatal(e)
			}
			output, e := exec.Command("clang++", "-std=c++20", "-fsyntax-only", path).CombinedOutput()
			if e == nil || !strings.Contains(string(output), "KIR pointer-width target mismatch") {
				t.Fatalf("mismatched target not rejected: %v %s", e, output)
			}
		}
	}
	// Exercise flag forwarding and round-trip checking in the public driver API.
	out, e := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "kir", PointerBits: 32}, strings.NewReader(targetWidthSource))
	if e != nil {
		t.Fatal(e)
	}
	m, e := kir.Decode(out)
	if e != nil || m.PointerBits != 32 {
		t.Fatalf("driver target: %v", e)
	}
}

func TestCPPFrontendTargetWidthRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, args := range [][]string{nil, {"--pointer-bits", "16"}, {"--pointer-bits"}, {"--pointer-bits", "32", "--pointer-bits", "64"}} {
		out, d, e := invoke(t, frontend, targetWidthSource, args...)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid width accepted: %v", args)
		}
	}
	for _, source := range []string{`type isize=int64;function result():int64{return 0;}`, `function result():isize{return 2147483648;}`, `function result():usize{return -1;}`} {
		out, d, e := invoke(t, frontend, source, "--pointer-bits", "32")
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid target type: %s", source)
		}
	}
}

func checkTargetWidthMemory(t *testing.T, binary string) {
	t.Helper()
	checkDataModelMemory(t, binary)
	for _, bits := range []string{"32", "64"} {
		out, d, e := invoke(t, binary, targetWidthSource, "--pointer-bits", bits)
		if e != nil || len(out) == 0 || strings.Contains(d, "ERROR:") || strings.Contains(d, "runtime error:") {
			t.Fatalf("width memory: %v %s", e, d)
		}
	}
}

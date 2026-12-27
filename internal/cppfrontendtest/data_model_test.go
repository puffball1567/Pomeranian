package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

// Inputs are reduced so that signed arithmetic stays within range; signed
// overflow is undefined in C++.
const dataModelSource = `function Work(x:c_long):c_long{return (x%1000000+3)*2;}
function Evaluate(x:int64):int64{const a:c_int=c_int(x);const b:c_uint=c_uint(x);const c:c_ulong=c_ulong(x);return int64(Work(c_long(x)))+int64(a)+int64(b>>3)+int64(c>>3);}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendDataModelProfiles(t *testing.T) {
	frontend := buildFrontend(t)
	for _, model := range []string{"ilp32", "lp64", "llp64"} {
		data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "kir", DataModel: model}, strings.NewReader(dataModelSource))
		if err != nil {
			t.Fatal(err)
		}
		m, err := kir.Decode(data)
		if err != nil || m.DataModel != model {
			t.Fatalf("metadata: %v", err)
		}
		want := kir.Type("i32")
		if model == "lp64" {
			want = kir.Type("i64")
		}
		found := false
		for _, f := range m.Functions {
			if f.Name == "Work" {
				found = true
				if f.Parameters[0].Type != want {
					t.Fatal("wrong long width")
				}
			}
		}
		if !found {
			t.Fatal("missing Work")
		}
		libData, d, err := invoke(t, frontend, `export function Work(x:c_long):c_long{return x;}`, "--library", "--data-model", model)
		if err != nil {
			t.Fatalf("library: %v %s", err, d)
		}
		lib, err := kir.Decode(libData)
		if err != nil {
			t.Fatal(err)
		}
		artifact, err := kir.EmitLibrary(lib, kir.BackendCPP, "sample")
		if err != nil {
			t.Fatal(err)
		}
		for _, code := range [][]byte{artifact.Header, artifact.Source} {
			if !strings.Contains(string(code), "KIR data-model target mismatch") {
				t.Fatal("missing data model guard")
			}
		}
		// Establish compatibility independently of the generated contract.
		longBits := "32"
		if model == "lp64" {
			longBits = "64"
		}
		pointerBits := "64"
		if model == "ilp32" {
			pointerBits = "32"
		}
		probe := exec.Command("clang++", "-std=c++20", "-x", "c++", "-fsyntax-only", "-")
		probe.Stdin = strings.NewReader("#include <climits>\nstatic_assert(sizeof(int)*CHAR_BIT==32 && sizeof(long)*CHAR_BIT==" + longBits + " && sizeof(void*)*CHAR_BIT==" + pointerBits + ");")
		compatible := probe.Run() == nil
		compile := exec.Command("clang++", "-std=c++20", "-x", "c++", "-fsyntax-only", "-")
		compile.Stdin = strings.NewReader(string(artifact.Header))
		output, err := compile.CombinedOutput()
		if compatible && err != nil {
			t.Fatalf("compatible header: %v %s", err, output)
		}
		if !compatible && (err == nil || !strings.Contains(string(output), "target mismatch")) {
			t.Fatalf("incompatible header accepted: %v %s", err, output)
		}
	}
	for _, args := range [][]string{nil, {"--data-model", "unknown"}, {"--data-model", "lp64", "--pointer-bits", "32"}, {"--data-model", "ilp32", "--pointer-bits", "64"}, {"--data-model", "lp64", "--data-model", "lp64"}} {
		out, d, err := invoke(t, frontend, dataModelSource, args...)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("bad profile accepted: %v", args)
		}
	}
}

func TestCPPFrontendDataModelDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, dataModelSource, func(x int64) int64 { return (x%1000000+3)*2 + int64(int32(x)) + int64(uint32(x)>>3) + int64(uint64(x)>>3) }, "--data-model", "lp64")
}

func checkDataModelMemory(t *testing.T, binary string) {
	t.Helper()
	for _, model := range []string{"ilp32", "lp64", "llp64"} {
		out, d, err := invoke(t, binary, dataModelSource, "--data-model", model)
		if err != nil || len(out) == 0 || strings.Contains(d, "ERROR:") || strings.Contains(d, "runtime error:") {
			t.Fatalf("model memory: %v %s", err, d)
		}
	}
}

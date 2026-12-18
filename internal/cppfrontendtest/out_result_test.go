package cppfrontendtest

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func checkOutFixtures(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/out_result.c", "testdata/out_result.cpp")
}

func checkOutFixtureUnits(t *testing.T, cUnit, cppUnit string) {
	t.Helper()
	for _, unit := range []struct{ path, standard string }{{cUnit, "-std=c11"}, {cppUnit, "-std=c++20"}} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		data, err := exec.CommandContext(ctx, os.Getenv("KIR_KOICHIRO"), "--format=json", unit.path, "--", unit.standard, "-Itestdata").Output()
		cancel()
		if err != nil {
			t.Fatalf("output fixture Koichiro: %v %s", err, data)
		}
		var report struct {
			Version  int               `json:"version"`
			Tool     string            `json:"tool"`
			Findings []json.RawMessage `json:"findings"`
			Coverage struct {
				UnsafeVouches []json.RawMessage `json:"unsafeVouches"`
			} `json:"coverage"`
		}
		if err = json.Unmarshal(data, &report); err != nil || report.Version != 1 || report.Tool != "koichiro" || report.Findings == nil || len(report.Findings) != 0 || len(report.Coverage.UnsafeVouches) != 0 {
			t.Fatalf("output fixture findings: %s", data)
		}
	}
}

func TestCPPFrontendOutResultDifferential(t *testing.T) {
	checkOutFixtures(t)
	data, err := generateCPPImport(t, outResultSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, outResultBindings())})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing Evaluate")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x)std::cout<<"+symbol+"(x)<<'\\n';}\n")...)
	dir := t.TempDir()
	path := filepath.Join(dir, "program.cpp")
	if err = os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807, -2147483648, 2147483647, -32768, 32767, -128, 127, 255, 65535, 4294967295}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		var sum uint64
		for _, v := range []uint64{uint64(int8(x)), uint64(int16(x)), uint64(int32(x)), uint64(x), uint64(uint8(x)), uint64(uint16(x)), uint64(uint32(x)), uint64(x)} {
			sum += 8 * v
		}
		sum += 4 * uint64(x)
		var bytes [8]byte
		binary.LittleEndian.PutUint64(bytes[:], uint64(x))
		for _, b := range bytes {
			sum += 2 * uint64(b)
		}
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/out_result.c", "testdata/out_result.cpp", input.String(), want.String())
	t.Log("212 inputs matched handwritten Go in five modes; all eight integer widths, C/C++ scalar and buffer outputs, partial/unwritten results, 0/4096 capacities, copies and call order")
}

func TestCPPFrontendOutResultCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, outResultBindings()), outResultSource())
}

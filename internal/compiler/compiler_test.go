package compiler

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
)

func TestP0DifferentialExecution(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("P0 target baseline is linux/amd64")
	}
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}

	for _, name := range []string{"p0_core", "p0_import", "p0_minmax", "p0_scalars", "p0_switch"} {
		t.Run(name, func(t *testing.T) {
			result := runDifferentialFixture(t, name, "P0")
			if name == "p0_scalars" && (!bytes.Contains(result.NimSource, []byte("{.nimcall.}")) || bytes.Contains(result.NimSource, []byte("{.closure.}"))) {
				t.Fatalf("noncapturing local function did not lower to an environment-free nimcall proc:\n%s", result.NimSource)
			}
			if name == "p0_scalars" && (!bytes.Contains(result.NimSource, []byte("18446744073709551615'u64")) || !bytes.Contains(result.NimSource, []byte("Input: uint64"))) {
				t.Fatalf("unsigned literals or mutable parameters are not lowered with explicit Nim semantics:\n%s", result.NimSource)
			}
		})
	}
}

func TestP0ArrayRangeLowering(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p0_array_range", "P0")
	if !bytes.Contains(result.NimSource, []byte("in 0 ..< 3:")) ||
		!bytes.Contains(result.NimSource, []byte("in 0 ..< 0:")) {
		t.Fatalf("generated source is missing statically bounded fixed-array range lowering:\n%s", result.NimSource)
	}
}

func TestP0ArrayRangeGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_array_range")
}

func TestP0StringRangeDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p0_string_range", "P0")
	if !bytes.Contains(result.NimSource, []byte("goStringRunes(")) ||
		!bytes.Contains(result.NimSource, []byte("yield 0xfffd'i32")) {
		t.Fatalf("generated source is missing exact Go UTF-8 range lowering:\n%s", result.NimSource)
	}
}

func TestP0StringRangeGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_string_range")
}

func TestP0StringSliceDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p0_string_slice", "P0")
	if !bytes.Contains(result.NimSource, []byte("sliceGoString(")) ||
		!bytes.Contains(result.NimSource, []byte("sliceGoStringHighDefault(")) ||
		!bytes.Contains(result.NimSource, []byte("result[index] = value[first + index]")) {
		t.Fatalf("generated source is missing raw-byte string slice lowering:\n%s", result.NimSource)
	}
}

func TestP0StringSliceGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_string_slice")
}

func TestP0StringSliceBoundsFailures(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result, diagnostics := CompileDir(filepath.Join("testdata", "p0_string_slice"))
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	temp := t.TempDir()
	nimPath := filepath.Join(temp, "bounds.nim")
	source := append([]byte(nil), result.NimSource...)
	source = append(source, []byte(`
when isMainModule:
  var caught = 0
  try:
    discard g496e76616c69644c6f7748696768("abc", 2'i32, 1'i32)
  except IndexDefect:
    inc caught
  try:
    discard g496e76616c69644e65676174697665("abc", -1'i32, 1'i32)
  except IndexDefect:
    inc caught
  try:
    discard g496e76616c6964486967684c656e677468("abc", 0'i32, 4'i32)
  except IndexDefect:
    inc caught
  echo caught
`)...)
	if err := os.WriteFile(nimPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(temp, "bounds")
	build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off",
		"--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("string-slice bounds fixture did not compile: %v\n%s", err, output)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil || strings.TrimSpace(string(output)) != "3" {
		t.Fatalf("string-slice bounds result = %v, output %q; want three bounds failures", err, output)
	}
}

func TestP0StringIndexDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p0_string_index", "P0")
	if !bytes.Contains(result.NimSource, []byte("indexGoString(")) ||
		!bytes.Contains(result.NimSource, []byte("return uint8(ord(value[offset]))")) {
		t.Fatalf("generated source is missing raw-byte string index lowering:\n%s", result.NimSource)
	}
}

func TestP0StringIndexGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_string_index")
}

func TestP0StringIndexBoundsFailures(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result, diagnostics := CompileDir(filepath.Join("testdata", "p0_string_index"))
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	temp := t.TempDir()
	nimPath := filepath.Join(temp, "bounds.nim")
	source := append([]byte(nil), result.NimSource...)
	source = append(source, []byte(`
when isMainModule:
  var caught = 0
  try:
    discard g496e76616c69644e65676174697665("abc", -1'i32)
  except IndexDefect:
    inc caught
  try:
    discard g496e76616c69644c656e677468("abc", 3'i32)
  except IndexDefect:
    inc caught
  echo caught
`)...)
	if err := os.WriteFile(nimPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(temp, "bounds")
	build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off",
		"--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("string-index bounds fixture did not compile: %v\n%s", err, output)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil || strings.TrimSpace(string(output)) != "2" {
		t.Fatalf("string-index bounds result = %v, output %q; want two bounds failures", err, output)
	}
}

func TestP0StringLengthDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p0_string_len", "P0")
	if !bytes.Contains(result.NimSource, []byte("lenGoString(")) ||
		!bytes.Contains(result.NimSource, []byte("proc lenGoString(value: string): int = value.len")) {
		t.Fatalf("generated source is missing byte-length string lowering:\n%s", result.NimSource)
	}
}

func TestP0StringLengthGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_string_len")
}

func TestP0RuneLiteralDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p0_rune_literal", "P0")
	for _, want := range [][]byte{
		[]byte("30028'i32"),
		[]byte("1114111'i32"),
		[]byte("g436f6465 = int32"),
	} {
		if !bytes.Contains(result.NimSource, want) {
			t.Fatalf("generated source is missing rune integer lowering %q:\n%s", want, result.NimSource)
		}
	}
}

func TestP0RuneLiteralGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_rune_literal")
}

func TestP0IotaDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p0_iota", "P0")
	for _, want := range [][]byte{
		[]byte("g53686966746564: uint32 = 4'u32"),
		[]byte("g52756e6e696e67: g5374617465 = 11'u16"),
	} {
		if !bytes.Contains(result.NimSource, want) {
			t.Fatalf("generated source is missing iota constant folding %q:\n%s", want, result.NimSource)
		}
	}
	if bytes.Contains(result.NimSource, []byte("g696f7461:")) {
		t.Fatalf("generated source contains an unresolved iota identifier:\n%s", result.NimSource)
	}
}

func TestP0IotaGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_iota")
}

func TestP0LabeledBreakDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p0_labeled_break", "P0")
	if !bytes.Contains(result.NimSource, []byte("break goLoop1")) ||
		!bytes.Contains(result.NimSource, []byte("break goSwitch")) {
		t.Fatalf("generated source is missing labeled break targets:\n%s", result.NimSource)
	}
}

func TestP0LabeledBreakGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_labeled_break")
}

func TestP0LabeledContinueDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p0_labeled_continue", "P0")
	if !bytes.Contains(result.NimSource, []byte("break goContinue1")) ||
		!bytes.Contains(result.NimSource, []byte("block goContinue")) {
		t.Fatalf("generated source is missing labeled continue targets:\n%s", result.NimSource)
	}
}

func TestP0LabeledContinueGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_labeled_continue")
}

func TestP1FixedWidthIntegerEnumDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_integer_enum", "P1")
	for _, want := range [][]byte{
		[]byte("g537461747573 = int16"),
		[]byte("g5374617475734661696c6564: g537461747573 = -2'i16"),
		[]byte("g576972654d6178696d756d: g57697265436f6465 = 65535'u16"),
		[]byte("GoMap[g537461747573, uint32]"),
	} {
		if !bytes.Contains(result.NimSource, want) {
			t.Fatalf("generated source is missing fixed-width integer-enum lowering %q:\n%s", want, result.NimSource)
		}
	}
}

func TestP1FixedWidthIntegerEnumGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_integer_enum")
}

func TestP0IntegerToStringDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p0_integer_string", "P0")
	for _, want := range [][]byte{
		[]byte("proc goStringFromInteger[T: SomeInteger]"),
		[]byte("code = 0xfffd'u64"),
		[]byte("goStringFromInteger("),
	} {
		if !bytes.Contains(result.NimSource, want) {
			t.Fatalf("generated source is missing integer-to-string lowering %q:\n%s", want, result.NimSource)
		}
	}
}

func TestP0IntegerToStringGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_integer_string")
}

func TestP1ByteSliceToStringDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_byte_slice_string", "P1")
	if !bytes.Contains(result.NimSource, []byte("stringGoSlice(")) ||
		!bytes.Contains(result.NimSource, []byte("result[index] = char(value.storage.data[value.start + index])")) {
		t.Fatalf("generated source is missing byte-slice-to-string copy lowering:\n%s", result.NimSource)
	}
}

func TestP1ByteSliceToStringGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_byte_slice_string")
}

func TestP1RuneSliceToStringDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_rune_slice_string", "P1")
	if !bytes.Contains(result.NimSource, []byte("stringGoRuneSlice(")) ||
		!bytes.Contains(result.NimSource, []byte("makeGoSlice[int32](")) {
		t.Fatalf("generated source is missing rune-slice-to-string lowering:\n%s", result.NimSource)
	}
}

func TestP1RuneSliceToStringGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_rune_slice_string")
}

func TestP1ByteSliceDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_bytes", "P1")
	if !bytes.Contains(result.NimSource, []byte("cloneGoSlice(")) || !bytes.Contains(result.NimSource, []byte("move(")) || !bytes.Contains(result.NimSource, []byte("clearGoSlice(")) {
		t.Fatalf("generated P1 source is missing copy, transfer, or clear lowering:\n%s", result.NimSource)
	}
	for _, expected := range [][]byte{[]byte("policy-annotated byte slices"), []byte("P1 byte-slice alias/copy and two/three-index slicing adapters")} {
		if !bytes.Contains(result.ProfileJSON, expected) {
			t.Fatalf("P1 profile is missing %q:\n%s", expected, result.ProfileJSON)
		}
	}
}

func TestP1ByteSliceGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_bytes")
}

func TestP1ByteSliceFullSliceDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_slice_full", "P1")
	if !bytes.Contains(result.NimSource, []byte("sliceGoFull(")) ||
		!bytes.Contains(result.NimSource, []byte("sliceGoHighDefault(")) {
		t.Fatalf("generated source is missing full-slice or single-evaluation default-bound lowering:\n%s", result.NimSource)
	}
}

func TestP1ByteSliceFullSliceGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_slice_full")
}

func TestP1ByteSliceFullSliceBoundsFailures(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result, diagnostics := CompileDir(filepath.Join("testdata", "p1_slice_full"))
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	temp := t.TempDir()
	nimPath := filepath.Join(temp, "bounds.nim")
	source := append([]byte(nil), result.NimSource...)
	source = append(source, []byte(`
when isMainModule:
  var caught = 0
  try:
    discard g496e76616c69644c6f7748696768(2'i32, 1'i32, 3'i32)
  except IndexDefect:
    inc caught
  try:
    discard g496e76616c6964486967684d6178(0'i32, 3'i32, 2'i32)
  except IndexDefect:
    inc caught
  try:
    discard g496e76616c69644d61784361706163697479(0'i32, 2'i32, 4'i32)
  except IndexDefect:
    inc caught
  echo caught
`)...)
	if err := os.WriteFile(nimPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(temp, "bounds")
	build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off",
		"--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("full-slice bounds fixture did not compile: %v\n%s", err, output)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil || strings.TrimSpace(string(output)) != "3" {
		t.Fatalf("full-slice bounds result = %v, output %q; want three bounds failures", err, output)
	}
}

func TestP1ByteSliceCompositeLiteralDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_slice_literal", "P1")
	if !bytes.Contains(result.NimSource, []byte("makeGoSlice[uint8](4)")) ||
		!bytes.Contains(result.NimSource, []byte("(block:\n")) {
		t.Fatalf("generated source is missing ordered byte-slice literal lowering:\n%s", result.NimSource)
	}
	if !bytes.Contains(result.ProfileJSON, []byte("P1 byte-slice composite literals")) {
		t.Fatalf("P1 profile is missing byte-slice literal mapping:\n%s", result.ProfileJSON)
	}
}

func TestP1ByteSliceCompositeLiteralGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_slice_literal")
}

func TestP1ScalarABIDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runDifferentialFixture(t, "p1_abi", "P1")
}

func TestP1OpaqueHandleWorkloadDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runDifferentialFixture(t, "p1_handle", "P1")
}

func TestP1HandleGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_handle")
}

func TestP1ScalarMapDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_map", "P1")
	for _, lowering := range [][]byte{[]byte("cloneGoMap("), []byte("move("), []byte("lookupGoMap("), []byte("deleteGoMap("), []byte("clearGoMap("), []byte("pairsGoMap("), []byte("float64(8)")} {
		if !bytes.Contains(result.NimSource, lowering) {
			t.Fatalf("generated map source is missing %q lowering:\n%s", lowering, result.NimSource)
		}
	}
	runGeneratedSafety(t, "p1_map")
}

func TestP1NamedCollectionDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_named_collections", "P1")
	for _, lowering := range [][]byte{[]byte("clearGoSlice("), []byte("clearGoMap("), []byte("cloneGoSlice("), []byte("cloneGoMap("), []byte("lookupGoMap("), []byte("pairsGoMap(")} {
		if !bytes.Contains(result.NimSource, lowering) {
			t.Fatalf("generated named-collection source is missing %q lowering:\n%s", lowering, result.NimSource)
		}
	}
}

func TestP1NamedCollectionGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_named_collections")
}

func TestP1ArrayConversionDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_array_conversion", "P1")
	if !bytes.Contains(result.NimSource, []byte("copyGoSliceToArray[2, uint8](")) || !bytes.Contains(result.NimSource, []byte("copyGoSliceToArray[0, uint8](")) || !bytes.Contains(result.NimSource, []byte("viewGoSliceAsArray[2, uint8](")) || !bytes.Contains(result.NimSource, []byte("viewGoSliceAsArray[0, uint8](")) {
		t.Fatalf("generated source is missing slice-to-array copy/view lowering:\n%s", result.NimSource)
	}
}

func TestP1ArrayConversionShortViewFails(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result, diagnostics := CompileDir(filepath.Join("testdata", "p1_array_conversion"))
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	temp := t.TempDir()
	nimPath := filepath.Join(temp, "short_view.nim")
	source := append([]byte(nil), result.NimSource...)
	source = append(source, []byte("\nwhen isMainModule:\n  discard g53686f727456696577(makeGoSlice[uint8](2))\n")...)
	if err := os.WriteFile(nimPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(temp, "short_view")
	build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off", "--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("short-view fixture did not compile: %v\n%s", err, output)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err == nil || !strings.Contains(string(output), "Go slice-to-array pointer conversion requires sufficient length") {
		t.Fatalf("short generated view conversion = %v, output %q", err, output)
	}
}

func TestP1ArrayConversionGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_array_conversion")
}

func TestP1ArrayRangeDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_array_range", "P1")
	if !bytes.Contains(result.NimSource, []byte("in 0 ..< 3:")) ||
		!bytes.Contains(result.NimSource, []byte("GoArrayView[3, uint8]")) {
		t.Fatalf("generated source is missing statically bounded pointer-array range lowering:\n%s", result.NimSource)
	}
}

func TestP1ArrayRangeGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_array_range")
}

func TestP1ByteSliceRangeDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_slice_range", "P1")
	if !bytes.Contains(result.NimSource, []byte("lenGoSlice(")) ||
		!bytes.Contains(result.NimSource, []byte("in 0 ..< goTmp")) {
		t.Fatalf("generated source is missing snapshotted byte-slice range lowering:\n%s", result.NimSource)
	}
}

func TestP1ByteSliceRangeGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_slice_range")
}

func TestP1ByteSliceCopyDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_slice_copy", "P1")
	if !bytes.Contains(result.NimSource, []byte("copyGoSlice(")) ||
		!bytes.Contains(result.NimSource, []byte("copyGoString(")) ||
		!bytes.Contains(result.NimSource, []byte("destination.start > source.start")) {
		t.Fatalf("generated source is missing overlap-safe byte-slice copy lowering:\n%s", result.NimSource)
	}
}

func TestP1ByteSliceCopyGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_slice_copy")
}

func TestP1ByteSliceAppendDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_slice_append", "P1")
	if !bytes.Contains(result.NimSource, []byte("appendGoSlice(")) ||
		!bytes.Contains(result.NimSource, []byte("newLength <= value.capacity")) {
		t.Fatalf("generated source is missing byte-slice append lowering:\n%s", result.NimSource)
	}
}

func TestP1ByteSliceAppendGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_slice_append")
}

func TestP1ByteSliceSpreadAppendDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_slice_append_spread", "P1")
	if !bytes.Contains(result.NimSource, []byte("appendGoSliceSpread(")) ||
		!bytes.Contains(result.NimSource, []byte("destinationStart > source.start")) {
		t.Fatalf("generated source is missing overlap-safe spread append lowering:\n%s", result.NimSource)
	}
}

func TestP1ByteSliceSpreadAppendGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_slice_append_spread")
}

func TestP1ByteSliceStringAppendDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result := runDifferentialFixture(t, "p1_slice_append_string", "P1")
	if !bytes.Contains(result.NimSource, []byte("appendGoStringSpread(")) ||
		!bytes.Contains(result.NimSource, []byte("uint8(ord(source[index]))")) {
		t.Fatalf("generated source is missing raw-byte string append lowering:\n%s", result.NimSource)
	}
}

func TestP1ByteSliceStringAppendGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p1_slice_append_string")
}

func TestP1ArrayConversionShortSliceFails(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result, diagnostics := CompileDir(filepath.Join("testdata", "p1_array_conversion"))
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	temp := t.TempDir()
	nimPath := filepath.Join(temp, "short_copy.nim")
	source := append([]byte(nil), result.NimSource...)
	source = append(source, []byte("\nwhen isMainModule:\n  discard g53686f7274436f7079(makeGoSlice[uint8](2))\n")...)
	if err := os.WriteFile(nimPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(temp, "short_copy")
	build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off", "--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("short-copy fixture did not compile: %v\n%s", err, output)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err == nil || !strings.Contains(string(output), "Go slice-to-array conversion requires sufficient length") {
		t.Fatalf("short generated conversion = %v, output %q", err, output)
	}
}

func TestP0ImportGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_import")
}

func TestP0ScalarGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_scalars")
}

func TestP0MinMaxGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_minmax")
}

func TestP0SwitchGeneratedNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	runGeneratedSafety(t, "p0_switch")
}

func TestP1MapFailureContracts(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result, diagnostics := CompileDir(filepath.Join("testdata", "p1_map"))
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	for _, test := range []struct {
		name   string
		call   string
		reason string
	}{
		{"nil_write", "g4e696c5772697465()", "assignment to nil Go map"},
	} {
		t.Run(test.name, func(t *testing.T) {
			temp := t.TempDir()
			nimPath := filepath.Join(temp, "failure.nim")
			source := append([]byte(nil), result.NimSource...)
			source = append(source, []byte("\nwhen isMainModule:\n  "+test.call+"\n")...)
			if err := os.WriteFile(nimPath, source, 0o600); err != nil {
				t.Fatal(err)
			}
			binary := filepath.Join(temp, "failure")
			build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off",
				"--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
			if output, err := build.CombinedOutput(); err != nil {
				t.Fatalf("generated failure fixture did not compile: %v\n%s", err, output)
			}
			output, err := exec.Command(binary).CombinedOutput()
			if err == nil || !strings.Contains(string(output), test.reason) {
				t.Fatalf("generated failure = %v, output %q; want failure containing %q", err, output, test.reason)
			}
		})
	}
}

func TestP1RejectsUnsafeMapRangeBodies(t *testing.T) {
	_, diagnostics := CompileDir(filepath.Join("testdata", "p1_reject_map_range"))
	if len(diagnostics) == 0 {
		t.Fatal("CompileDir accepted unsafe P1 map range bodies")
	}
	formatted := formatDiagnostics(diagnostics)
	for _, reason := range []string{
		"P1 map range body must not mutate a map",
		"P1 map range body cannot call functions because aliases may mutate the iterated map",
	} {
		if !strings.Contains(formatted, "input.go:") || !strings.Contains(formatted, reason) {
			t.Fatalf("diagnostics = %q, want source position and %q", formatted, reason)
		}
	}
}

func TestP1RejectsExposedSliceRangeIndex(t *testing.T) {
	_, diagnostics := CompileDir(filepath.Join("testdata", "p1_reject_slice_range_index"))
	formatted := formatDiagnostics(diagnostics)
	for _, want := range []string{
		"byte-slice range index has machine type int outside the current profile; use _",
		"byte-slice range currently requires an identifier value target",
	} {
		if len(diagnostics) == 0 || !strings.Contains(formatted, "input.go:") || !strings.Contains(formatted, want) {
			t.Fatalf("diagnostics = %q, want source position and %q", formatted, want)
		}
	}
}

func TestP1RejectsNonByteSourceSliceCopy(t *testing.T) {
	_, diagnostics := CompileDir(filepath.Join("testdata", "p1_reject_slice_copy"))
	formatted := formatDiagnostics(diagnostics)
	want := "different element types byte and uint16"
	if len(diagnostics) == 0 || !strings.Contains(formatted, "input.go:") || !strings.Contains(formatted, want) {
		t.Fatalf("diagnostics = %q, want source position and %q", formatted, want)
	}
}

func runGeneratedSafety(t *testing.T, name string) {
	t.Helper()
	result, diagnostics := CompileDir(filepath.Join("testdata", name))
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	temp := t.TempDir()
	nimPath := filepath.Join(temp, "safety.nim")
	source := append([]byte(nil), result.NimSource...)
	source = append(source, []byte("\nwhen isMainModule:\n  echo g526573756c74()\n")...)
	if err := os.WriteFile(nimPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Run("Valgrind", func(t *testing.T) {
		if _, err := exec.LookPath("valgrind"); err != nil {
			t.Skip("Valgrind is not installed")
		}
		binary := filepath.Join(temp, "valgrind_target")
		build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off",
			"--nimcache:"+filepath.Join(temp, "nimcache_valgrind"), "--out:"+binary, nimPath)
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind target failed to build: %v\n%s", err, output)
		}
		check := exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=definite", binary)
		if output, err := check.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind rejected generated %s artifact: %v\n%s", name, err, output)
		}
	})
	t.Run("ASan", func(t *testing.T) {
		if _, err := exec.LookPath("gcc"); err != nil {
			t.Skip("GCC AddressSanitizer is not available")
		}
		binary := filepath.Join(temp, "asan_target")
		build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off",
			"--passC:-fsanitize=address", "--passL:-fsanitize=address",
			"--nimcache:"+filepath.Join(temp, "nimcache_asan"), "--out:"+binary, nimPath)
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("ASan target failed to build: %v\n%s", err, output)
		}
		asan := exec.Command(binary)
		asan.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1")
		if output, err := asan.CombinedOutput(); err != nil {
			t.Fatalf("ASan rejected generated %s artifact: %v\n%s", name, err, output)
		}
	})
	t.Run("LSan", func(t *testing.T) {
		if os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
			t.Skip("LSan is separated from the instrumentation run")
		}
		if _, err := exec.LookPath("clang"); err != nil {
			t.Skip("Clang LeakSanitizer is not available")
		}
		binary := filepath.Join(temp, "lsan_target")
		build := exec.Command("nim", "c", "--cc:clang", "--mm:arc", "--hints:off", "--warnings:off",
			"--passC:-fsanitize=leak", "--passL:-fsanitize=leak", "--passC:-fno-pie", "--passL:-no-pie",
			"--nimcache:"+filepath.Join(temp, "nimcache_lsan"), "--out:"+binary, nimPath)
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("LSan target failed to build: %v\n%s", err, output)
		}
		logPrefix := filepath.Join(temp, "lsan-report")
		if detail, err := runLeakSanitizer(binary, logPrefix); err != nil {
			if strings.Contains(string(detail), "LeakSanitizer does not work under ptrace") {
				t.Skipf("LSan does not work under ptrace for %s", name)
			}
			t.Fatalf("LSan rejected generated %s artifact: %v\n%s", name, err, detail)
		}
	})
	t.Run("UBSan", func(t *testing.T) {
		if _, err := exec.LookPath("clang"); err != nil {
			t.Skip("Clang UndefinedBehaviorSanitizer is not available")
		}
		binary := filepath.Join(temp, "ubsan_target")
		build := exec.Command("nim", "c", "--cc:clang", "--mm:arc", "--hints:off", "--warnings:off",
			"--passC:-fsanitize=undefined", "--passC:-fno-sanitize-recover=all", "--passC:-fno-omit-frame-pointer",
			"--passL:-fsanitize=undefined", "--nimcache:"+filepath.Join(temp, "nimcache_ubsan"), "--out:"+binary, nimPath)
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("UBSan target failed to build: %v\n%s", err, output)
		}
		ubsan := exec.Command(binary)
		ubsan.Env = append(os.Environ(), "UBSAN_OPTIONS=halt_on_error=1:print_stacktrace=1")
		if output, err := ubsan.CombinedOutput(); err != nil {
			t.Fatalf("UBSan rejected generated %s artifact: %v\n%s", name, err, output)
		}
	})
}

func sanitizerLogFiles(prefix string) []string {
	paths, _ := filepath.Glob(prefix + ".*")
	return paths
}

func runLeakSanitizer(binary, logPrefix string) ([]byte, error) {
	var lastOutput []byte
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		command := exec.Command(binary)
		options := "LSAN_OPTIONS=exitcode=23:verbosity=2:log_threads=1"
		if attempt == 0 {
			options += ":log_path=" + logPrefix
		}
		command.Env = append(os.Environ(), options)
		output, err := command.CombinedOutput()
		detail := append([]byte(nil), output...)
		for _, path := range sanitizerLogFiles(logPrefix) {
			if report, readErr := os.ReadFile(path); readErr == nil {
				detail = append(detail, report...)
			}
		}
		if err == nil || len(detail) != 0 {
			return detail, err
		}
		lastOutput, lastErr = detail, err
	}
	return lastOutput, lastErr
}

func TestP1GeneratedOwnershipDifferential(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("P1 target baseline is linux/amd64")
	}
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	fixture := filepath.Join("..", "ownership", "testdata", "tree")
	goTest := exec.Command("go", "test", "./"+filepath.ToSlash(fixture))
	goTest.Env = append(os.Environ(), "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
	if output, err := goTest.CombinedOutput(); err != nil {
		t.Fatalf("P1 Go baseline failed: %v\n%s", err, output)
	}
	result, diagnostics := CompileDir(fixture)
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if !bytes.Contains(result.ProfileJSON, []byte(`"profile": "P1"`)) ||
		!bytes.Contains(result.ProfileJSON, []byte(`Document.Root`)) {
		t.Fatalf("P1 profile report is incomplete:\n%s", result.ProfileJSON)
	}
	temp := t.TempDir()
	nimPath := filepath.Join(temp, "tree.nim")
	source := append([]byte(nil), result.NimSource...)
	source = append(source, []byte("\nwhen isMainModule:\n  echo g526573756c74()\n")...)
	if err := os.WriteFile(nimPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(temp, "tree")
	build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off", "--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("generated P1 Nim failed to compile: %v\n%s\n--- generated source ---\n%s", err, output, source)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("generated P1 native artifact failed: %v\n%s", err, output)
	}
	oracle, err := os.ReadFile(filepath.Join(fixture, "oracle.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(output)) != strings.TrimSpace(string(oracle)) {
		t.Fatalf("generated P1 result = %q, oracle = %q", output, oracle)
	}
	if _, err := exec.LookPath("valgrind"); err == nil {
		valgrind := exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=definite", binary)
		if output, err := valgrind.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind rejected generated P1 artifact: %v\n%s", err, output)
		}
	}
	if _, err := os.Stat("/usr/lib/gcc/x86_64-linux-gnu/11/libasan.so"); err == nil {
		asanBinary := filepath.Join(temp, "tree_asan")
		asanBuild := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off",
			"--passC:-fsanitize=address", "--passL:-fsanitize=address",
			"--nimcache:"+filepath.Join(temp, "nimcache_asan"), "--out:"+asanBinary, nimPath)
		if output, err := asanBuild.CombinedOutput(); err != nil {
			t.Fatalf("generated P1 ASan build failed: %v\n%s", err, output)
		}
		asanRun := exec.Command(asanBinary)
		asanRun.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1")
		if output, err := asanRun.CombinedOutput(); err != nil {
			t.Fatalf("ASan rejected generated P1 artifact: %v\n%s", err, output)
		}
	}
}

func TestP1CompilerRejectsOwnershipViolations(t *testing.T) {
	for _, test := range []struct {
		name   string
		reason string
	}{
		{"cycle", "strong ownership cycle:"},
		{"missing", "has no ownership policy"},
		{"foreign_retain", "may retain borrowed parameter"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := filepath.Join("..", "ownership", "testdata", test.name)
			_, diagnostics := CompileDir(fixture)
			if len(diagnostics) == 0 {
				t.Fatal("CompileDir accepted invalid P1 ownership")
			}
			text := formatDiagnostics(diagnostics)
			if !strings.Contains(text, ".go:") || !strings.Contains(text, test.reason) {
				t.Fatalf("diagnostics = %q, want source position and %q", text, test.reason)
			}
		})
	}
}

func TestP1RejectsUnsupportedSliceKinds(t *testing.T) {
	_, diagnostics := CompileDir(filepath.Join("testdata", "p1_reject_slice_kind"))
	if len(diagnostics) == 0 {
		t.Fatal("CompileDir accepted an unsupported P1 slice")
	}
	text := formatDiagnostics(diagnostics)
	if !strings.Contains(text, "input.go:") || !strings.Contains(text, "only hosted []byte and []rune slices are available in P1") {
		t.Fatalf("diagnostics = %q, want source position and managed-slice boundary", text)
	}
}

func TestP1RejectsUnsupportedMapKeys(t *testing.T) {
	_, diagnostics := CompileDir(filepath.Join("testdata", "p1_reject_map_key"))
	if len(diagnostics) == 0 {
		t.Fatal("CompileDir accepted an unsupported P1 map key")
	}
	text := formatDiagnostics(diagnostics)
	if !strings.Contains(text, "input.go:") || !strings.Contains(text, "P1 maps require scalar or fixed-array keys") {
		t.Fatalf("diagnostics = %q, want source position and map-key boundary", text)
	}
}

func TestBuildDirProducesIncubationArtifacts(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("P0 target baseline is linux/amd64")
	}
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	for _, backend := range []Backend{BackendC, BackendCPP} {
		t.Run(string(backend), func(t *testing.T) {
			artifacts, diagnostics := BuildDir(context.Background(), filepath.Join("testdata", "p0_core"), t.TempDir(), backend)
			if len(diagnostics) != 0 {
				t.Fatalf("BuildDir diagnostics:\n%s", formatDiagnostics(diagnostics))
			}
			for _, path := range []string{artifacts.NimSource, artifacts.ProfileReport, artifacts.NativeBinary} {
				info, err := os.Stat(path)
				if err != nil {
					t.Errorf("artifact %s: %v", filepath.Base(path), err)
					continue
				}
				if info.Size() == 0 {
					t.Errorf("artifact %s is empty", filepath.Base(path))
				}
			}
			profile, err := os.ReadFile(artifacts.ProfileReport)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(profile, []byte(`"nativeBackend": "`+backend+`"`)) {
				t.Fatalf("profile does not record backend %q:\n%s", backend, profile)
			}
			if !bytes.Contains(profile, []byte(`"nimTarget": "2.2 --mm:arc"`)) {
				t.Fatalf("profile does not enforce the ARC memory-manager contract:\n%s", profile)
			}
		})
	}
}

func TestBuildDirProducesP1CPPArtifacts(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	fixture := filepath.Join("..", "ownership", "testdata", "tree")
	artifacts, diagnostics := BuildDir(context.Background(), fixture, t.TempDir(), BackendCPP)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	profile, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(profile, []byte(`"profile": "P1"`)) || !bytes.Contains(profile, []byte(`"nativeBackend": "cpp"`)) {
		t.Fatalf("P1 C++ profile is incomplete:\n%s", profile)
	}
}

func TestBuildDirProducesScalarCABI(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("C compiler is not installed")
	}
	fixture := filepath.Join("testdata", "p1_abi")
	outputDir := t.TempDir()
	artifacts, diagnostics := BuildDir(context.Background(), fixture, outputDir, BackendC)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	for _, path := range []string{
		artifacts.NimSource, artifacts.ProfileReport, artifacts.NativeBinary,
		artifacts.ABIManifest, artifacts.CHeader, artifacts.GoFacade,
	} {
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			t.Fatalf("C ABI artifact %s is missing or empty: %v", filepath.Base(path), err)
		}
	}
	manifest, err := os.ReadFile(artifacts.ABIManifest)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(profile, []byte(`gtn_mix`)) || !bytes.Contains(profile, []byte(`"C ABI value-copy exports"`)) {
		t.Fatalf("profile does not record the C ABI mapping:\n%s", profile)
	}
	for _, expected := range [][]byte{[]byte(`"abi": "C"`), []byte(`"symbol": "gtn_mix"`), []byte(`"ownership": "value-copy"`)} {
		if !bytes.Contains(manifest, expected) {
			t.Fatalf("ABI manifest is missing %q:\n%s", expected, manifest)
		}
	}
	header, err := os.ReadFile(artifacts.CHeader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(header, []byte("double gtn_mix(int32_t arg0, uint16_t arg1, double arg2);")) ||
		!bytes.Contains(header, []byte("uint8_t gtn_flip(uint8_t arg0);")) {
		t.Fatalf("generated C header has unexpected signatures:\n%s", header)
	}
	smokeBinary := filepath.Join(outputDir, "abi_smoke")
	build := exec.Command(cc,
		filepath.Join(fixture, "csmoke", "smoke.c"), "-I"+outputDir, "-L"+outputDir,
		"-Wl,-rpath,"+outputDir, "-lgenerated", "-o", smokeBinary,
	)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("C ABI smoke program failed to compile: %v\n%s", err, output)
	}
	if output, err := exec.Command(smokeBinary).CombinedOutput(); err != nil {
		t.Fatalf("C ABI smoke program failed: %v\n%s", err, output)
	}
	goFacade := exec.Command("go", "test", ".")
	goFacade.Dir = outputDir
	goFacade.Env = append(os.Environ(), "GO111MODULE=off", "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
	if output, err := goFacade.CombinedOutput(); err != nil {
		t.Fatalf("generated Go facade failed to compile: %v\n%s", err, output)
	}
}

func TestBuildDirProducesScalarCABIWithCPP(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	cxx, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("C++ compiler is not installed")
	}
	fixture := filepath.Join("testdata", "p1_abi")
	outputDir := t.TempDir()
	artifacts, diagnostics := BuildDir(context.Background(), fixture, outputDir, BackendCPP)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if _, err := os.Stat(artifacts.NativeBinary); err != nil {
		t.Fatalf("C++ shared library is missing: %v", err)
	}
	smokeBinary := filepath.Join(outputDir, "abi_smoke_cpp")
	build := exec.Command(cxx,
		filepath.Join(fixture, "csmoke", "smoke.c"), "-I"+outputDir, "-L"+outputDir,
		"-Wl,-rpath,"+outputDir, "-lgenerated", "-o", smokeBinary,
	)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("C++ ABI smoke program failed to compile: %v\n%s", err, output)
	}
	if output, err := exec.Command(smokeBinary).CombinedOutput(); err != nil {
		t.Fatalf("C++ ABI smoke program failed: %v\n%s", err, output)
	}
}

func TestBuildDirProducesOpaqueHandleCABI(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("C compiler is not installed")
	}
	fixture := filepath.Join("testdata", "p1_handle")
	outputDir := t.TempDir()
	artifacts, diagnostics := BuildDir(context.Background(), fixture, outputDir, BackendC)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	header, err := os.ReadFile(artifacts.CHeader)
	if err != nil {
		t.Fatal(err)
	}
	for _, signature := range [][]byte{
		[]byte("uint8_t gtn_new_counter(int32_t arg0, uint64_t *out_handle);"),
		[]byte("uint8_t gtn_counter_add(uint64_t handle, int32_t arg0, int32_t *out_result);"),
		[]byte("uint8_t gtn_counter_release(uint64_t handle);"),
	} {
		if !bytes.Contains(header, signature) {
			t.Fatalf("opaque-handle header is missing %q:\n%s", signature, header)
		}
	}
	smokeBinary := filepath.Join(outputDir, "handle_smoke")
	build := exec.Command(cc,
		filepath.Join(fixture, "csmoke", "smoke.c"), "-I"+outputDir, "-L"+outputDir,
		"-Wl,-rpath,"+outputDir, "-lgenerated", "-o", smokeBinary,
	)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("opaque-handle C smoke program failed to compile: %v\n%s", err, output)
	}
	output, err := exec.Command(smokeBinary).CombinedOutput()
	if err != nil {
		t.Fatalf("opaque-handle C smoke program failed: %v\n%s", err, output)
	}
	oracle, err := os.ReadFile(filepath.Join(fixture, "oracle.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(output)) != strings.TrimSpace(string(oracle)) {
		t.Fatalf("opaque-handle C result = %q, Go oracle = %q", output, oracle)
	}
	if _, err := exec.LookPath("valgrind"); err == nil {
		valgrind := exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=definite", smokeBinary)
		if output, err := valgrind.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind rejected opaque-handle C workload: %v\n%s", err, output)
		}
	}
	goFacade := exec.Command("go", "test", ".")
	goFacade.Dir = outputDir
	goFacade.Env = append(os.Environ(), "GO111MODULE=off", "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
	if output, err := goFacade.CombinedOutput(); err != nil {
		t.Fatalf("opaque-handle Go facade failed to compile: %v\n%s", err, output)
	}
}

func TestGeneratedNegativeShiftFails(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	result, diagnostics := CompileDir(filepath.Join("testdata", "p0_scalars"))
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	temp := t.TempDir()
	nimPath := filepath.Join(temp, "negative_shift.nim")
	source := append([]byte(nil), result.NimSource...)
	source = append(source, []byte(fmt.Sprintf("\nwhen isMainModule:\n  try:\n    discard g4e656761746976655368696674(int8(-1))\n    quit(90)\n  except ValueError:\n    quit(%d)\n", nativefailstoptest.ExitCode))...)
	if err := os.WriteFile(nimPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(temp, "negative_shift")
	build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off", "--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("generated Nim failed to compile: %v\n%s", err, output)
	}
	if output, err := exec.Command(binary).CombinedOutput(); !nativefailstoptest.Stopped(err) {
		t.Fatalf("negative generated shift was not the caught ValueError: %v %q", err, output)
	}
}

func runDifferentialFixture(t *testing.T, name, profile string) Result {
	t.Helper()
	fixture := filepath.Join("testdata", name)
	goTestArgs := []string{"test"}
	if name == "p0_integer_string" {
		// Go vet intentionally warns for integer-to-string conversions because
		// callers often meant decimal formatting. This fixture tests the actual
		// one-code-point language semantics, so only this oracle opts out.
		goTestArgs = append(goTestArgs, "-vet=off")
	}
	goTestArgs = append(goTestArgs, "./"+filepath.ToSlash(fixture))
	goTest := exec.Command("go", goTestArgs...)
	goTest.Env = append(os.Environ(), "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
	if output, err := goTest.CombinedOutput(); err != nil {
		t.Fatalf("Go baseline failed: %v\n%s", err, output)
	}

	result, diagnostics := CompileDir(fixture)
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if !bytes.Contains(result.ProfileJSON, []byte(`"profile": "`+profile+`"`)) {
		t.Fatalf("profile report does not identify %s:\n%s", profile, result.ProfileJSON)
	}

	temp := t.TempDir()
	nimPath := filepath.Join(temp, "core.nim")
	nimSource := append([]byte(nil), result.NimSource...)
	nimSource = append(nimSource, []byte("\nwhen isMainModule:\n  echo g526573756c74()\n")...)
	if err := os.WriteFile(nimPath, nimSource, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(temp, "core")
	build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off", "--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("generated Nim failed to compile: %v\n%s\n--- generated source ---\n%s", err, output, nimSource)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("generated native artifact failed: %v\n%s", err, output)
	}
	oracle, err := os.ReadFile(filepath.Join(fixture, "oracle.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(output)) != strings.TrimSpace(string(oracle)) {
		t.Fatalf("generated Nim result = %q, oracle = %q", output, oracle)
	}
	return result
}

func TestP0RejectionsHaveSourceDiagnostics(t *testing.T) {
	tests := []struct {
		dir    string
		reason string
	}{
		{"reject_pointer", "pointers are outside P0"},
		{"reject_import", "is outside the current P0 module"},
		{"reject_range", "range is outside P0"},
		{"reject_array_range_index", "fixed-array range index has machine type int outside the current profile; use _"},
		{"reject_string_range_index", "string range index has machine type int outside the current profile; use _"},
		{"reject_machine_int", "type int is outside P0"},
		{"reject_map", "maps are outside P0"},
		{"reject_function_value", "function values are outside P0"},
		{"reject_capturing_closure", "only noncapturing literals are supported"},
		{"reject_grouped_function_literal", "must be the sole value in a short declaration"},
		{"reject_type_switch", "type switch is outside P0"},
		{"reject_build_tag", "build tags are outside P0"},
		{"reject_labeled_block", "labels are supported only on for, range, and expression switch statements"},
	}
	for _, test := range tests {
		t.Run(test.dir, func(t *testing.T) {
			_, diagnostics := CompileDir(filepath.Join("testdata", test.dir))
			if len(diagnostics) == 0 {
				t.Fatal("CompileDir accepted an out-of-profile fixture")
			}
			formatted := formatDiagnostics(diagnostics)
			if !strings.Contains(formatted, "input.go:") || !strings.Contains(formatted, test.reason) {
				t.Fatalf("diagnostic = %q, want source span and %q", formatted, test.reason)
			}
		})
	}
}

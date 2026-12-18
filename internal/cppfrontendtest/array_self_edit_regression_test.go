package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendReassignedArrayValueArguments(t *testing.T) {
	const source = "function Size(bytes: Array<uint8>): int64 { return len(bytes); }\n" +
		"function Add(bytes: Array<uint8>): Array<uint8> { return append(bytes, uint8(39)); }\n" +
		"function result(): int64 {\n" +
		"  let out: Array<uint8> = [1, 2]; out = append(out, uint8(3));\n" +
		"  const updated = Add(out);\n" +
		"  assert(len(updated) == 4);\n" +
		"  return Size(out) + int64(arrayRead(updated, 3).value);\n" +
		"}\n"
	code, err := kir.EmitExecutable(floatingClassificationModule(t, source), kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	const reference = "#include <cstdint>\n#include <cstdio>\n#include <vector>\n" +
		"std::size_t size(std::vector<std::uint8_t> input) { return input.size(); }\n" +
		"std::vector<std::uint8_t> add(std::vector<std::uint8_t> input) { input.push_back(39); return input; }\n" +
		"int main() { std::vector<std::uint8_t> out{1, 2}; out.push_back(3); const auto updated = add(out);\n" +
		"  if (updated.size() != 4) return 1;\n" +
		"  return std::printf(\"%zu\\n\", size(out) + updated.at(3)) < 0; }\n"
	runNativeAllocationProbe(t, reference, "42\n")
	runNativeAllocationProbe(t, string(code), "42\n")
}

func TestCPPFrontendArraySelfWriteAllocations(t *testing.T) {
	const source = "function result(): int64 {\n" +
		"  let values: Array<uint8> = [0, 2]; const saved = values;\n" +
		"  const index = 1; const replacement = uint8(42);\n" +
		"  for (let i = 0; i < %d; i += 1) { values = arrayWrite(values, index, replacement).value; }\n" +
		"  values = arrayWrite(values, -1, uint8(7)).value;\n" +
		"  assert(arrayRead(saved, index).value == uint8(2));\n" +
		"  return int64(arrayRead(values, index).value);\n" +
		"}\n"
	var counts []nativeHeapUsage
	for _, iterations := range []int{1, 4096} {
		code, err := kir.EmitExecutable(floatingClassificationModule(t, fmt.Sprintf(source, iterations)), kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(code), "kir_write_index =") != 2 {
			t.Fatal("expected both self-writes to edit the original vector storage")
		}
		counts = append(counts, runNativeAllocationProbe(t, string(code), "42\n"))
	}
	if counts[0] != counts[1] {
		t.Fatalf("array writes allocated additional storage: one iteration %+v, 4096 iterations %+v", counts[0], counts[1])
	}
}

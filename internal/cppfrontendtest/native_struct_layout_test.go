package cppfrontendtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

const nativeStructTypes = `
type Packet = struct { tag: uint8; timestamp: uint64; ready: boolean; level: float32; };
type Other = struct { tag: uint8; timestamp: uint64; ready: boolean; level: float32; };
type Empty = struct {};
`

func TestCPPFrontendNativeStructLayout(t *testing.T) {
	frontend := buildFrontend(t)
	source := nativeStructTypes + `
function calculate(tag: uint8, timestamp: uint64): uint64 {
  let copied: Packet = {tag: tag, timestamp: timestamp};
  let packet: Packet = {};
  packet = copied;
  packet.timestamp = packet.timestamp + uint64(1);
  packet.ready = true;
  packet.level = float32(-1.5);
  const empty: Packet = {};
  if (!packet.ready || empty.tag != uint8(0) || empty.ready || empty.level != float32(0)) { return 0; }
  if (packet.level != float32(-1.5) || copied.timestamp != timestamp || copied.ready) { return 0; }
  return uint64(packet.tag) + packet.timestamp + uint64(sizeOf<Packet>()) +
    uint64(alignOf<Packet>()) + uint64(offsetOf<Packet>(tag)) + uint64(offsetOf<Packet>(timestamp)) +
    uint64(offsetOf<Packet>(ready)) + uint64(offsetOf<Packet>(level)) + uint64(sizeOf<Empty>());
}
function result(): uint64 {
  const a = calculate(uint8(255), uint64(0));
  const b = calculate(uint8(0), uint64(18446744073709551613));
  return a ^ b;
}
`
	raw, diagnostics, err := invoke(t, frontend, source)
	if err != nil {
		t.Fatalf("source conversion: %v\n%s", err, diagnostics)
	}
	module, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	generated, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"struct kir_native_struct_", "std::uint8_t tag;\n  std::uint64_t timestamp;\n  bool ready;\n  float level;",
		"offsetof(kir_layout_type, tag)", "offsetof(kir_layout_type, timestamp)", ".ready = true",
	} {
		if !strings.Contains(string(generated), want) {
			t.Fatalf("missing native C++ %q", want)
		}
	}
	if !module.NeedsSourceKoichiro() {
		t.Fatal("native struct must require Koichiro")
	}

	dir := t.TempDir()
	ref := filepath.Join(dir, "reference.cpp")
	binary := filepath.Join(dir, "reference")
	reference := `// @koichiro file
// @spatial file
// @initcheck file
#include <cstddef>
#include <cstdint>
#include <iostream>

struct Packet { std::uint8_t tag; std::uint64_t timestamp; bool ready; float level; };
struct Empty {};

std::uint64_t calculate(std::uint8_t tag, std::uint64_t timestamp) {
  Packet copied{.tag = tag, .timestamp = timestamp};
  Packet packet{};
  packet = copied;
  packet.timestamp += 1;
  packet.ready = true;
  packet.level = -1.5f;
  const Packet empty{};
  if (!packet.ready || empty.tag != 0 || empty.ready || empty.level != 0) return 0;
  if (packet.level != -1.5f || copied.timestamp != timestamp || copied.ready) return 0;
  return packet.tag + packet.timestamp + sizeof(Packet) + alignof(Packet) +
    offsetof(Packet, tag) + offsetof(Packet, timestamp) + offsetof(Packet, ready) +
    offsetof(Packet, level) + sizeof(Empty);
}
int main() { std::cout << (calculate(255, 0) ^ calculate(0, UINT64_MAX - 2)) << '\n'; }
`
	if err := os.WriteFile(ref, []byte(reference), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, nil, ref)
	if diagnostics, err := exec.Command("clang++", "-std=c++20", "-O2", ref, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("compile C++ reference: %v\n%s", err, diagnostics)
	}
	want, err := exec.Command(binary).Output()
	if err != nil || string(want) == "0\n" {
		t.Fatalf("reference produced %q: %v", want, err)
	}
	checkMapNativeModes(t, generated, "", string(want), []string{"O0", "O2", "asan", "valgrind"})
}

func TestCPPFrontendNativeStructRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, item := range []struct{ name, source, message string }{
		{"out of order", `let p:Packet={timestamp:1,tag:2};return 0;`, "declaration order"},
		{"duplicate", `let p:Packet={tag:1,tag:2};return 0;`, "declaration order"},
		{"wrong width", `let p:Packet={tag:uint16(256)};return 0;`, "type mismatch"},
		{"unknown member", `let p:Packet={};return int64(p.missing);`, "unknown native struct member"},
		{"uninitialized", `let p:Packet;return 0;`, "expected '='"},
		{"immutable member", `const p:Packet={};p.tag=1;return 0;`, "mutable"},
		{"different structs", `let p:Packet={};let other:Other=p;return 0;`, "initializer type mismatch"},
		{"unsupported payload", `type Bad=struct {name:string;};return 0;`, "native struct members must"},
	} {
		t.Run(item.name, func(t *testing.T) {
			input := nativeStructTypes + "function result(): int64 {" + item.source + "}"
			if item.name == "unsupported payload" {
				input = "type Bad=struct {name:string;}; function result(): int64 {return 0;}"
			}
			raw, diagnostic, err := invoke(t, frontend, input)
			if err == nil {
				_, err = kir.Decode(raw)
				if err != nil {
					diagnostic = err.Error()
				}
			}
			if err == nil || !strings.Contains(diagnostic, item.message) {
				t.Fatalf("expected %q: %v\n%s\n%s", item.message, err, diagnostic, raw)
			}
		})
	}
}

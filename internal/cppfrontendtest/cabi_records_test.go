package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Member names are deliberately out of alphabetical order, so a header in
// canonical name order would disagree with the handwritten declarations.
const cabiRecordSource = `
type Flags = struct { offset: int16_t; enabled: boolean };
type Packet = struct { total: uint32_t; flags: Flags; tail: uint8_t; lanes: int8_t[2][3] };
export c function Tune(packet: Packet, extra: uint16_t): Packet {
    packet.flags.enabled = !packet.flags.enabled;
    packet.total += uint32_t(extra);
    packet.lanes[1][2] += int8_t(1);
    return packet;
}
export c function Inspect(packet: Packet, permit: boolean): boolean {
    return packet.flags.enabled && permit;
}
export c function Initial(): Packet {
    const initial: Packet = {total: 42, flags: {offset: -7, enabled: true}, tail: 255, lanes: [[1, 2, 3], [4, 5, 6]]};
    return initial;
}
export c function Discard(packet: Packet): void { packet.flags.offset = 0; }
`

// The C compiler owns the layout of both the generated API type and the
// independent reference, which follows the source declaration order.
const cabiRecordClient = `#include "library.h"
#include "other.h"
#include "library.h"
#include <stddef.h>
#include <stdio.h>

typedef struct { int16_t offset; _Bool enabled; } ref_flags;
typedef struct { uint32_t total; ref_flags flags; uint8_t tail; int8_t lanes[2][3]; } ref_packet;

_Static_assert(sizeof(Packet) == sizeof(ref_packet), "packet size");
_Static_assert(_Alignof(Packet) == _Alignof(ref_packet), "packet alignment");
_Static_assert(offsetof(Packet, total) == offsetof(ref_packet, total), "total offset");
_Static_assert(offsetof(Packet, flags) == offsetof(ref_packet, flags), "flags offset");
_Static_assert(offsetof(Packet, tail) == offsetof(ref_packet, tail), "tail offset");
_Static_assert(offsetof(Packet, lanes) == offsetof(ref_packet, lanes), "lanes offset");
_Static_assert(offsetof(Packet, total) < offsetof(Packet, flags) && offsetof(Packet, flags) < offsetof(Packet, tail), "declaration order");
_Static_assert(offsetof(kir_cabi_Tune_result, flags.enabled) == offsetof(ref_packet, flags.enabled), "nested offset");
_Static_assert(sizeof(((Flags *)0)->enabled) == sizeof(_Bool), "native bool member");
_Static_assert(sizeof(kir_cabi_Other_parameter0) == sizeof(ref_packet), "shared declaration across headers");

static ref_packet tune_reference(ref_packet packet, uint16_t extra) {
    packet.flags.enabled = !packet.flags.enabled;
    packet.total += extra;
    packet.lanes[1][2] = (int8_t)(packet.lanes[1][2] + 1);
    return packet;
}

unsigned cpp_check_layout(void);

int main(void) {
    if (!cpp_check_layout()) return 1;
    const Packet initial = Initial();
    if (!initial.flags.enabled || initial.flags.offset != -7 || initial.tail != 255 || initial.total != 42 ||
        initial.lanes[0][0] != 1 || initial.lanes[1][2] != 6) return 2;
    for (unsigned byte = 0; byte < 256; ++byte) {
        const ref_packet input = {UINT32_MAX - byte, {INT16_MIN, byte & 1}, (uint8_t)byte,
                                  {{(int8_t)byte, 0, 0}, {0, 0, (int8_t)(byte - 128)}}};
        const ref_packet expected = tune_reference(input, UINT16_MAX);
        const Packet actual_input = {.total = input.total, .flags = {.offset = input.flags.offset, .enabled = input.flags.enabled},
                                     .tail = input.tail, .lanes = {{input.lanes[0][0], 0, 0}, {0, 0, input.lanes[1][2]}}};
        const kir_cabi_Tune_result actual = Tune(actual_input, UINT16_MAX);
        if (actual.flags.enabled != expected.flags.enabled || actual.flags.offset != expected.flags.offset ||
            actual.tail != expected.tail || actual.total != expected.total ||
            actual.lanes[0][0] != expected.lanes[0][0] || actual.lanes[1][2] != expected.lanes[1][2]) return 3;
        if (Inspect(actual_input, true) != (_Bool)(byte & 1) || Inspect(actual_input, false)) return 4;
        Discard(actual_input);
    }
    puts("256 layouts and values matched");
    return 0;
}
`

// The native C++ namespace wrapper uses the same global declaration.
const cabiRecordCPPClient = `#include "library.h"
#include "library.hpp"
#include <type_traits>

static_assert(std::is_standard_layout_v<Packet>);
static_assert(std::is_trivially_copyable_v<Packet>);
static_assert(std::is_same_v<kir_cabi_Tune_result, kir_cabi_Tune_parameter0>);
static_assert(std::is_same_v<decltype(Flags::enabled), bool>);

extern "C" unsigned cpp_check_layout() noexcept {
    Packet packet{};
    packet.flags.enabled = true;
    packet.total = 40;
    const Packet result = sample::Tune(packet, 2);
    return !result.flags.enabled && result.total == 42 && result.lanes[1][2] == 1 && packet.total == 40;
}
`

func TestCPPFrontendCABIRecordLayouts(t *testing.T) {
	frontend := buildFrontend(t)
	parse := func(source string) kir.Module {
		t.Helper()
		data, diagnostic, err := invokeLibrary(t, frontend, source)
		if err != nil {
			t.Fatalf("frontend: %v %s", err, diagnostic)
		}
		m, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	m := parse(cabiRecordSource)
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	header, err := kir.EmitCABIHeader(m)
	if err != nil || strings.Contains(string(header), "kir_records::") ||
		!strings.Contains(string(header), "typedef struct Packet {\n  uint32_t total;\n  Flags flags;\n  uint8_t tail;\n  int8_t lanes[2][3];\n} Packet;\n") {
		t.Fatalf("unexpected C header: %v\n%s", err, header)
	}
	other := parse(strings.Split(cabiRecordSource, "export c function Tune")[0] + `export c function Other(p: Packet): Packet { return p; }`)
	otherHeader, err := kir.EmitCABIHeader(other)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, contents := range map[string][]byte{
		"library.h": header, "library.hpp": artifact.Header, "other.h": otherHeader,
		"library.cpp": append([]byte(koichirogate.ImplementationOptIns+"#include \"library.h\"\n"), artifact.Source...),
		"client.c":    []byte(koichirogate.ImplementationOptIns + cabiRecordClient),
		"client.cpp":  []byte(koichirogate.ImplementationOptIns + cabiRecordCPPClient),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), contents, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cClient, cppClient := filepath.Join(dir, "client.c"), filepath.Join(dir, "client.cpp")
	checkNativeOwnerKoichiroFlags(t, []string{"-std=c11"}, cClient)
	checkNativeOwnerKoichiro(t, cppClient)
	checkMixedNativeOutput(t, dir, filepath.Join(dir, "library.cpp"), cClient, cppClient, "", "256 layouts and values matched\n")
}

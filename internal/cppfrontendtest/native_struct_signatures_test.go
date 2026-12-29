package cppfrontendtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeStructSignatures(t *testing.T) {
	fixture := filepath.Join("testdata", "native_struct_signatures")
	raw, diagnostics, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(fixture, "main.pome"))
	if err != nil {
		t.Fatalf("source conversion: %v\n%s", err, diagnostics)
	}
	module, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(string(cpp), "\nstruct kir_native_struct_"); count != 2 {
		t.Fatalf("expected two distinct generated struct declarations, got %d", count)
	}
	if !module.NeedsSourceKoichiro() {
		t.Fatal("native struct signatures must require Koichiro")
	}
	ref := filepath.Join(fixture, "reference.cpp")
	checkNativeOwnerKoichiroFlags(t, nil, ref)
	binary := filepath.Join(t.TempDir(), "reference")
	if diagnostics, err := exec.Command("clang++", "-std=c++20", "-O2", ref, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("compile C++ reference: %v\n%s", err, diagnostics)
	}
	want, err := exec.Command(binary).Output()
	if err != nil || string(want) != "239\n" {
		t.Fatalf("reference produced %q: %v", want, err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O0", "O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendNativeStructSignatureRejections(t *testing.T) {
	frontend := buildFrontend(t)
	types := filepath.Join("testdata", "native_struct_signatures", "types.pome")
	definitions, err := os.ReadFile(types)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "types.pome"), definitions, 0600); err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		name, source, want string
		library            bool
	}{
		{"distinct parameter",
			`function result(): uint64 { const p: Packet = {}; return shift(p, uint64(1)).timestamp; }`, "type mismatch", false},
		{"distinct return",
			`function wrong(): Packet { return shift({}, uint64(1)); } function result(): uint64 { return 0; }`, "type mismatch", false},
		{"C export array result",
			`export c function publicPacket(packet: Packet): Packet[1] { return [packet]; }`, "C ABI export result", true},
		{"C++ library export",
			`export function publicPacket(packet: Packet): uint8 { return packet.tag; }`, "public library parameter", true},
	} {
		t.Run(item.name, func(t *testing.T) {
			const prelude = `import { shift } from "./types.pome";
type Packet = struct { tag: uint8; timestamp: uint64; ready: boolean; };
`
			src := filepath.Join(dir, "main.pome")
			if err := os.WriteFile(src, []byte(prelude+item.source), 0600); err != nil {
				t.Fatal(err)
			}
			args := []string{"--source-file", src}
			if item.library {
				args = append(args, "--library")
			}
			raw, diagnostics, err := invoke(t, frontend, "", args...)
			if err == nil {
				_, err = kir.Decode(raw)
				if err != nil {
					diagnostics = err.Error()
				}
			}
			if err == nil || !strings.Contains(diagnostics, item.want) {
				t.Fatalf("expected %q: %v\n%s", item.want, err, diagnostics)
			}
		})
	}
}

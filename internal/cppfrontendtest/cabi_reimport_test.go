package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendCABIReimport(t *testing.T) {
	const library = `export c function adjust(value: int32_t, increment: bool): int32_t {
  return increment ? value + 2 : value;
}`
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), library)
	if err != nil {
		t.Fatalf("library frontend: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(module, kir.BackendCPP, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	header, err := kir.EmitCABIHeader(module)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	const client = `import c { adjust } from "fixture";
function result(): int32_t { return adjust(40, true); }`
	for name, contents := range map[string][]byte{
		"library.cpp": append([]byte(koichirogate.ImplementationOptIns), artifact.Source...),
		"library.h":   header,
		"main.pome":   []byte(client),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), contents, 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeCProject(t, dir, cppbindings.CHeader{
		Name: "fixture", Header: "library.h", TrustReason: "The generated scalar library is checked before building this test artifact.",
	})
	source, object := filepath.Join(dir, "library.cpp"), filepath.Join(dir, "library.o")
	checkNativeOwnerKoichiro(t, source)
	if out, err := exec.Command("clang++", "-std=c++20", "-c", source, "-o", object).CombinedOutput(); err != nil {
		t.Fatalf("compile exported library: %v %s", err, out)
	}
	if out, err := exec.Command("ar", "rcs", filepath.Join(dir, "libfixture.a"), object).CombinedOutput(); err != nil {
		t.Fatalf("archive exported library: %v %s", err, out)
	}
	program := filepath.Join(dir, "program")
	if err := nativebuild.Build(context.Background(), cImportOptions(t, dir, program), os.Stderr); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(program).CombinedOutput(); err != nil || string(out) != "42\n" {
		t.Fatalf("imported library returned %q (%v)", out, err)
	}
}

func TestCPPFrontendCABISourceImport(t *testing.T) {
	const declaration = `export type Packet = struct { value: int32_t; increment: bool };
export c function adjust(packet: Packet): int32_t {
  return packet.increment ? packet.value + 2 : packet.value;
}`
	const client = `import { adjust as update, Packet } from "./library.pome";
function result(): int32_t {
  const packet: Packet = { value: 40, increment: true };
  return update(packet);
}`
	checker := os.Getenv("KIR_KOICHIRO")
	module := standardTextModule(t, map[string]string{"library.pome": declaration, "main.pome": client}, "main.pome", sourcecompiler.Options{Koichiro: checker})
	for _, function := range module.Functions {
		if function.ExportC && function.Symbol != module.Entry {
			t.Fatalf("source import unexpectedly published a C symbol: %s", function.Name)
		}
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})

	// Loading the declaration through a source import still checks its C ABI.
	root := writeSourceModules(t, map[string]string{
		"library.pome": strings.Replace(declaration, "= struct {", "= {", 1),
		"main.pome":    client,
	})
	out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), Koichiro: checker, SourceFile: filepath.Join(root, "main.pome"), Emit: "cpp", Executable: true,
	}, nil)
	if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "C ABI record values require a nominal struct type") {
		t.Fatalf("source import of an invalid C declaration: %v (%d bytes)", err, len(out))
	}
}

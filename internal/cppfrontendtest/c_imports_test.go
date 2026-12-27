package cppfrontendtest

import (
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func cImportOptions(t *testing.T, dir, output string) nativebuild.Options {
	t.Helper()
	opts, err := buildcli.Parse("build", []string{"-project", filepath.Join(dir, "pomec.json"), "-frontend", buildFrontend(t),
		"-koichiro", os.Getenv("KIR_KOICHIRO"), "-o", output}, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	return opts.Native
}

func writeCProject(t *testing.T, dir string, header cppbindings.CHeader) {
	t.Helper()
	data, err := json.Marshal(map[string]any{"version": 1, "entry": "main.pome", "includeDirs": []string{"."},
		"libraryDirs": []string{"."}, "libraries": []string{"fixture"}, "cHeaders": []cppbindings.CHeader{header}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pomec.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func buildCFixture(t *testing.T, dir, source string, flags ...string) string {
	t.Helper()
	object := filepath.Join(dir, "fixture.o")
	args := append([]string{"-std=c11", "-Wall", "-Wextra", "-Werror", "-gdwarf-4", "-I" + dir, "-c", source, "-o", object}, flags...)
	if out, err := exec.Command("clang", args...).CombinedOutput(); err != nil {
		t.Fatalf("compile C fixture: %v\n%s", err, out)
	}
	if out, err := exec.Command("ar", "rcs", filepath.Join(dir, "libfixture.a"), object).CombinedOutput(); err != nil {
		t.Fatalf("archive C fixture: %v\n%s", err, out)
	}
	return object
}

// The node fixture selects the scope-release and handle-result adapters.
var cNodeHeader = cppbindings.CHeader{Name: "nodes", Header: "api.h", Contracts: "api.contracts.h",
	TrustReason: "Reviewed test fixture.", Functions: []cppbindings.CFunction{
		{Name: "node_measure", Outputs: []string{"output"}}, {Name: "node_pair", Outputs: []string{"first", "second"}},
		{Name: "node_one", Outputs: []string{"output"}}, {Name: "node_open", Adapter: cppbindings.CAdapterHandleResult}},
	Handles: []cppbindings.CHandlePolicy{{Type: "Node", Release: "scope"}}}

func copyCFixture(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join("testdata", "c_handles", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCPPFrontendCImports(t *testing.T) {
	dir := copyCFixture(t, "api.h", "api.contracts.h", "api.c", "main.pome")
	writeCProject(t, dir, cNodeHeader)
	object := buildCFixture(t, dir, filepath.Join(dir, "api.c"))
	output := filepath.Join(dir, "program")
	opts := cImportOptions(t, dir, output)
	ctx := context.Background()
	report, err := sourcecompiler.Dependencies(ctx, opts.Source)
	if err != nil || !slices.Equal(report.NativeHeaders, []string{"api.contracts.h", "api.h"}) {
		t.Fatalf("unexpected dependencies: %+v, %v", report, err)
	}
	if err := nativebuild.Build(ctx, opts, os.Stderr); err != nil {
		t.Fatal(err)
	}
	if got, err := exec.Command(output).Output(); err != nil || string(got) != "42\n" {
		t.Fatalf("got %q, %v", got, err)
	}
	source := opts.Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeModesWithObjects(t, generated, "", "42\n", nil, []string{"asan", "valgrind"}, []string{object}, "-I"+dir)
}

func TestCPPFrontendCImportRejections(t *testing.T) {
	dir := copyCFixture(t, "api.h", "api.contracts.h")
	writeCProject(t, dir, cNodeHeader)
	body := func(names, code string) string {
		return "import c { " + names + " } from \"nodes\";\nfunction result(): int64 { " + code + " return 0; }\n"
	}
	for _, c := range []struct{ name, source, message string }{
		{"unannotated handle", body("unannotated_pointer", ""), "needs a Koichiro contract"},
		{"unannotated text", body("unannotated_text", ""), "needs a Koichiro contract"},
		{"variadic", body("variadic", ""), "variadic"},
		{"no prototype", body("no_prototype", ""), "no prototype"},
		{"opaque type", body("Opaque", ""), "@allocator"},
		{"opaque result", body("opaque_get", ""), "unsupported C pointer"},
		{"borrowed result", body("node_borrowed", ""), "without an @allocator alloc entry"},
		{"buffer", body("pixels", ""), "unsupported C pointer"},
		{"callback", body("callback", ""), "unsupported C type"},
		{"nested type", body("nested_value", ""), "nested type"},
		{"reserved C type needs an alias", body("Box", ""), "requires a local alias"},
		{"reserved C function needs an alias", body("type", ""), "requires a local alias"},
		{"reserved alias", body("Box as Box", ""), "invalid local name for C import"},
		{"invalid C identifier", body("42 as CBox", ""), "requires a C identifier"},
		{"missing", body("absent", ""), "no supported C function, type or constant"},
		{"unregistered", `import c { a } from "other"; function result(): int64 { return 0; }`, "not registered in cHeaders"},
		{"separate namespace", `import cpp { node_live } from "nodes"; function result(): int64 { return 0; }`, "missing C++ binding"},
		{"annotation", "// @koichiro\n" + body("node_live", ""), "take their contracts from cHeaders"},
		{"use after release", body("node_create, node_close, node_value", "const n = node_create(int32(1)); node_close(n); node_value(n);"), "used after consume"},
		{"double release", body("node_create, node_close", "const n = node_create(int32(1)); node_close(n); node_close(n);"), "used after consume"},
		{"use after move", body("node_create, node_absorb, node_value", "let a = node_create(int32(1)); const b = node_create(int32(1)); node_absorb(a, b); node_value(b);"), "used after consume"},
		{"self alias", body("node_create, node_absorb", "let a = node_create(int32(1)); node_absorb(a, a);"), "incompatible within one expression"},
		{"mutate const", body("node_create, node_set", "const a = node_create(int32(1)); node_set(a, int32(2));"), "read-only"},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "main.pome")
			if err := os.WriteFile(path, []byte(c.source), 0600); err != nil {
				t.Fatal(err)
			}
			source := cImportOptions(t, dir, filepath.Join(dir, "unused")).Source
			source.SourceFile, source.Emit, source.KoichiroIncludeDirs = path, "cpp", []string{dir}
			_, err := sourcecompiler.Generate(context.Background(), source, nil)
			if err == nil || !strings.Contains(err.Error(), c.message) {
				t.Fatalf("wanted %q, got %v", c.message, err)
			}
			t.Log(err)
		})
	}
}

func TestCPPFrontendCImportNullHandle(t *testing.T) {
	dir := copyCFixture(t, "api.h", "api.contracts.h", "api.c")
	writeCProject(t, dir, cNodeHeader)
	main := `import c { node_create, node_value } from "nodes";
function result(): int64 { const n = node_create(int32(-1)); return int64(node_value(n)); }`
	if err := os.WriteFile(filepath.Join(dir, "main.pome"), []byte(main), 0600); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "program")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	source := cImportOptions(t, dir, output).Source
	source.Emit, source.Executable = "cpp", true
	source.KoichiroIncludeDirs = []string{dir}
	generated, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	observed, err := nativefailstoptest.ObserveCPP(generated)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "observed.cpp")
	if err := os.WriteFile(path, observed, 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, path)
	object := buildCFixture(t, dir, filepath.Join(dir, "api.c"))
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-O2", "-I"+dir, path, object, "-o", output).CombinedOutput(); err != nil {
		t.Fatalf("compile null handle observer: %v %s", err, out)
	}
	if out, err := exec.CommandContext(ctx, output).CombinedOutput(); !nativefailstoptest.Stopped(err) || len(out) != 0 {
		t.Fatalf("expected null handle guard to stop before C access: %q, %v", out, err)
	}
}

func TestCPPFrontendCImportVerifiesImplementation(t *testing.T) {
	const header = `#include <stdint.h>
typedef struct Item Item;
/* @allocator test::item { alloc: item_create, free: item_destroy } */
/* @owns(ret) */
/* @nullable */
Item *item_create(int32_t value);
/* @frees(item) */
void item_destroy(Item *item);
/* @borrows(item) */
int32_t item_value(const Item *item);
`
	const good = `// @koichiro file
// @initcheck file
#include "item.h"
#include <stdlib.h>
struct Item { int32_t value; };
Item *item_create(int32_t value) {
  /* @mem test::memory { alloc: malloc, free: free, owner: item } */
  Item *item = malloc(sizeof *item);
  if (!item) return NULL;
  item->value = value;
  return item;
}
void item_destroy(Item *item) { free(item); }
int32_t item_value(const Item *item) { return item->value; }
`
	for _, c := range []struct{ name, old, new, message string }{
		{"verified", "", "", ""},
		{"static storage as owner", "  /* @mem", "  if (value == 1) { static Item storage; return &storage; }\n  /* @mem", "CONTRACT_NOT_HONORED"},
		{"unproven owner", "  /* @mem", "  if (value == 1) { extern Item *factory(void); return factory(); }\n  /* @mem", "OWNED_RETURN_UNPROVEN"},
		{"early return leak", "item->value = value;", "if (value < 0) return NULL; item->value = value;", "LEAK"},
		{"borrow freed", "{ return item->value; }", "{ int32_t v = item->value; free((void *)item); return v; }", "C implementation"},
		{"not adopted", "// @koichiro file\n", "", "not verified by Koichiro"},
		{"missing body", "int32_t item_value(const Item *item) { return item->value; }\n", "", "item_value is not verified"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			implementation := strings.Replace(good, c.old, c.new, 1)
			main := `import c { item_create, item_destroy, item_value } from "items";
function result(): int64 { const i = item_create(int32(42)); const v = item_value(i); item_destroy(i); return int64(v); }`
			for name, data := range map[string]string{"item.h": header, "item.c": implementation, "main.pome": main} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			writeCProject(t, dir, cppbindings.CHeader{Name: "items", Header: "item.h", Implementation: []string{"item.c"}})
			output := filepath.Join(dir, "program")
			opts := cImportOptions(t, dir, output)
			if c.message != "" {
				source := opts.Source
				source.Emit = "cpp"
				if _, err := sourcecompiler.Generate(context.Background(), source, nil); err == nil || !strings.Contains(err.Error(), c.message) {
					t.Fatalf("wanted %q, got %v", c.message, err)
				} else {
					t.Log(err)
				}
				return
			}
			buildCFixture(t, dir, filepath.Join(dir, "item.c"))
			if err := nativebuild.Build(context.Background(), opts, os.Stderr); err != nil {
				t.Fatal(err)
			}
			if got, err := exec.Command(output).Output(); err != nil || string(got) != "42\n" {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}

// `c` stays available as an ordinary source identifier.
func TestCPPFrontendCImportContextualName(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{
		"value.pome": "export default function value(): int64 { return 42; }\n",
		"main.pome":  "import c from \"./value.pome\";\nfunction result(): int64 { return c(); }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t),
		SourceFile: filepath.Join(dir, "main.pome"), Emit: "cpp", Koichiro: os.Getenv("KIR_KOICHIRO")}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestValidateCHeaders(t *testing.T) {
	valid := cppbindings.CHeader{Name: "lib", Header: "lib.h", TrustReason: "Reviewed."}
	if err := cppbindings.ValidateCHeaders([]cppbindings.CHeader{valid}); err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(*cppbindings.CHeader){
		"name":           func(h *cppbindings.CHeader) { h.Name = "a-b" },
		"parent":         func(h *cppbindings.CHeader) { h.Header = "../lib.h" },
		"contracts":      func(h *cppbindings.CHeader) { h.Contracts = "/abs.h" },
		"trust":          func(h *cppbindings.CHeader) { h.TrustReason = " " },
		"implementation": func(h *cppbindings.CHeader) { h.Implementation = []string{"--version"} },
		"no outputs":     func(h *cppbindings.CHeader) { h.Functions = []cppbindings.CFunction{{Name: "f"}} },
		"output": func(h *cppbindings.CHeader) {
			h.Functions = []cppbindings.CFunction{{Name: "f", Outputs: []string{"a", "a"}}}
		},
	} {
		header := valid
		edit(&header)
		if cppbindings.ValidateCHeaders([]cppbindings.CHeader{header}) == nil {
			t.Errorf("%s: invalid header accepted", name)
		}
	}
	if cppbindings.ValidateCHeaders([]cppbindings.CHeader{valid, valid}) == nil {
		t.Error("duplicate library accepted")
	}
}

package cppfrontendtest

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
)

// copyCDirectFixture copies the direct-binding fixture into a private directory.
func copyCDirectFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"api.h", "api.c", "main.pome", "pomec.json", "reference.c"} {
		data, err := os.ReadFile(filepath.Join("testdata", "c_direct", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func checkCReferenceKoichiro(t *testing.T, dir string, sources ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	args := append([]string{"--format=json"}, sources...)
	args = append(args, "--", "-x", "c", "-std=c17", "-I"+dir)
	out, err := exec.CommandContext(ctx, os.Getenv("KIR_KOICHIRO"), args...).Output()
	var report struct {
		Findings []json.RawMessage `json:"findings"`
		Coverage struct {
			UnsafeVouches []json.RawMessage `json:"unsafeVouches"`
		} `json:"coverage"`
	}
	if err != nil || json.Unmarshal(out, &report) != nil || report.Findings == nil || len(report.Findings) != 0 || len(report.Coverage.UnsafeVouches) != 0 {
		t.Fatalf("C reference Koichiro gate: %v %s", err, out)
	}
}

// The direct forms lend the caller's storage, keep the C status of a T **
// allocator and pass a retained function pointer. Handles are owned by
// default and released at scope exit. The selected adapters keep their copy
// and record behavior.
func TestCPPFrontendCDirectBindings(t *testing.T) {
	dir := copyCDirectFixture(t)
	object := buildCFixture(t, dir, filepath.Join(dir, "api.c"), "-std=c17")

	checkCReferenceKoichiro(t, dir, filepath.Join(dir, "reference.c"))
	reference := filepath.Join(dir, "reference")
	if out, err := exec.Command("clang", "-std=c17", "-Wall", "-Wextra", "-Werror", "-I"+dir,
		filepath.Join(dir, "reference.c"), object, "-o", reference).CombinedOutput(); err != nil {
		t.Fatalf("compile C reference: %v\n%s", err, out)
	}
	if got, err := exec.Command(reference).Output(); err != nil || string(got) != "42\n" {
		t.Fatalf("C reference printed %q, %v", got, err)
	}

	output := filepath.Join(dir, "program")
	opts := cImportOptions(t, dir, output)
	ctx := context.Background()
	source := opts.Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	code := string(generated)
	for _, fragment := range []string{
		// Direct rows: the caller's std::array storage is passed as C rows.
		"const int (*const p0_rows)[3] = reinterpret_cast<const int (*)[3]>(p0.data());",
		"int (*const p0_rows)[3] = reinterpret_cast<int (*)[3]>(p0.data());",
		"static_assert(std::is_standard_layout_v<std::array<std::int32_t, 3>>",
		// The copy adapter still builds temporary C rows and writes them back.
		"const int p0_rows[2][3] = {",
		"p0[1][2] = static_cast<std::int32_t>(p0_rows[1][2]);",
		// Nullable direct buffer: empty is null, otherwise at least the extent.
		"if (p0_count != 0U && p0_count < 2ULL) kir_trap();",
		// T ** direct form: an empty owner receives the handle after the call.
		"if (p1.present()) kir_trap();",
		"p1 = Slot(v1);",
		"inline Slot null_Slot() noexcept",
		// Owned by default: the destructor releases a live handle.
		"if (value_ != nullptr) static_cast<void>(::slot_close(std::exchange(value_, nullptr)));",
	} {
		if !strings.Contains(code, fragment) {
			t.Errorf("missing generated fragment %q", fragment)
		}
	}
	if strings.Contains(code, "if (value_ != nullptr) kir_trap();") {
		t.Error("default handle was generated with manual release")
	}

	if err := nativebuild.Build(ctx, opts, os.Stderr); err != nil {
		t.Fatal(err)
	}
	if got, err := exec.Command(output).Output(); err != nil || string(got) != "42\n" {
		t.Fatalf("got %q, %v", got, err)
	}
	checkNativeModesWithObjects(t, generated, "", "42\n", nil, []string{"O0", "asan", "lsan", "valgrind"}, []string{object}, "-I"+dir)
}

// writeCDirectProject rewrites the fixture project after edit.
func writeCDirectProject(t *testing.T, dir string, edit func(*cppbindings.CHeader)) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "pomec.json"))
	if err != nil {
		t.Fatal(err)
	}
	var project struct {
		CHeaders []cppbindings.CHeader `json:"cHeaders"`
	}
	if err := json.Unmarshal(data, &project); err != nil {
		t.Fatal(err)
	}
	header := project.CHeaders[0]
	edit(&header)
	writeCProject(t, dir, header)
}

// selectSlotRelease sets the release policy of Slot handles.
func selectSlotRelease(release string) func(*cppbindings.CHeader) {
	return func(h *cppbindings.CHeader) {
		h.Handles = []cppbindings.CHandlePolicy{{Type: "Slot", Release: release}}
	}
}

// Contract violations of the direct forms stop before C observes them. A
// manual handle that is still live when its owner is destroyed or replaced
// stops the program instead of leaking.
func TestCPPFrontendCDirectBindingTraps(t *testing.T) {
	dir := copyCDirectFixture(t)
	writeCDirectProject(t, dir, selectSlotRelease(cppbindings.CHandleManual))
	object := buildCFixture(t, dir, filepath.Join(dir, "api.c"), "-std=c17")
	for _, c := range []struct{ name, body string }{
		{"replaced live handle", `let s = slot_create(int32_t(1)); s = slot_create(int32_t(2)); const v = slot_value(s); slot_close(s); return int64_t(v);`},
		{"live output handle", `let s = slot_create(int32_t(1)); const status = slot_open(int32_t(2), s); slot_close(s); return int64_t(status);`},
		{"released on one path", `const s = slot_create(int32_t(1)); if (slot_value(s) > int32_t(5)) { slot_close(s); } return 0;`},
		{"short nullable array", `const one: Array<uint8_t> = [uint8_t(1)]; return int64_t(optional_identity(one));`},
	} {
		t.Run(c.name, func(t *testing.T) {
			main := `import c { slot_create, slot_open, slot_close, slot_value, optional_identity } from "direct";
function result(): int64_t { ` + c.body + ` }`
			path := filepath.Join(dir, "main.pome")
			if err := os.WriteFile(path, []byte(main), 0600); err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(dir, "trap")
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
			cpp := filepath.Join(dir, "observed.cpp")
			if err := os.WriteFile(cpp, observed, 0600); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-O2", "-I"+dir, cpp, object, "-o", output).CombinedOutput(); err != nil {
				t.Fatalf("compile: %v %s", err, out)
			}
			if out, err := exec.CommandContext(ctx, output).CombinedOutput(); !nativefailstoptest.Stopped(err) || len(out) != 0 {
				t.Fatalf("expected a fail-stop: %q, %v", out, err)
			}
		})
	}
}

// Adapter selections are validated against the C declaration.
func TestCPPFrontendCDirectBindingRejections(t *testing.T) {
	extent := uint64(2)
	for _, c := range []struct {
		name    string
		edit    func(*cppbindings.CHeader)
		imports string
		want    string
	}{
		{"copy adapter on a scalar buffer", func(h *cppbindings.CHeader) {
			h.Functions = append(h.Functions, cppbindings.CFunction{Name: "optional_record_sum",
				Buffers: []cppbindings.CBuffer{{Pointer: "values", Extent: &extent, Adapter: cppbindings.CAdapterCopyRows}}})
		}, "optional_record_sum", "requires a pointer to fixed C rows"},
		{"handle result without T **", func(h *cppbindings.CHeader) {
			h.Functions = append(h.Functions, cppbindings.CFunction{Name: "slot_create", Adapter: cppbindings.CAdapterHandleResult})
		}, "slot_create", "writes its handle through T **"},
		{"policy for an unknown handle", func(h *cppbindings.CHeader) {
			h.Handles = []cppbindings.CHandlePolicy{{Type: "Missing", Release: "scope"}}
		}, "slot_live", "not an @allocator handle type"},
		{"record adapter without nullable", func(h *cppbindings.CHeader) {
			h.Functions[5].Buffers[0].Nullable = false
		}, "optional_record_sum", "requires a nullable buffer"},
		{"nullable direct rows", func(h *cppbindings.CHeader) {
			h.Functions = append(h.Functions, cppbindings.CFunction{Name: "row_identity",
				Buffers: []cppbindings.CBuffer{{Pointer: "rows", Extent: &extent, Nullable: true}}})
		}, "row_identity", "non-nullable fixed rows"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := copyCDirectFixture(t)
			data, err := os.ReadFile(filepath.Join(dir, "pomec.json"))
			if err != nil {
				t.Fatal(err)
			}
			var project struct {
				CHeaders []cppbindings.CHeader `json:"cHeaders"`
			}
			if err := json.Unmarshal(data, &project); err != nil {
				t.Fatal(err)
			}
			header := project.CHeaders[0]
			c.edit(&header)
			// Keep one entry per function, as the project validator requires.
			seen := map[string]bool{}
			var functions []cppbindings.CFunction
			for i := len(header.Functions) - 1; i >= 0; i-- {
				if f := header.Functions[i]; !seen[f.Name] {
					seen[f.Name] = true
					functions = append([]cppbindings.CFunction{f}, functions...)
				}
			}
			header.Functions = functions
			// Contract shape errors stop when the project is read.
			if err := cppbindings.ValidateCHeaders([]cppbindings.CHeader{header}); err != nil {
				if !strings.Contains(err.Error(), c.want) {
					t.Fatalf("wanted %q, got %v", c.want, err)
				}
				return
			}
			writeCProject(t, dir, header)
			main := `import c { ` + c.imports + ` } from "direct";
function result(): int64_t { return 0; }`
			if err := os.WriteFile(filepath.Join(dir, "main.pome"), []byte(main), 0600); err != nil {
				t.Fatal(err)
			}
			source := cImportOptions(t, dir, filepath.Join(dir, "unused")).Source
			source.Emit = "cpp"
			if _, err := sourcecompiler.Generate(context.Background(), source, nil); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("wanted %q, got %v", c.want, err)
			}
		})
	}
}

// Manual release is selected per handle type; "explicit" is its earlier
// spelling. A handle from an allocator that is never released, moved or
// returned is rejected at compile time.
func TestCPPFrontendCDirectManualHandleRejections(t *testing.T) {
	for _, c := range []struct{ name, release, body string }{
		{"unreleased handle", cppbindings.CHandleManual, `const s = slot_create(int32_t(1)); return int64_t(slot_value(s));`},
		{"unreleased in a nested block", "explicit", `if (slot_live() == int32_t(0)) { const s = slot_create(int32_t(1)); return int64_t(slot_value(s)); } return 0;`},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := copyCDirectFixture(t)
			writeCDirectProject(t, dir, selectSlotRelease(c.release))
			main := `import c { slot_create, slot_close, slot_value, slot_live } from "direct";
function result(): int64_t { ` + c.body + ` }`
			if err := os.WriteFile(filepath.Join(dir, "main.pome"), []byte(main), 0600); err != nil {
				t.Fatal(err)
			}
			source := cImportOptions(t, dir, filepath.Join(dir, "unused")).Source
			source.Emit = "cpp"
			if _, err := sourcecompiler.Generate(context.Background(), source, nil); err == nil || !strings.Contains(err.Error(), "never released, moved or returned") {
				t.Fatalf("wanted a missing-release error, got %v", err)
			}
		})
	}
}

// Owned handles that are never released explicitly, replaced while live or
// left in an output owner are released by their owners, without leaks.
func TestCPPFrontendCDirectOwnedHandles(t *testing.T) {
	dir := copyCDirectFixture(t)
	writeCDirectProject(t, dir, selectSlotRelease("scope"))
	object := buildCFixture(t, dir, filepath.Join(dir, "api.c"), "-std=c17")
	main := `import c { Slot, nullSlot, slot_create, slot_open, slot_value, slot_live } from "direct";
function unreleased(): int32_t { const s = slot_create(int32_t(1)); return slot_value(s); }
function replaced(): int32_t { let s = slot_create(int32_t(1)); s = slot_create(int32_t(2)); return slot_value(s); }
function output(): int32_t { let s = nullSlot(); const status = slot_open(int32_t(3), s); return status + slot_value(s); }
function result(): int64_t {
  const total = unreleased() + replaced() + output();
  if (slot_live() != int32_t(0)) { return -1; }
  return int64_t(total);
}`
	if err := os.WriteFile(filepath.Join(dir, "main.pome"), []byte(main), 0600); err != nil {
		t.Fatal(err)
	}
	source := cImportOptions(t, dir, filepath.Join(dir, "unused")).Source
	source.Emit, source.Executable = "cpp", true
	source.KoichiroIncludeDirs = []string{dir}
	generated, err := sourcecompiler.GenerateChecked(context.Background(), source, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeModesWithObjects(t, generated, "", "6\n", nil, []string{"O0", "asan", "lsan", "valgrind"}, []string{object}, "-I"+dir)
}

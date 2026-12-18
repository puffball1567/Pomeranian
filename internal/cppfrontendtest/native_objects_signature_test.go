package cppfrontendtest

import (
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendNativeObjectsSignatures(t *testing.T) {
	data, err := generateCPPImport(t, `import cpp {Create,Read,Add} from "counter";function result():int64{let c=Create(1);Add(c,2);return Read(c);}`, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeCounterCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/native_counter.hpp")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, from, to string
		accepted       bool
	}{
		{"exact move-only class", "", "", true},
		{"copy constructor behind noncopyable owner", "Counter(const Counter&) = delete;", "Counter(const Counter&) = default;", true},
		{"throwing move", "Counter(Counter&& other) noexcept", "Counter(Counter&& other)", false},
		{"throwing assignment", "operator=(Counter&& other) noexcept", "operator=(Counter&& other)", false},
		{"throwing destructor", "~Counter() noexcept", "~Counter() noexcept(false)", false},
		{"throwing constructor", "Counter(std::int64_t n) noexcept", "Counter(std::int64_t n)", false},
		{"wrong constness", "read() const noexcept", "read() noexcept", false},
		{"throwing method", "read() const noexcept", "read() const", false},
		{"wrong argument width", "add(std::int64_t n)", "add(std::int32_t n)", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			h := strings.Replace(string(header), test.from, test.to, 1)
			if test.from != "" && h == string(header) {
				t.Fatal("signature fixture replacement not applied")
			}
			if err := os.WriteFile(filepath.Join(dir, "native_counter.hpp"), []byte(h), 0600); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "program.cpp")
			if err := os.WriteFile(path, cpp, 0600); err != nil {
				t.Fatal(err)
			}
			// Each mutated header is checked before asking a C++ compiler to parse it.
			probe := filepath.Join(dir, "probe.cpp")
			if err := os.WriteFile(probe, []byte("// @koichiro\n#include \"native_counter.hpp\"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", probe, "--", "-std=c++20").Output()
			var report struct {
				Findings []json.RawMessage `json:"findings"`
			}
			if err != nil || json.Unmarshal(out, &report) != nil || report.Findings == nil || len(report.Findings) != 0 {
				t.Fatalf("signature Koichiro gate: %v %s", err, out)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			out, err = exec.CommandContext(ctx, "clang++", "-std=c++20", "-fsyntax-only", path).CombinedOutput()
			if ctx.Err() != nil {
				t.Fatal(ctx.Err())
			}
			if (err == nil) != test.accepted {
				t.Fatalf("accepted=%v want %v: %s", err == nil, test.accepted, out)
			}
		})
	}
}

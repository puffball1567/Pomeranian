package bindingcli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	d := t.TempDir()
	header := filepath.Join(d, "api.hpp")
	const headerSource = `#include <cstdint>
namespace api {std::uint64_t sum(std::uint64_t,std::uint64_t) noexcept(POME_ENABLE == 1 && POME_WIDTH == 64);}
`
	if err := os.WriteFile(header, []byte(headerSource), 0600); err != nil {
		t.Fatal(err)
	}
	p := cppbindings.DiscoveryPlan{Version: 1, Library: "api", Header: "api.hpp", Functions: []cppbindings.DiscoverySelection{{Name: "Sum", Symbol: "api::sum", TrustReason: "Reviewed scalar-only API."}}}
	b, _ := json.Marshal(p)
	plan := filepath.Join(d, "plan.json")
	if err := os.WriteFile(plan, b, 0600); err != nil {
		t.Fatal(err)
	}
	var out, diagnostic bytes.Buffer
	args := []string{"-plan", plan, "-I", d, "-D", "POME_ENABLE=1", "-D", "POME_WIDTH=64"}
	if err := Run(context.Background(), args, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	if _, err := cppbindings.Decode(bytes.NewReader(out.Bytes())); err != nil {
		t.Fatal(err)
	}
	canonical := append([]byte(nil), out.Bytes()...)
	for _, name := range []string{"pomeranian-bindings", "hakuryu-bindings"} {
		out.Reset()
		if err := RunNamed(context.Background(), name, args, &out, &diagnostic); err != nil || !bytes.Equal(canonical, out.Bytes()) {
			t.Fatalf("%s catalog differs: %v", name, err)
		}
	}
	out.Reset()
	if err := Run(context.Background(), []string{"-plan", plan, "-I", d, "-D", "POME_ENABLE=0", "-D", "POME_WIDTH=64"}, &out, &diagnostic); err == nil || out.Len() != 0 || !strings.Contains(err.Error(), "Clang binding signature validation failed") {
		t.Fatalf("potentially throwing macro configuration emitted bindings: %v", err)
	}
	for _, args := range [][]string{nil, {"-unknown"}, {"-plan", plan, "extra"}, {"-plan", filepath.Join(d, "missing")}, {"-plan", plan, "-clang", filepath.Join(d, "missing-clang")}} {
		out.Reset()
		if err := Run(context.Background(), args, &out, &diagnostic); err == nil || out.Len() != 0 {
			t.Fatal("failure emitted partial catalog", args, err)
		}
	}
}

func TestCommandNamesShareOptions(t *testing.T) {
	var canonical string
	for _, name := range []string{"pomeranian-bindings", "hakuryu-bindings"} {
		var out, diagnostic bytes.Buffer
		err := RunNamed(context.Background(), name, []string{"-h"}, &out, &diagnostic)
		label := "Usage of " + name + ":\n"
		if !errors.Is(err, flag.ErrHelp) || out.Len() != 0 || !strings.HasPrefix(diagnostic.String(), label) {
			t.Fatalf("%s help: %v %s", name, err, diagnostic.String())
		}
		options := strings.TrimPrefix(diagnostic.String(), label)
		if canonical == "" {
			canonical = options
		} else if options != canonical {
			t.Fatalf("%s options differ", name)
		}
		out.Reset()
		if err := RunNamed(context.Background(), name, nil, &out, &diagnostic); err == nil || !strings.HasPrefix(err.Error(), "usage: "+name+" ") || out.Len() != 0 {
			t.Fatalf("%s usage: %v", name, err)
		}
	}
}

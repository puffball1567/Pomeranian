package cppfrontendtest

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/freestandingaudit"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCPPFrontendFreestandingObjectAudit(t *testing.T) {
	dir := t.TempDir()
	compile := func(name, source string) string {
		t.Helper()
		path := filepath.Join(dir, name+".cpp")
		object := filepath.Join(dir, name+".o")
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{"-std=c++20", "-ffreestanding", "-fno-builtin", "-fno-stack-protector", "-fno-exceptions", "-fno-rtti", "-fstack-usage", "-O2", "-c", path, "-o", object}
		if output, err := exec.Command("clang++", args...).CombinedOutput(); err != nil {
			t.Fatalf("compile %s: %v %s", name, err, output)
		}
		return object
	}
	good := compile("good", `extern "C" int kernel_entry() noexcept { return 17; }`)
	report, err := freestandingaudit.Inspect(good, "EM_X86_64", "kernel_entry")
	if err != nil || report.TextBytes == 0 || report.DataBytes != 0 || report.BSSBytes != 0 {
		t.Fatalf("valid core object rejected: %+v %v", report, err)
	}
	goodUsage := strings.TrimSuffix(good, ".o") + ".su"
	usage, err := freestandingaudit.InspectStackUsage(goodUsage, 4096)
	if err != nil || usage.FrameCount == 0 {
		contents, _ := os.ReadFile(goodUsage)
		t.Fatalf("valid static stack usage rejected: %+v %v: %q", usage, err, contents)
	}
	report.StackUsage = &usage
	if _, err := freestandingaudit.Inspect(good, "EM_AARCH64", "kernel_entry"); err == nil {
		t.Fatal("wrong target machine accepted")
	}
	if _, err := freestandingaudit.Inspect(good, "EM_X86_64", "other_entry"); err == nil {
		t.Fatal("missing entry accepted")
	}
	for _, test := range []struct {
		name, source, want string
	}{
		{"undefined", `extern "C" int external(); extern "C" int kernel_entry() noexcept { return external(); }`, "undefined object symbols"},
		{"data", `int mutable_state = 1; extern "C" int kernel_entry() noexcept { return mutable_state; }`, "writable static storage"},
		{"bss", `int mutable_state; extern "C" int kernel_entry() noexcept { return mutable_state; }`, "writable static storage"},
	} {
		t.Run(test.name, func(t *testing.T) {
			object := compile(test.name, test.source)
			if _, err := freestandingaudit.Inspect(object, "EM_X86_64", "kernel_entry"); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("unsafe object accepted or wrong diagnostic: %v", err)
			}
		})
	}
	largeFrame := compile("large_frame", `extern "C" int kernel_entry(int x) noexcept { volatile unsigned char scratch[256]{}; scratch[x & 255] = 1; return scratch[0]; }`)
	if _, err := freestandingaudit.InspectStackUsage(strings.TrimSuffix(largeFrame, ".o")+".su", 32); err == nil {
		t.Fatal("oversize static frame accepted")
	}
	output, err := exec.Command("go", "run", "-buildvcs=false", "../../tools/kir-audit", "-machine", "EM_X86_64", "-entry", "kernel_entry", "-stack-usage", goodUsage, "-max-stack-frame-bytes", "4096", good).CombinedOutput()
	if err != nil {
		t.Fatalf("audit command: %v %s", err, output)
	}
	var commandReport freestandingaudit.Report
	if err := json.Unmarshal(output, &commandReport); err != nil || !reflect.DeepEqual(commandReport, report) {
		t.Fatalf("audit command report mismatch: %v %+v", err, commandReport)
	}
}

package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func TestCPPFrontendTextBase64(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testTextBase64Inputs)
	matrix := t.Run("Matrix", func(t *testing.T) {
		rows := textBase64Inputs()
		checkTextMethodMatrix(t, textBase64Files(), textBase64Fields, rows, textBase64Expected)
		t.Logf("%d rows × 16 full fields × method/stdlib surfaces match handwritten Go; all 65536 two-byte payloads and all 4096 two-sextet tails in both alphabets", len(rows))
	})
	effects := t.Run("Effects", testTextBase64Effects)
	library := t.Run("Library", testTextBase64Library)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/text-base64.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(data)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	})
	previous := t.Run("PreviousInputs", func(t *testing.T) {
		t.Run("Hex", testTextHexInputs)
		t.Run("Snapshots", testSequenceSnapshotInputs)
	})
	if !inputs || !matrix || !effects || !library || !example || !previous {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := textBase64CompilerInputs(t)
		checkFrontendModuleMemoryCases(t, cases)
		t.Logf("%d Base64 module graphs", len(cases))
	})
}

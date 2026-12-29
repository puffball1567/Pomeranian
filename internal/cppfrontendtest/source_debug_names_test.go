package cppfrontendtest

import (
	"path/filepath"
	"regexp"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendDebugNamesAcrossModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.pome":  `import { answer } from "./parts.pome"; function result(): int64 { return answer() }`,
		"parts.pome": `export function answer(): int64 { return 42 }`,
	})
	frontend := buildFrontend(t)
	entry := filepath.Join(dir, "main.pome")
	name := regexp.MustCompile(`\bkir_executable_[0-9]+_answer\(`)
	for _, debug := range []bool{false, true} {
		args := []string{"--source-file", entry}
		if debug {
			args = append(args, "--source-locations")
		}
		raw, diagnostic, err := invoke(t, frontend, "", args...)
		if err != nil {
			t.Fatalf("frontend: %v: %s", err, diagnostic)
		}
		module, err := kir.Decode(raw)
		if err != nil {
			t.Fatal(err)
		}
		cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		labelled := name.Match(cpp)
		if labelled != debug {
			t.Fatalf("source name present = %t, debug = %t", labelled, debug)
		}
	}
}

package cppfrontendtest

import (
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/internal/sourcepackages"
)

func TestCPPFrontendInstalledPackageImportAliases(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("source package installation requires Linux")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("Git is required")
	}
	root := writeSourceModules(t, map[string]string{
		"mathkit/index.pome": `export type Word = int64;
export const Offset: Word = 2;
export function twice(value: Word): Word { return value * 2; }`,
		"app/pomec.json": `{"version":1,"entry":"main.pome"}`,
		"app/input.pome": `export const Seed: int64 = 20;`,
		"app/main.pome": `import { Seed as start } from "./input.pome";
import { twice as scaleByTwo, Offset as bias } from "mathkit";
import type { Word as Result } from "mathkit";
function result(): Result { return scaleByTwo(start) + bias; }`,
		"app/duplicate.pome": `import { twice as local } from "mathkit";
import { Seed as local } from "./input.pome";
function result(): int64 { return 0; }`,
		"app/missing.pome": `import { absent as local } from "mathkit";
function result(): int64 { return 0; }`,
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	repository := filepath.Join(root, "mathkit")
	for _, args := range [][]string{
		{"init", "--quiet"}, {"add", "--", "index.pome"},
		{"-c", "user.name=Package Test", "-c", "user.email=packages@example.invalid", "commit", "-qm", "Initial release"},
		{"tag", "v1.0.0"},
	} {
		command := exec.CommandContext(ctx, git, args...)
		command.Dir = repository
		if out, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	app := filepath.Join(root, "app")
	project := filepath.Join(app, "pomec.json")
	if err := sourcepackages.Manage(ctx, sourcepackages.Options{
		Project: project, Action: "install", Arguments: []string{"mathkit", "../mathkit", "1.0.0"},
	}, io.Discard); err != nil {
		t.Fatal(err)
	}
	cancel()
	frontend := buildFrontend(t)
	for _, item := range []struct{ file, want string }{
		{"duplicate.pome", "duplicate source import binding: local"},
		{"missing.pome", "source function or constant is not exported: absent"},
	} {
		t.Run(item.file, func(t *testing.T) {
			_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
				Frontend: frontend, SourceFile: filepath.Join(app, item.file), PackageProject: project, Emit: "kir",
			}, nil)
			if err == nil || !strings.Contains(err.Error(), item.want) {
				t.Fatalf("got %v, want %q", err, item.want)
			}
		})
	}
	generated, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: frontend, SourceFile: filepath.Join(app, "main.pome"), PackageProject: project,
		Emit: "cpp", Executable: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	reference := writeSourceModules(t, map[string]string{"reference.cpp": `// @koichiro
// @spatial
// @initcheck
#include <cstdint>
#include <iostream>

std::int64_t twice(std::int64_t value) { return value * 2; }
int main() { std::cout << twice(20) + 2 << '\n'; }
`})
	cpp := filepath.Join(reference, "reference.cpp")
	checkNativeOwnerKoichiro(t, cpp)
	binary := filepath.Join(reference, "reference")
	if out, err := exec.Command("clang++", "-std=c++20", cpp, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("compile reference: %v\n%s", err, out)
	}
	want, err := exec.Command(binary).Output()
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, generated, "", string(want), []string{"O2", "asan", "lsan", "valgrind"})
}

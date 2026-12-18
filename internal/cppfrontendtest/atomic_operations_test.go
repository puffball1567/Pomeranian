package cppfrontendtest

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendAtomicOperations(t *testing.T) {
	root := writeSourceModules(t, map[string]string{
		"main.pome": `function result(): int64 {
  let counter: int32 = 20;
  atomicStore(counter, counter + 3, "release");
  const loaded = atomicLoad(counter, "acquire");
  const added = atomicFetchAdd(counter, 2, "acq_rel");
  const exchanged = atomicExchange(counter, atomicFetchSub(counter, 1, "relaxed"), "seq_cst");
  let sequence: int32 = 9;
  const ordered = atomicFetchAdd(sequence, 1, "relaxed") * 100 + atomicLoad(sequence, "relaxed");
  let u: uint32 = 4294967295;
  let s: int64 = 9223372036854775807;
  let wide: uint64 = 0;
  if (atomicFetchAdd(u, 1, "relaxed") != uint32(4294967295) || atomicLoad(u, "seq_cst") != uint32(0)) { return 0; }
  if (atomicFetchAdd(s, 1, "relaxed") != int64(9223372036854775807) || atomicLoad(s, "relaxed") != int64(-9223372036854775808)) { return 0; }
  if (atomicFetchSub(wide, 1, "release") != uint64(0) || atomicLoad(wide, "acquire") != uint64(18446744073709551615)) { return 0; }
  return int64(loaded + added + exchanged + atomicLoad(counter, "seq_cst") + ordered);
}`,
		"reference.cpp": `// @koichiro file
// @spatial file
// @initcheck file
#include <atomic>
#include <cstdint>
#include <iostream>
#include <limits>

int main() {
  std::atomic<std::int32_t> counter{20};
  counter.store(counter.load(std::memory_order_relaxed) + 3, std::memory_order_release);
  auto loaded = counter.load(std::memory_order_acquire);
  auto added = counter.fetch_add(2, std::memory_order_acq_rel);
  auto desired = counter.fetch_sub(1, std::memory_order_relaxed);
  auto exchanged = counter.exchange(desired, std::memory_order_seq_cst);
  std::atomic<std::int32_t> sequence{9};
  auto old = sequence.fetch_add(1, std::memory_order_relaxed);
  auto ordered = old * 100 + sequence.load(std::memory_order_relaxed);
  std::atomic<std::uint32_t> u{std::numeric_limits<std::uint32_t>::max()};
  std::atomic<std::int64_t> s{std::numeric_limits<std::int64_t>::max()};
  std::atomic<std::uint64_t> wide{0};
  if (u.fetch_add(1, std::memory_order_relaxed) != std::numeric_limits<std::uint32_t>::max() || u.load() != 0) return 1;
  if (s.fetch_add(1, std::memory_order_relaxed) != std::numeric_limits<std::int64_t>::max() || s.load() != std::numeric_limits<std::int64_t>::min()) return 1;
  if (wide.fetch_sub(1, std::memory_order_release) != 0 || wide.load(std::memory_order_acquire) != std::numeric_limits<std::uint64_t>::max()) return 1;
  std::cout << loaded + added + exchanged + counter.load() + ordered << '\n';
}`,
	})
	checkAtomicNativeReference(t, root, "1005\n")
}

func checkAtomicNativeReference(t *testing.T, root, expected string) {
	t.Helper()
	checkAtomicNativeReferenceModes(t, root, expected, []string{"O0", "O2", "gcc", "asan", "valgrind", "lsan"})
}

func checkAtomicNativeReferenceModes(t *testing.T, root, expected string, modes []string, flags ...string) {
	t.Helper()
	got, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(root, "main.pome"), Emit: "cpp", Executable: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ref := filepath.Join(root, "reference.cpp")
	checkNativeOwnerKoichiroFlags(t, flags, ref)
	program := filepath.Join(root, "reference")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	args := append([]string{"-std=c++20", "-Wall", "-Wextra", "-Werror", ref, "-o", program}, flags...)
	if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
		t.Fatalf("compile C++ reference: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, program).Output()
	if err != nil || string(want) != expected {
		t.Fatalf("C++ reference got %q: %v", want, err)
	}
	checkMapNativeModes(t, got, "", string(want), modes, flags...)
}

func TestCPPFrontendAtomicRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, c := range []struct{ name, body, message string }{
		{"uninitialized", `const y = atomicLoad(x,"seq_cst"); let x: int64 = 10; return y;`, "initialized mutable scalar binding"},
		{"constant", `const x: int64 = 10; return atomicLoad(x,"seq_cst");`, "initialized mutable scalar binding"},
		{"temporary", `return atomicLoad(10,"seq_cst");`, "initialized mutable scalar binding"},
		{"load order", `let x = 10; return atomicLoad(x,"release");`, "invalid for atomic-load"},
		{"store order", `let x = 10; atomicStore(x,20,"acquire"); return x;`, "invalid for atomic-store"},
		{"dynamic order", `let x = 10; const order = "relaxed"; return atomicLoad(x,order);`, "string literal"},
		{"unsupported payload", `let x: float64 = 10.0; return int64(atomicLoad(x,"relaxed"));`, "requires a fixed-width integer or boolean"},
		{"mixed widths", `let x: int32 = 10; atomicStore(x,uint32(10),"release"); return int64(x);`, "operand must have the storage type"},
		{"missing storage", `return atomicLoad();`, "wrong storage"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, diagnostics, err := invoke(t, frontend, "function result(): int64 {"+c.body+"}")
			if err == nil || !strings.Contains(diagnostics, c.message) {
				t.Fatalf("got %v %q, want %q", err, diagnostics, c.message)
			}
		})
	}
}

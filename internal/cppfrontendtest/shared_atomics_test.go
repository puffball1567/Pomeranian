package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendSharedAtomics(t *testing.T) {
	reference, err := os.ReadFile("testdata/shared_atomics_reference.cpp")
	if err != nil {
		t.Fatal(err)
	}
	root := writeSourceModules(t, map[string]string{
		"main.pome": `import { Add, AfterPublication, Survive } from "./workers.pome";
type Counter = Atomic<int64>;

function oneRound(): int64 {
  const counter: Counter = new Atomic<int64>(0);
  if (!atomicHas(counter)) { return -1; }
  const left = startTask(Add, counter);
  const right = startTask(Add, counter);
  for (let i: int64 = 0; i < 32; i++) {
    atomicFetchAdd(counter, 1, "relaxed");
  }
  const a = taskJoin(left);
  const b = taskJoin(right);
  if (!a.ok || !b.ok || a.value != 32 || b.value != 32) { return -2; }
  const total = atomicLoad(counter, "acquire");
  if (!total.ok || total.value != 96) { return -3; }
  const bits = new Atomic<uint8>(12);
  if (atomicFetchOr(bits, 3, "relaxed").value != uint8(12) ||
      atomicFetchAnd(bits, 10, "acq_rel").value != uint8(15) ||
      atomicFetchXor(bits, 11, "release").value != uint8(10) ||
      atomicFetchSub(bits, 2, "relaxed").value != uint8(1) ||
      atomicLoad(bits, "acquire").value != uint8(255)) { return -10; }

  let ready = new Atomic<int64>(0);
  if (!atomicHas(ready)) { return -4; }
  const alias = ready;
  const first = startTask(AfterPublication, ready);
  const second = startTask(AfterPublication, ready);
  if (!atomicStore(alias, 20, "release") || !atomicNotifyAll(alias)) { return -5; }
  ready = null;
  const firstResult = taskJoin(first);
  const secondResult = taskJoin(second);
  if (!firstResult.ok || !secondResult.ok || firstResult.value != 20 || secondResult.value != 20) { return -6; }

  let flag = new Atomic<boolean>(false);
  if (!atomicHas(flag)) { return -7; }
  const survivor = startTask(Survive, flag);
  flag = null;
  const final = taskJoin(survivor);
  if (!final.ok || final.value != 6) { return -8; }

  const empty: Counter = null;
  const absent = atomicLoad(empty, "relaxed");
  const failure = atomicCompareExchange(empty, 0, 1, "seq_cst");
  if (atomicHas(empty) || absent.ok || absent.value != 0 || failure.ok || failure.exchanged || failure.observed != 0 ||
      atomicWait(empty, 0, "relaxed") || atomicStore(empty, 1, "relaxed") || atomicNotifyOne(empty) || atomicNotifyAll(empty)) { return -9; }
  return total.value + firstResult.value + secondResult.value + final.value;
}

function result(): int64 {
  let total = 0;
  for (let i = 0; i < 16; i++) {
    const round = oneRound();
    if (round < 0) { return round; }
    total += round;
  }
  return total;
}`,
		"workers.pome": `export function Add(counter: Atomic<int64>): int64 {
  for (let i = 0; i < 32; i++) {
    if (!atomicFetchAdd(counter, 1, "relaxed").ok) { return -1; }
  }
  return 32;
}

export function AfterPublication(flag: Atomic<int64>): int64 {
  if (!atomicWait(flag, 0, "acquire")) { return -1; }
  const current = atomicLoad(flag, "acquire");
  return current.ok ? current.value : -2;
}

export function Survive(flag: Atomic<boolean>): int64 {
  const changed = atomicCompareExchange(flag, false, true, "acq_rel");
  const mismatch = atomicCompareExchangeWeak(flag, false, false, "acquire");
  const value = atomicExchange(flag, false, "seq_cst");
  if (!changed.ok || !changed.exchanged || changed.observed || !mismatch.ok || mismatch.exchanged || !mismatch.observed ||
      !value.ok || !value.value) { return -1; }
  return atomicNotifyOne(flag) ? 6 : -2;
}`,
		"reference.cpp": string(reference),
	})
	checkAtomicNativeReferenceModes(t, root, "2272\n", []string{"O0", "O2", "gcc", "asan", "valgrind", "lsan", "tsan"}, "-pthread")
}

func TestCPPFrontendSharedAtomicRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, c := range []struct{ name, source, want string }{
		{"unsupported payload", `function result(): int64 { const a = new Atomic<float64>(0.0); return 0; }`, "fixed-width integer or boolean"},
		{"constructor type", `function result(): int64 { const a = new Atomic<uint8>(uint16(0)); return 0; }`, "one value of its payload type"},
		{"wait order", `function result(): int64 { const a = new Atomic<int64>(0); atomicWait(a, 0, "release"); return 0; }`, "invalid for atomic-wait"},
		{"plain wait", `function result(): int64 { let a: int64 = 0; atomicWait(a, 0, "acquire"); return 0; }`, "require an Atomic handle"},
		{"aggregate payload", `type Bad = { lock: Atomic<boolean> }; function result(): int64 { return 0; }`, "Atomic aggregate storage"},
		{"C ABI", `export c function result(a: Atomic<int64>):int64 { return 0; }`, "public library parameter"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := writeSourceModules(t, map[string]string{"main.pome": c.source})
			options := sourcecompiler.Options{
				Frontend: frontend, SourceFile: filepath.Join(root, "main.pome"), Emit: "cpp",
			}
			if c.name == "C ABI" {
				options.Library = "atomics"
			}
			_, err := sourcecompiler.Generate(context.Background(), options, nil)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want %q", err, c.want)
			}
		})
	}
}

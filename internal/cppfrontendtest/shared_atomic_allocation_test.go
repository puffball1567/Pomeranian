package cppfrontendtest

import (
	"fmt"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendSharedAtomicAllocation(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.pome": `function result():int64 {
  let original = new Atomic<int32>(0);
  if (!atomicHas(original)) { return 0; }
  const alias = original;
  original = null;
  for (let i = 0; i < 32; i++) { atomicFetchAdd(alias, 1, "relaxed"); }
  const final = atomicLoad(alias, "relaxed");
  return final.ok ? int64(final.value) : -1;
}`}, "main.pome", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	harness := fmt.Sprintf(`
#include <cstdio>
#include <cstdlib>
static bool reject_allocation = false;
static std::size_t allocations = 0, releases = 0;
[[gnu::noinline]] void* operator new(std::size_t size) {
  if (reject_allocation) throw std::bad_alloc();
  if (void* p = std::malloc(size ? size : 1)) { ++allocations; return p; }
  throw std::bad_alloc();
}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept { if (p) ++releases; std::free(p); }
// @frees(p)
[[gnu::noinline]] void operator delete(void* p, std::size_t) noexcept { ::operator delete(p); }
int main() {
  for (int i = 0; i < 64; ++i) {
    const auto before = allocations, freed = releases;
    reject_allocation = true;
    const auto empty = %s();
    reject_allocation = false;
    if (empty != 0 || allocations != before || releases != freed) return 1;
    if (%s() != 32 || allocations != before + 1 || releases != freed + 1) return 2;
  }
  std::puts("ok");
}
`, m.Entry, m.Entry)
	checkMapNativeModes(t, append(cpp, []byte(harness)...), "", "ok\n", []string{"O0", "O2", "gcc"}, "-pthread")
}

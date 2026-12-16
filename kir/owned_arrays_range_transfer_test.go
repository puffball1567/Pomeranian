package kir

import "testing"

// The signed start and unsigned count are intentional. A negative start
// must be rejected before it can wrap to a valid offset on a narrow target.
func ownedRangeTransferModule() Module {
	m := ownedArrayModule()
	for _, item := range []struct{ op, name string }{
		{"dynamic-box-transfer-range", "transfer_interval"},
		{"dynamic-box-transfer-all", "transfer_entire"},
	} {
		f := ownedArrayTransferModule(item.op).Functions[3]
		f.Name, f.Symbol = item.name, item.name
		m.Functions = append(m.Functions, f)
	}
	return m
}

func TestOwnedArrayRangeTransferNativeSafety(t *testing.T) {
	code, err := EmitCPP(ownedRangeTransferModule())
	if err != nil {
		t.Fatal(err)
	}
	code = append(code, `
#include <cstdio>
using List = std::vector<kir_owned_scalar<std::int64_t>>;

static int interval(std::int64_t start, std::uint64_t count, bool spare) {
  List src, dest;
  if (spare) dest.reserve(8);
  dest.emplace_back(80);
  for (int i = 0; i < 4; ++i) src.emplace_back(i);
  const auto prefix = dest.front().borrow();
  const auto first = src.front().borrow();
  const auto last = src.back().borrow();
  const auto before = dest.capacity();
  const auto capacity = src.capacity();
  const bool valid = start >= 0 && start <= 4 && count <= static_cast<std::uint64_t>(4 - start);
  if (transfer_interval(dest, src, start, count) != valid) return 1;
  const auto n = valid ? count : 0;
  if (dest.size() != 1 + n || src.size() != 4 - n) return 2;
  if (src.capacity() != capacity || ((spare || !n) && dest.capacity() != before)) return 3;
  if (dest.front().read() != 80 || !prefix.same(dest.front().borrow())) return 4;
  std::size_t di = 1, si = 0;
  for (std::int64_t i = 0; i < 4; ++i) {
    const bool moved = valid && i >= start && static_cast<std::uint64_t>(i - start) < count;
    const auto& item = moved ? dest.at(di++) : src.at(si++);
    if (item.read() != i) return 5;
    if (i == 0 && !first.same(item.borrow())) return 6;
    if (i == 3 && !last.same(item.borrow())) return 7;
  }
  if (!transfer_entire(dest, src) || !src.empty() || dest.size() != 5) return 8;
  if (src.capacity() != capacity || !prefix.same(dest.front().borrow())) return 9;
  if (transfer_entire(dest, dest) || transfer_interval(dest, dest, 0, 0)) return 10;
  return 0;
}

int main() {
  for (bool spare : {false, true}) {
    for (std::int64_t start = -1; start <= 5; ++start) {
      for (std::uint64_t count = 0; count <= 5; ++count) {
        if (auto result = interval(start, count, spare)) return result;
      }
    }
    if (interval(std::numeric_limits<std::int64_t>::min(), 0, spare)) return 11;
    if (interval(0, std::numeric_limits<std::uint64_t>::max(), spare)) return 12;
  }
  std::puts("ok");
}
// @koichiro file
// @spatial
// @initcheck
`...)
	runForeignNativeMatrix(t, code, "", []byte("ok\n"))
}

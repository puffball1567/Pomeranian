package kir

import (
	"strings"
	"testing"
)

func TestOwnedArraySliceNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for count, name := range []string{"slice_all", "slice_from", "slice_interval"} {
		f := ownedArraySegmentModule("dynamic-box-extract-range", true).Functions[3]
		f.Name, f.Symbol = name, name
		f.Parameters = f.Parameters[:count+1]
		e := f.Body[0].Value
		e.Op, e.Arguments = "dynamic-slice", e.Arguments[:count+1]
		m.Functions = append(m.Functions, f)
	}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(code), "kir_box_out.push_back") {
		t.Fatal("slice still builds its result one element at a time")
	}
	code = append(code, `
#include <cstdio>
using List = std::vector<kir_owned_scalar<std::int64_t>>;

static List sequence(std::size_t n) {
  List values;
  for (std::size_t i = 0; i < n; ++i) values.emplace_back(static_cast<std::int64_t>(i));
  return values;
}

static bool matches(const List& result, std::int64_t first, std::int64_t last) {
  if (last <= first) return result.empty();
  if (result.size() != static_cast<std::size_t>(last - first)) return false;
  for (auto i = first; i < last; ++i) {
    if (result.at(static_cast<std::size_t>(i - first)).read() != i) return false;
  }
  return true;
}

int main() {
  constexpr std::array<std::int64_t, 9> offsets{
      std::numeric_limits<std::int64_t>::min(), -12, -4, -1, 0, 1, 3, 6,
      std::numeric_limits<std::int64_t>::max()};
  for (std::int64_t n = 0; n <= 8; ++n) {
    const auto clip = [n](std::int64_t p) {
      return p < 0 ? std::max(std::int64_t{0}, p + n) : std::min(n, p);
    };
    if (!matches(slice_all(sequence(n)), 0, n)) return 1;
    for (const auto start : offsets) {
      if (!matches(slice_from(sequence(n), start), clip(start), n)) return 2;
      for (const auto end : offsets) {
        auto values = sequence(n);
        const auto first = clip(start), last = clip(end);
        if (first < last) {
          const auto owner = values.at(static_cast<std::size_t>(first)).borrow();
          auto result = slice_interval(std::move(values), start, end);
          if (!matches(result, first, last) || !owner.same(result.front().borrow())) return 3;
        } else if (!slice_interval(std::move(values), start, end).empty()) return 4;
      }
    }
  }
  std::puts("ok");
}
// @koichiro file
// @spatial
// @initcheck
`...)
	runForeignNativeMatrix(t, code, "", []byte("ok\n"))
}

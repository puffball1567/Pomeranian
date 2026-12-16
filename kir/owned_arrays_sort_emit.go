package kir

import (
	"fmt"
	"strings"
)

func ownedArraySortCall(e Expression, values ...string) string {
	args := make([]string, 0, len(e.Arguments)-2+len(values))
	for i := 2; i < len(e.Arguments); i++ {
		args = append(args, fmt.Sprintf("kir_box_arg%d", i))
	}
	args = append(args, values...)
	return "kir_box_arg1(" + strings.Join(args, ", ") + ")"
}

// Sort bounded index runs before permuting the original owner handles. Each
// comparison consumes one index, including contradictory comparator results.
// Neither a comparator nor a key can manufacture a permutation index.
func emitCPPOwnedArraySort(e Expression, prefix string) string {
	var out strings.Builder
	out.WriteString(prefix)
	payload, _ := ownedArrayPayload(e.Arguments[0].Type)
	params, key, _ := FunctionInfo(e.Arguments[1].Type)
	keys := e.Op == "dynamic-box-sort-by"
	out.WriteString("const auto kir_sort_size = kir_box_arg0.size(); ")
	if keys {
		out.WriteString("if (kir_sort_size == 0) return 0; ")
		fmt.Fprintf(&out, "if (kir_sort_size == 1) { %s kir_sort_value = kir_box_arg0.at(0).read(); ", cppType(payload))
		args := []string{"std::move(kir_sort_value)"}
		if len(params) == len(e.Arguments) {
			args = append(args, "std::int64_t{0}")
		}
		fmt.Fprintf(&out, "(void)%s; return 1; } ", ownedArraySortCall(e, args...))
	} else {
		out.WriteString("if (kir_sort_size < 2) return static_cast<std::int64_t>(kir_sort_size); ")
	}
	out.WriteString("std::vector<std::size_t> kir_sort_order(kir_sort_size), kir_sort_work(kir_sort_size); ")
	if keys {
		fmt.Fprintf(&out, "std::vector<%s> kir_sort_keys; kir_sort_keys.reserve(kir_sort_size); ", cppType(key))
	}
	out.WriteString("for (std::size_t i = 0; i < kir_sort_size; ++i) { kir_sort_order.at(i) = i; ")
	if keys {
		fmt.Fprintf(&out, "%s kir_sort_value = kir_box_arg0.at(i).read(); ", cppType(payload))
		args := []string{"std::move(kir_sort_value)"}
		if len(params) == len(e.Arguments) {
			args = append(args, "static_cast<std::int64_t>(i)")
		}
		fmt.Fprintf(&out, "kir_sort_keys.push_back(%s); ", ownedArraySortCall(e, args...))
	}
	out.WriteString(`}
for (std::size_t width = 1; width < kir_sort_size;) {
  for (std::size_t base = 0; base < kir_sort_size;) {
    const auto middle = base + std::min(width, kir_sort_size - base);
    const auto end = middle + std::min(width, kir_sort_size - middle);
    auto left = base; auto right = middle; auto output = base;
    while (left < middle && right < end) {
`)
	if keys {
		out.WriteString("const bool take_left = !(kir_sort_keys.at(kir_sort_order.at(right)) < kir_sort_keys.at(kir_sort_order.at(left))); ")
	} else {
		fmt.Fprintf(&out, "%s a = kir_box_arg0.at(kir_sort_order.at(left)).read(); %s b = kir_box_arg0.at(kir_sort_order.at(right)).read(); const bool take_left = %s <= 0; ", cppType(payload), cppType(payload), ownedArraySortCall(e, "std::move(a)", "std::move(b)"))
	}
	out.WriteString(`
      if (take_left) kir_sort_work.at(output++) = kir_sort_order.at(left++);
      else kir_sort_work.at(output++) = kir_sort_order.at(right++);
    }
    while (left < middle) kir_sort_work.at(output++) = kir_sort_order.at(left++);
    while (right < end) kir_sort_work.at(output++) = kir_sort_order.at(right++);
    base = end;
  }
  kir_sort_order.swap(kir_sort_work);
  if (width >= kir_sort_size - width) break;
  width += width;
}
// Invert target-to-source order before following cycles in place.
for (std::size_t i = 0; i < kir_sort_size; ++i) kir_sort_work.at(kir_sort_order.at(i)) = i;
for (std::size_t i = 0; i < kir_sort_size; ++i) {
  while (kir_sort_work.at(i) != i) {
    const auto next = kir_sort_work.at(i);
    kir_box_arg0.at(i).swap(kir_box_arg0.at(next));
    std::swap(kir_sort_work.at(i), kir_sort_work.at(next));
  }
}
return static_cast<std::int64_t>(kir_sort_size); }())`)
	return out.String()
}

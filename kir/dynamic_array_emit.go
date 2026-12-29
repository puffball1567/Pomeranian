package kir

import (
	"fmt"
	"strings"
)

// Every operand is evaluated once, in source order. Reads return values, not
// vector references/proxies; writes and append work on independent snapshots.
func emitCPPDynamicArray(e Expression, args []string) string {
	if e.Op == "dynamic-len" && cppScalarBorrow(e) {
		return "static_cast<std::int64_t>((" + args[0] + ").size())"
	}
	if e.Op == "dynamic-read" && cppScalarBorrow(e) {
		return emitCPPSequenceAccess(e, args)
	}
	if ownedArrayExpression(e) {
		return emitCPPOwnedArray(e, args)
	}
	if e.Op == "dynamic-concat" {
		return emitCPPDynamicConcat(e, args)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "([&]() noexcept -> %s { ", cppType(e.Type))
	if e.Op == "dynamic-new" {
		if cppScalarVectorLiteral(e) {
			b.WriteString("return " + cppVectorList(e.Type, args) + "; }())")
			return b.String()
		}
		for i, a := range args {
			fmt.Fprintf(&b, "%s kir_dynamic_arg%d = %s; ", cppType(e.Arguments[i].Type), i, a)
		}
		fmt.Fprintf(&b, "%s kir_dynamic_out{}; kir_dynamic_out.reserve(%d); ", cppType(e.Type), len(args))
		for i := range args {
			fmt.Fprintf(&b, "kir_dynamic_out.push_back(std::move(kir_dynamic_arg%d)); ", i)
		}
		b.WriteString("return kir_dynamic_out; }())")
		return b.String()
	}
	writeCPPDynamicArrayOperands(&b, e, args)
	switch e.Op {
	case "dynamic-len":
		b.WriteString("return static_cast<std::int64_t>(kir_dynamic_arg0.size()); ")
	case "dynamic-append":
		for i := 1; i < len(args); i++ {
			fmt.Fprintf(&b, "kir_dynamic_arg0.push_back(std::move(kir_dynamic_arg%d)); ", i)
		}
		b.WriteString("return kir_dynamic_arg0; ")
	case "dynamic-read", "dynamic-write":
		fmt.Fprintf(&b, "%s kir_dynamic_out{}; kir_dynamic_out.F0 = kir_dynamic_in_range(kir_dynamic_arg0, kir_dynamic_arg1); ", cppType(e.Type))
		if e.Op == "dynamic-read" {
			b.WriteString("if (kir_dynamic_out.F0) kir_dynamic_out.F1 = kir_dynamic_arg0.at(static_cast<std::size_t>(kir_dynamic_arg1)); ")
		} else {
			b.WriteString("if (kir_dynamic_out.F0) kir_dynamic_arg0.at(static_cast<std::size_t>(kir_dynamic_arg1)) = std::move(kir_dynamic_arg2); kir_dynamic_out.F1 = std::move(kir_dynamic_arg0); ")
		}
		b.WriteString("return kir_dynamic_out; ")
	default:
		b.WriteString(emitCPPDynamicCollectionBody(e, len(args)))
	}
	b.WriteString("}())")
	return b.String()
}

func writeCPPDynamicArrayOperands(b *strings.Builder, e Expression, args []string) {
	for i, a := range args {
		binding := "auto"
		if i == 0 && !dynamicExtractOperation(e.Op) && (e.Op == "dynamic-len" || e.Op == "dynamic-read" || dynamicCollectionOperation(e.Op)) {
			readOnly := true
			for _, later := range e.Arguments[1:] {
				readOnly = readOnly && cppReadOnlyOperand(later)
			}
			if readOnly {
				binding = "const auto&"
			}
		}
		fmt.Fprintf(b, "%s kir_dynamic_arg%d = %s; ", binding, i, a)
	}
}

const cppDynamicArrayPrelude = `
#include <array>
#include <vector>
#include <iterator>
#include <utility>
#include <type_traits>

// @invalidates()
template <typename T, typename Allocator, typename I>
static bool kir_dynamic_in_range(const std::vector<T, Allocator>& values, I index, bool allow_end = false) noexcept {
  if constexpr (std::is_signed_v<I>) { if (index < 0) return false; }
  const auto position = static_cast<std::uint64_t>(index);
  return position < values.size() || (allow_end && position == values.size());
}

template <typename Result, typename T, typename I>
static Result kir_box_read(const std::vector<T>& values, I index) noexcept {
  Result result{};
  result.F0 = kir_dynamic_in_range(values, index);
  if (result.F0) result.F1 = values.at(static_cast<std::size_t>(index)).read();
  return result;
}

template <typename I>
static bool kir_dynamic_count_fits(I count, std::size_t available) noexcept {
  if constexpr (std::is_signed_v<I>) { if (count < 0) return false; }
  return static_cast<std::uint64_t>(count) <= available;
}

template <typename T, std::size_t N>
static void kir_dynamic_concat_reserve(std::vector<T>& result, const std::size_t (&sizes)[N]) {
  std::size_t total = result.size();
  for (std::size_t size : sizes) {
    if (size > result.max_size() - total) return;
    total += size;
  }
  if (total > result.capacity()) result.reserve(total);
}
`

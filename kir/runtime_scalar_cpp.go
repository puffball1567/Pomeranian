package kir

import "github.com/puffball1567/pomeranian/internal/koichirochecks"

const cppPrelude = `// Code generated from KIR. DO NOT EDIT.
#include <bit>
#include <climits>
#include <cstddef>
#include <cstdint>
#include <limits>
#include <type_traits>
#include <utility>

static_assert(CHAR_BIT == 8, "KIR requires 8-bit bytes");

// Unsigned working storage prevents signed overflow and narrow integer
// promotion to int during multiplication. C++20 integral conversion restores
// the low bits at the declared width, including for signed results.
template <typename T>
using kir_work_t = std::common_type_t<unsigned, std::make_unsigned_t<T>>;

// @invalidates()
template <typename To, typename From>
static constexpr To kir_cast(From value) noexcept {
  return static_cast<To>(value);
}

template <typename To, typename From> static inline To kir_float_cast(From value) noexcept;

// Integer-only instantiations do not reference the optional floating prelude.
template <typename To, typename From> static inline To kir_numeric_cast(From value) noexcept {
  if constexpr (std::is_integral_v<To>) return kir_cast<To>(value);
  else return kir_float_cast<To>(value);
}

// @invalidates()
template <typename T> static constexpr T kir_add(T a, T b) noexcept { return static_cast<T>(kir_work_t<T>(a) + kir_work_t<T>(b)); }
// @invalidates()
template <typename T> static constexpr T kir_sub(T a, T b) noexcept { return static_cast<T>(kir_work_t<T>(a) - kir_work_t<T>(b)); }
// @invalidates()
template <typename T> static constexpr T kir_mul(T a, T b) noexcept { return static_cast<T>(kir_work_t<T>(a) * kir_work_t<T>(b)); }
// @invalidates()
template <typename T> static constexpr T kir_and(T a, T b) noexcept { return static_cast<T>(a & b); }
// @invalidates()
template <typename T> static constexpr T kir_or(T a, T b) noexcept { return static_cast<T>(a | b); }
// @invalidates()
template <typename T> static constexpr T kir_xor(T a, T b) noexcept { return static_cast<T>(a ^ b); }
// @invalidates()
template <typename T> static constexpr T kir_neg(T value) noexcept { return static_cast<T>(kir_work_t<T>(0) - kir_work_t<T>(value)); }
// @invalidates()
template <typename T> static constexpr T kir_not(T value) noexcept { return static_cast<T>(~value); }

// @invalidates()
extern "C" void __builtin_trap();
// @invalidates()
` + koichirochecks.TerminalPrimitive + `

// @invalidates()
template <typename T>
static inline T kir_div(T a, T b) noexcept {
  if (b == 0) kir_trap();
  if constexpr (std::is_signed_v<T>) {
    if (a == std::numeric_limits<T>::min() && b == T(-1)) return a;
  }
  return T(a / b);
}

// @invalidates()
template <typename T>
static inline T kir_rem(T a, T b) noexcept {
  if (b == 0) kir_trap();
  if constexpr (std::is_signed_v<T>) {
    if (a == std::numeric_limits<T>::min() && b == T(-1)) return T(0);
  }
  return T(a % b);
}

// @invalidates()
template <typename C>
static constexpr std::uint64_t kir_shift_count(C count) noexcept {
  if constexpr (std::is_signed_v<C>) {
    if (count < 0) kir_trap();
  }
  return static_cast<std::uint64_t>(count);
}

// @invalidates()
template <typename T, typename C>
static constexpr T kir_shl(T value, C raw_count) noexcept {
  const std::uint64_t count = kir_shift_count(raw_count);
  constexpr std::uint64_t width = sizeof(T) * CHAR_BIT;
  if (count >= width) return T(0);
  return static_cast<T>(kir_work_t<T>(value) << count);
}

// @invalidates()
template <typename T, typename C>
static constexpr T kir_shr(T value, C raw_count) noexcept {
  const std::uint64_t count = kir_shift_count(raw_count);
  constexpr std::uint64_t width = sizeof(T) * CHAR_BIT;
  // C++20 right shift sign-extends signed values. Saturate the count
  // before shifting so even a count wider than the operand is defined.
  if constexpr (std::is_signed_v<T>) {
    return static_cast<T>(value >> (count < width ? count : width - 1));
  } else {
    return count < width ? static_cast<T>(value >> count) : T(0);
  }
}

`

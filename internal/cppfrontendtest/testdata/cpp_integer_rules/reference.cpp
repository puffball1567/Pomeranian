// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

constexpr std::int32_t small = 17;
constexpr auto truncated = static_cast<std::int8_t>(-127.875);
constexpr auto rounded_toward_zero = static_cast<std::int64_t>(2.875);
constexpr auto unsigned_zero = static_cast<std::uint8_t>(-0.75);
constexpr auto signed_minimum = static_cast<std::int64_t>(-9223372036854775808.0);

int rank(std::int32_t) { return 1; }
int rank(std::uint32_t) { return 2; }
int rank(std::int64_t) { return 3; }
int rank(std::uint64_t) { return 4; }

static std::int32_t classify(std::uint8_t n) {
  int r = 0;
  switch (n) {
    case 1: r = 10; [[fallthrough]];
    case 2 + 1: r += 30; break;
    case 0x10: [[fallthrough]];
    case 0b100000: r = 7; break;
    case 255: r = -1; break;
    default: r = 5;
  }
  return r;
}

int main() {
  const std::uint8_t a = 200;
  const std::uint8_t b = 100;
  std::cout << a + b << '\n' << rank(a + b) << '\n' << int(std::uint8_t(a + b)) << '\n';
  const std::int16_t h = 30000;
  std::cout << h * h << '\n';
  // w * w would overflow int; an unsigned operand selects unsigned int.
  const std::uint16_t w = 65535;
  std::cout << w * std::uint32_t(w) << '\n';
  std::cout << -a << '\n' << ~a << '\n' << rank(~a) << '\n' << (a << 4) << '\n'
            << rank(a << std::int64_t{1}) << '\n';
  const bool yes = true;
  std::cout << yes + yes << '\n' << rank(yes & yes) << '\n';
  // ~ promotes bool to int; spelled with int() to avoid -Wbool-operation.
  std::cout << ~int(yes) << '\n' << (1 << false) << '\n' << true / 2 << '\n';
  bool flag = true;
  flag &= false;
  std::cout << (flag ? 1 : 0) << '\n';
  std::uint8_t c = 250;
  c += 10;
  std::cout << int(c) << '\n';
  c *= a;
  std::cout << int(c) << '\n';
  std::int8_t s = -128;
  s /= -1;
  std::cout << int(s) << '\n';
  std::uint8_t bytes[2] = {129, 250};
  bytes[0] <<= 1;
  const std::int32_t step = 10;
  bytes[1] += step;
  std::int8_t narrow[1] = {-128};
  // The shift is performed on the promoted int; a variable count avoids
  // Clang's -Wshift-count-overflow, which checks the unpromoted type.
  int nine = 9;
  narrow[0] >>= nine;
  std::cout << int(bytes[0]) << '\n' << int(bytes[1]) << '\n' << int(narrow[0]) << '\n';
  const std::int64_t divisor = 257;
  bytes[0] /= divisor;
  bytes[1] %= divisor;
  bytes[0] += 511;
  std::cout << int(bytes[0]) << '\n' << int(bytes[1]) << '\n';
  struct { std::int32_t value; } sign_mix{-1};
  sign_mix.value /= std::uint32_t(3);
  std::cout << sign_mix.value << '\n';
  struct { std::int32_t values[1]; } fields{{-2147483647 - 1}};
  const std::int64_t minus_one = -1;
  fields.values[0] /= minus_one;
  std::cout << fields.values[0] << '\n';
  const std::uint8_t fitted[] = {std::uint8_t(253) + std::uint8_t(1), small, (1u << 7) + 1};
  std::cout << int(fitted[0]) << '\n' << int(fitted[1]) << '\n' << int(fitted[2]) << '\n';
  std::cout << int(truncated) << '\n' << rounded_toward_zero << '\n'
            << int(unsigned_zero) << '\n' << signed_minimum << '\n';
  const std::int8_t tiny = 1;
  const std::uint8_t unit = 1;
  std::cout << tiny + 128 << '\n' << unit + -1 << '\n';
  // On LP64, long and long long are both 64 bits; Pomeranian represents
  // both with int64_t (and their unsigned forms with uint64_t).
  const auto x = 7;
  const auto big = 3000000000;
  const auto hex32 = 0xFFFFFFFF;
  const auto hex33 = 0x100000000;
  const auto hex64 = 0xFFFFFFFFFFFFFFFF;
  const auto u = 7u;
  const auto l = 7l;
  const auto ul = 7UL;
  const auto ull = 7ull;
  const auto minimum = -2147483648;
  std::cout << rank(x) << '\n' << rank(big) << '\n' << rank(hex32) << '\n' << rank(hex33) << '\n'
            << rank(hex64) << '\n' << rank(u) << '\n' << rank(l) << '\n' << rank(ul) << '\n'
            << rank(static_cast<std::uint64_t>(ull)) << '\n' << rank(minimum) << '\n';
  std::cout << 0xFFFFFFFF + 1 << '\n' << 4294967295 + 1 << '\n' << 1u - 2 << '\n'
            << (-1 < 0u ? 1 : 0) << '\n' << (-1 < 0 ? 1 : 0) << '\n';
  std::cout << classify(1) << '\n' << classify(3) << '\n' << classify(16) << '\n'
            << classify(32) << '\n' << classify(255) << '\n' << classify(9) << '\n';
  std::cout << rank(x + 1u) << '\n';
}

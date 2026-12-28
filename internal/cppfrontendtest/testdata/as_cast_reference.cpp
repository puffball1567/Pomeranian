// @koichiro
#include <bit>
#include <cstdint>
#include <iostream>

using Byte = std::uint8_t;
constexpr Byte wrapped = static_cast<Byte>(250 + 10);

template <typename To, typename From>
To convert(From value) {
  return static_cast<To>(value);
}

std::int64_t step() {
  std::cout << "step\n";
  return 130;
}

std::int8_t defaulted(std::int8_t value = static_cast<std::int8_t>(255)) {
  return value;
}

int main() {
  const std::int64_t regular = 130;
  std::cout << +static_cast<std::int8_t>(regular) << '\n';
  std::cout << static_cast<std::int16_t>(65535) << '\n';
  std::cout << static_cast<std::int32_t>(UINT32_MAX) << '\n';
  std::cout << static_cast<std::int64_t>(UINT64_MAX) << '\n';
  std::cout << +static_cast<std::uint8_t>(-1) << '\n';
  std::cout << static_cast<std::uint16_t>(-1) << '\n';
  std::cout << static_cast<std::uint32_t>(-1) << '\n';
  std::cout << static_cast<std::uint64_t>(-1) << '\n';

  std::cout << +wrapped << '\n';
  std::cout << static_cast<Byte>(regular) + 1 << '\n';
  std::cout << (static_cast<Byte>(regular) & 15) << '\n';
  std::cout << static_cast<std::int64_t>(static_cast<std::int8_t>(255)) << '\n';
  std::cout << +static_cast<Byte>(regular) << '\n';
  std::cout << +static_cast<Byte>(regular) << '\n';
  std::cout << +defaulted() << '\n';
  std::cout << +convert<Byte>(std::int64_t{258}) << '\n';
  std::cout << +(true ? static_cast<std::int8_t>(regular) : std::int8_t{0}) << '\n';
  std::cout << std::bit_cast<std::uint32_t>(static_cast<float>(16777217)) << '\n';
  std::cout << std::bit_cast<std::uint64_t>(static_cast<double>(static_cast<float>(42.875))) << '\n';
  std::cout << static_cast<std::int64_t>(1.25) << '\n';
  std::cout << static_cast<std::int32_t>(-1.25) << '\n';
  const auto narrow = static_cast<std::int8_t>(step());
  std::cout << "identifier\n";
  static_cast<void>(static_cast<std::int8_t>(regular));
  static_cast<void>(static_cast<std::int8_t>(step()));
  std::cout << static_cast<std::int64_t>(narrow) << '\n';
}

// @spatial
// @initcheck

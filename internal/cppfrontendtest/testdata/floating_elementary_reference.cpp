// @koichiro file
#include <array>
#include <bit>
#include <cmath>
#include <cstddef>
#include <cstdint>
#include <iostream>
#include <limits>

template<class T, class UInt>
void write_row(UInt bits) {
  const T value = std::bit_cast<T>(bits);
  const std::array results{
    std::sqrt(value), std::cbrt(value), std::sin(value), std::cos(value), std::tan(value),
    std::asin(value), std::acos(value), std::atan(value), std::sinh(value), std::cosh(value),
    std::tanh(value), std::asinh(value), std::acosh(value), std::atanh(value), std::exp(value),
    std::exp2(value), std::expm1(value), std::log(value), std::log2(value), std::log10(value),
    std::log1p(value),
  };
  for (std::size_t i = 0; i < results.size(); ++i) {
    if (i != 0) std::cout << ' ';
    const T result = std::isnan(results[i]) ? std::numeric_limits<T>::quiet_NaN() : results[i];
    std::cout << std::bit_cast<UInt>(result);
  }
  std::cout << '\n';
}

int main() {
  unsigned width = 0;
  std::uint64_t bits = 0;
  while (std::cin >> width >> bits) {
    if (width == 32) {
      write_row<float>(static_cast<std::uint32_t>(bits));
    } else if (width == 64) {
      write_row<double>(bits);
    } else {
      return 1;
    }
  }
}

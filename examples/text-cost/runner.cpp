// @koichiro file
// @spatial file
// @initcheck file
#include "kernels.hpp"
#include <chrono>
#include <cstdint>
#include <iostream>
#include <string>
#include <string_view>

static std::string sample(std::size_t size) {
  std::string value(size, ' ');
  for (std::size_t i = 0; i < size; ++i) {
    value.at(i) = i % 37 == 0 ? ',' : static_cast<char>((37 * i + 13) % 256);
  }
  return value;
}

static void write_hex(const std::string& value) {
  constexpr std::string_view digits = "0123456789abcdef";
  for (unsigned char c : value) std::cout << digits.at(c >> 4) << digits.at(c & 15);
  std::cout << '\n';
}

static void verify(const std::string& input) {
  write_hex(text_cost::lower(input));
  write_hex(text_cost::upper(input));
  write_hex(text_cost::rejoin(input));
  write_hex(text_cost::compact(input));
}

template<auto transform>
static void measure(const std::string& input, unsigned calls) {
  using Clock = std::chrono::steady_clock;
  const auto warmup = transform(input);
  std::uint64_t checksum = 0;
  const auto start = Clock::now();
  for (unsigned i = 0; i < calls; ++i) {
    const auto output = transform(input);
    checksum += output.size();
    if (!output.empty()) checksum += static_cast<unsigned char>(output.at(i % output.size()));
  }
  const auto elapsed = Clock::now() - start;
  const auto ns = std::chrono::duration_cast<std::chrono::nanoseconds>(elapsed).count();
  std::cout << warmup.size() << ' ' << checksum << ' ' << ns << '\n';
}

int main() {
  std::string mode;
  unsigned size = 0, calls = 0;
  if (!(std::cin >> mode >> size >> calls) || size > 65536 || calls > 65536) return 1;
  if (mode == "verify") {
    for (unsigned n : {0, 1, 2, 15, 16, 17, 32, 255, 256, 1024, 8192}) verify(sample(n));
    verify(",,a,,b,");
    verify(std::string("a\0B,\xff,z", 7));
    verify(std::string(257, ','));
  } else if (mode == "lower") measure<text_cost::lower>(sample(size), calls);
  else if (mode == "upper") measure<text_cost::upper>(sample(size), calls);
  else if (mode == "rejoin") measure<text_cost::rejoin>(sample(size), calls);
  else if (mode == "compact") measure<text_cost::compact>(sample(size), calls);
  else return 2;
}

// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <limits>
#include <memory>
#include <vector>

using I64 = std::int64_t;
using U8 = std::uint8_t;
using I8 = std::int8_t;
using U64 = std::uint64_t;

int main() {
  const std::array<I64, 3> input{0, 1, 2};
  const std::array<U8, 1> byte_chunk{4};
  std::vector<U8> bytes;
  for (const auto value : input) {
    if (value == 0) bytes.push_back(5);
    else if (value == 1) bytes.insert(bytes.end(), {6, 7});
    else bytes.insert(bytes.end(), byte_chunk.begin(), byte_chunk.end());
  }
  std::cout << bytes.size() << ' ' << +bytes.at(0) << ' ' << +bytes.at(1) << ' '
            << +bytes.at(2) << ' ' << +bytes.at(3) << '\n';
  const std::array<U8, 2> fixed{5, byte_chunk.at(0)};
  std::cout << fixed.size() << ' ' << +fixed.at(0) << ' ' << +fixed.at(1) << '\n';

  const std::array<std::unique_ptr<I64>, 3> boxes{
    std::make_unique<I64>(0), std::make_unique<I64>(1), std::make_unique<I64>(2)
  };
  const std::array<I8, 1> signed_chunk{-9};
  std::vector<I8> signed_values;
  I64 total = 0;
  for (const auto& owner : boxes) {
    const auto value = *owner;
    switch (value) {
      case 0: signed_values.push_back(-128); break;
      case 1: break;
      default: signed_values.insert(signed_values.end(), signed_chunk.begin(), signed_chunk.end());
    }
    total += value;
  }
  std::cout << signed_values.size() << ' ' << +signed_values.at(0) << ' '
            << +signed_values.at(1) << ' ' << total << '\n';

  const std::vector<U64> wide_chunk{10};
  std::vector<U64> wide;
  for (const auto value : input) {
    if (value == 0) wide.push_back(std::numeric_limits<U64>::max());
    if (value == 2) wide.insert(wide.end(), wide_chunk.begin(), wide_chunk.end());
  }
  std::cout << wide.size() << ' ' << wide.at(0) << ' ' << wide.at(1) << '\n';

  const std::array<float, 1> float_chunk{1.25F};
  std::vector<float> floats;
  for (const auto value : input) {
    if (value == 0) floats.insert(floats.end(), {2.5F, 3.0F});
    if (value == 2) floats.insert(floats.end(), float_chunk.begin(), float_chunk.end());
  }
  std::cout << std::boolalpha << floats.size() << ' ' << (floats.at(0) == 2.5F)
            << ' ' << (floats.at(1) == 3.0F) << ' ' << (floats.at(2) == 1.25F) << '\n';

  std::vector<int> defaults;
  for (const auto value : input) {
    if (value == 0) defaults.push_back(44);
    else defaults.insert(defaults.end(), {45, 46});
  }
  std::cout << defaults.size() << ' ' << defaults.at(0) << ' ' << defaults.at(4) << '\n';
}

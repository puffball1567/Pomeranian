// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

template <typename T>
static void write_shifts(std::uint64_t seed, unsigned count) {
  const auto first = static_cast<T>(seed);
  const auto next = static_cast<T>(seed + 1);
  const auto index = seed & 1;

  T scalar = first;
  scalar >>= count;
  T elements[2] = {first, next};
  elements[index] >>= count;
  struct Record { T value; };
  Record record{first};
  record.value >>= count;
  struct Cell { T value; };
  Cell mixed[2] = {{first}, {next}};
  mixed[index].value >>= count;

  std::cout << static_cast<std::uint64_t>(scalar) << ' '
            << static_cast<std::uint64_t>(elements[index]) << ' '
            << static_cast<std::uint64_t>(record.value) << ' '
            << static_cast<std::uint64_t>(mixed[index].value) << ' '
            << static_cast<std::uint64_t>(first >> count) << ' '
            << (first >= next) << ' '
            << static_cast<std::uint64_t>(first >> (count + 1)) << ' ';
}

int main() {
  std::uint64_t seed = 0;
  unsigned count32 = 0;
  unsigned count64 = 0;
  while (std::cin >> seed >> count32 >> count64) {
    if (count32 >= 31 || count64 >= 63) return 1;
    write_shifts<std::int8_t>(seed, count32);
    write_shifts<std::int16_t>(seed, count32);
    write_shifts<std::int32_t>(seed, count32);
    write_shifts<std::int64_t>(seed, count64);
    write_shifts<std::uint8_t>(seed, count32);
    write_shifts<std::uint16_t>(seed, count32);
    write_shifts<std::uint32_t>(seed, count32);
    write_shifts<std::uint64_t>(seed, count64);
    std::cout << '\n';
  }
}

// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <array>
#include <chrono>
#include <ctime>
#include <iostream>
#include <string>

struct Input { uint64_t x, a, b; };
using Inputs = std::array<Input, 4096>;

static uint64_t next(uint64_t& state) noexcept {
  state ^= state << 13;
  state ^= state >> 7;
  state ^= state << 17;
  return state;
}

static Inputs inputs() {
  Inputs rows{};
  uint64_t state = 0x51eaf719673d281fULL;
  for (auto& row : rows) row = {next(state), next(state), next(state)};
  constexpr uint64_t middle = uint64_t{1} << 63;
  constexpr uint64_t edges[] = {0, 1, 2, middle - 1, middle, middle + 1, UINT64_MAX - 1, UINT64_MAX};
  unsigned i = 0;
  for (auto x : edges) for (auto a : edges) for (auto b : edges) rows.at(i++) = {x, a, b};
  return rows;
}

template<auto operation>
static uint64_t batch(const Inputs& rows, unsigned repeats) {
  uint64_t sum = 0;
  for (unsigned i = 0; i < repeats; ++i) {
    for (auto row : rows) sum += operation(row.x, row.a, row.b);
  }
  return sum;
}

template<auto operation>
static void measure(const Inputs& rows, unsigned repeats) {
  using Clock = std::chrono::steady_clock;
  const auto warmup = batch<operation>(rows, 1);
  const auto cpuStart = std::clock();
  const auto start = Clock::now();
  const auto checksum = batch<operation>(rows, repeats);
  const auto elapsed = Clock::now() - start;
  const auto cpuEnd = std::clock();
  if (cpuStart == std::clock_t(-1) || cpuEnd <= cpuStart) return;
  const auto cpuNs = static_cast<uint64_t>((cpuEnd - cpuStart) * 1.0e9 / CLOCKS_PER_SEC);
  const auto ns = std::chrono::duration_cast<std::chrono::nanoseconds>(elapsed).count();
  std::cout << warmup << ' ' << checksum << ' ' << ns << ' ' << cpuNs << '\n';
}

int main() {
  std::string mode;
  unsigned repeats = 0;
  if (!(std::cin >> mode >> repeats) || repeats == 0 || repeats > 65536) return 1;
  const auto rows = inputs();
  if (mode == "verify") {
    for (auto [x, a, b] : rows) {
      std::cout << x << ' ' << a << ' ' << b << ' ' << limitValue(x, a, b) << ' '
                << +withinBounds(x, a, b) << ' ' << valueTotal(x, a, b) << ' '
                << boxTotal(x, a, b) << ' ' << rawTotal(x, a, b) << '\n';
    }
  } else if (mode == "limitValue") measure<limitValue>(rows, repeats);
  else if (mode == "withinBounds") measure<withinBounds>(rows, repeats);
  else if (mode == "valueTotal") measure<valueTotal>(rows, repeats);
  else if (mode == "boxTotal") measure<boxTotal>(rows, repeats);
  else if (mode == "rawTotal") measure<rawTotal>(rows, repeats);
  else return 2;
}

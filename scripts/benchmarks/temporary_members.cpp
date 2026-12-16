// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <ctime>

extern "C" std::int64_t left(std::int64_t, std::uint64_t) noexcept;
extern "C" std::int64_t right(std::int64_t, std::uint64_t) noexcept;

struct Sample {
  double elapsed_ns;
  double cpu_ns;
  std::uint64_t checksum;
};

template <auto Evaluate>
static Sample measure() {
  constexpr int count = 1'500'000;
  std::uint64_t bits = 17;
  std::uint64_t sum = 0;
  const auto cpu_start = std::clock();
  const auto start = std::chrono::steady_clock::now();
  for (int i = 0; i < count; ++i) {
    bits = bits * 6364136223846793005ULL + 1;
    const auto x = static_cast<std::int64_t>(bits >> 58) - 32;
    sum += static_cast<std::uint64_t>(Evaluate(x, bits));
  }
  const auto elapsed = std::chrono::steady_clock::now() - start;
  const double ns = std::chrono::duration<double, std::nano>(elapsed).count() / count;
  const double cpu_ns = (std::clock() - cpu_start) * 1.0e9 / CLOCKS_PER_SEC / count;
  return {ns, cpu_ns, sum};
}

int main() {
  // Compare individual outputs before timing. Equal sums could hide
  // permutations of rows, columns or shift counts.
  for (std::int64_t x = -32; x < 32; ++x) {
    for (std::uint64_t i = 0; i < 128; ++i) {
      const auto bits = i < 64 ? i : UINT64_MAX - (i - 64);
      if (left(x, bits) != right(x, bits)) {
        std::fprintf(stderr, "Probe mismatch at x=%lld, bits=%llu\n",
                     static_cast<long long>(x), static_cast<unsigned long long>(bits));
        return 1;
      }
    }
  }
  for (int i = 0; i < 16; ++i) {
    const auto first = i % 2 ? measure<left>() : measure<right>();
    const auto second = i % 2 ? measure<right>() : measure<left>();
    if (first.checksum != second.checksum) {
      std::fputs("Evaluation checksums differ\n", stderr);
      return 1;
    }
    if (i < 4) continue;
    const auto a = i % 2 ? first : second;
    const auto b = i % 2 ? second : first;
    std::printf("%.6f %.6f %.6f %.6f\n", a.elapsed_ns, b.elapsed_ns, a.cpu_ns, b.cpu_ns);
  }
}

// @koichiro file
// @spatial
// @initcheck
#include <bit>
#include <cstdint>

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
    std::int64_t total = std::popcount(static_cast<std::uint32_t>(bits));
    std::int64_t steps = 0;
    for (std::int64_t i = 0; i < x; steps += i, ++i) {
        if (i == 6) break;
        total += i;
        if (i % 2 == 0) continue;
        total += i + 1;
        if (x == 5) return total + steps;
    }
    return total + steps + 20 + 1 + 2;
}

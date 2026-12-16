// @koichiro file
// @refcheck file
#include <cstdint>

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
    const auto low = static_cast<std::uint8_t>(bits);
    const auto high = static_cast<std::uint16_t>(bits >> 32);
    const std::int64_t sum = low + high;
    const double score = static_cast<float>(x) * 0.5;
    return score > 0 ? 2 * sum : sum + x;
}

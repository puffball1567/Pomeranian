// @koichiro file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <algorithm>
#include <bit>
#include <numeric>

uint32_t blend(uint32_t x, uint32_t y) noexcept { return x * 3u + y; }
uint32_t cap(uint32_t x, uint32_t y) noexcept { return std::min(x, y); }
uint32_t wrapDelta(uint32_t x, uint32_t y) noexcept { return x - y; }

uint32_t distance(uint32_t x, uint32_t y) noexcept {
    if (x < y) return y - x;
    return x - y;
}

uint32_t rotateWord(uint32_t x, uint32_t y) noexcept {
    return std::rotl(x, static_cast<int>(y & 31));
}

uint32_t mixBits(uint32_t x, uint32_t y) noexcept {
    auto word = x ^ y;
    word ^= word << 13;
    word ^= word >> 17;
    word ^= word << 5;
    return word;
}

uint32_t divideSafe(uint32_t x, uint32_t y) noexcept {
    if (y == 0) return 0;
    return x / y;
}

uint32_t commonDivisor(uint32_t x, uint32_t y) noexcept {
    while (y != 0) {
        const auto next = x % y;
        x = y;
        y = next;
    }
    return x;
}

uint32_t accumulate(uint32_t x) noexcept {
    uint32_t sum = 0;
    for (auto i = 0u; i < 32; ++i) {
        sum += x & 1u;
        x >>= 1;
    }
    return sum;
}

uint32_t countDigits(uint32_t x) noexcept {
    uint32_t digits = 0;
    do {
        x /= 10;
        ++digits;
    } while (x != 0);
    return digits;
}

uint32_t reverseBytesLoop(uint32_t x) noexcept {
    return (x << 24) | ((x << 8) & 0xff0000u) | ((x >> 8) & 0xff00u) | (x >> 24);
}

uint32_t selectOp(uint32_t x, uint32_t y) noexcept {
    switch (y & 3u) {
        case 0: return x + y;
        case 1: return x ^ y;
        case 2: return x - y;
        default: return x & y;
    }
}

uint32_t oddSum(uint32_t x, uint32_t y) noexcept {
    uint32_t sum = 0;
    for (auto i = 0u; i < y % 32; ++i) {
        if ((i & 1u) == 0) continue;
        sum += x ^ i;
    }
    return sum;
}

uint32_t firstBit(uint32_t x, uint32_t y) noexcept {
    return std::countr_zero(x ^ y);
}

uint64_t wideMix(uint64_t x, uint64_t y) noexcept { return (257u * x + y) ^ (x >> 33); }
uint64_t wideAverage(uint64_t x, uint64_t y) noexcept {
    return std::midpoint(std::min(x, y), std::max(x, y));
}

uint32_t trailingBit(uint32_t x, uint32_t y) noexcept {
    return std::countr_zero(x ^ y);
}

uint64_t leadingBits(uint64_t x) noexcept { return std::countl_zero(x); }
uint32_t population(uint32_t x) noexcept { return std::popcount(x); }

uint32_t rotateBuiltin(uint32_t x, uint32_t y) noexcept {
    return std::rotl(x, static_cast<int>(y % 32));
}

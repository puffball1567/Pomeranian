// @koichiro file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <bit>

// Keep the algorithm, operand order and control flow paired with kernels.pome.
// expected.cpp checks values independently and may use different algorithms.

uint32_t blend(uint32_t x, uint32_t y) noexcept { return x * 3u + y; }
uint32_t cap(uint32_t x, uint32_t y) noexcept { return x < y ? x : y; }
uint32_t wrapDelta(uint32_t x, uint32_t y) noexcept { return x - y; }

uint32_t distance(uint32_t x, uint32_t y) noexcept {
    if (x > y) return x - y;
    return y - x;
}

uint32_t rotateWord(uint32_t x, uint32_t y) noexcept {
    const auto n = y & 31u;
    return (x << n) | (x >> ((32u - n) & 31u));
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
    auto a = x;
    auto b = y;
    while (b != 0) {
        const auto r = a % b;
        a = b;
        b = r;
    }
    return a;
}

uint32_t accumulate(uint32_t input) noexcept {
    auto x = input;
    uint32_t total = 0;
    for (uint32_t i = 0; i < 32; i++) {
        total += x & 1u;
        x >>= 1;
    }
    return total;
}

uint32_t countDigits(uint32_t input) noexcept {
    auto x = input;
    uint32_t count = 0;
    do {
        count++;
        x /= 10;
    } while (x != 0);
    return count;
}

uint32_t reverseBytesLoop(uint32_t input) noexcept {
    auto x = input;
    uint32_t word = 0;
    for (int64_t i = 0; i < 4; i++) {
        word = (word << 8) | (x & 255u);
        x >>= 8;
    }
    return word;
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
    const auto end = y & 31u;
    for (uint32_t i = 0; i < end; i++) {
        if ((i & 1u) == 0) continue;
        sum += x ^ i;
    }
    return sum;
}

uint32_t firstBit(uint32_t x, uint32_t y) noexcept {
    uint32_t i = 0;
    for (; i < 32; i++) {
        if (((x ^ y) >> i) & 1u) break;
    }
    return i;
}

uint64_t wideMix(uint64_t x, uint64_t y) noexcept {
    return (x * 257u + y) ^ (x >> 33);
}

uint64_t wideAverage(uint64_t x, uint64_t y) noexcept {
    return (x & y) + ((x ^ y) >> 1);
}

uint32_t trailingBit(uint32_t x, uint32_t y) noexcept {
    return static_cast<uint32_t>(std::countr_zero(x ^ y));
}

uint64_t leadingBits(uint64_t x) noexcept {
    return static_cast<uint64_t>(std::countl_zero(x));
}

uint32_t population(uint32_t x) noexcept {
    return static_cast<uint32_t>(std::popcount(x));
}

uint32_t rotateBuiltin(uint32_t x, uint32_t y) noexcept {
    return std::rotl(x, static_cast<int>(y % 32));
}

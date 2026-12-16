// @koichiro file
// @spatial file
// @initcheck file
#include "c-operations.h"

uint32_t blend(uint32_t x, uint32_t y) { return 3u * x + y; }
uint32_t cap(uint32_t x, uint32_t y) { return x < y ? x : y; }
uint32_t wrapDelta(uint32_t x, uint32_t y) { return x - y; }
uint32_t distance(uint32_t x, uint32_t y) { return x > y ? x - y : y - x; }

uint32_t rotateWord(uint32_t x, uint32_t y) {
    unsigned n = y % 32;
    return (x << n) | (x >> ((32 - n) % 32));
}

uint32_t mixBits(uint32_t x, uint32_t y) {
    x ^= y;
    x ^= x << 13;
    x ^= x >> 17;
    return x ^ (x << 5);
}

uint32_t divideSafe(uint32_t x, uint32_t y) { return y ? x / y : 0; }

uint32_t commonDivisor(uint32_t x, uint32_t y) {
    while (y) {
        uint32_t rem = x % y;
        x = y;
        y = rem;
    }
    return x;
}

uint32_t accumulate(uint32_t x) {
    uint32_t total = 0;
    for (unsigned i = 0; i < 32; ++i) {
        total += x & 1u;
        x >>= 1;
    }
    return total;
}

uint32_t countDigits(uint32_t x) {
    unsigned digits = 0;
    do { ++digits; x /= 10; } while (x);
    return digits;
}

uint32_t reverseBytesLoop(uint32_t x) {
    uint32_t result = 0;
    for (unsigned i = 0; i < 4; ++i, x >>= 8)
        result = (result << 8) | (x & 255u);
    return result;
}

uint32_t selectOp(uint32_t x, uint32_t y) {
    switch (y % 4) {
        case 0: return x + y;
        case 1: return x ^ y;
        case 2: return x - y;
        default: return x & y;
    }
}

uint32_t oddSum(uint32_t x, uint32_t y) {
    uint32_t sum = 0;
    for (uint32_t i = 0; i < (y & 31u); ++i) {
        if (i % 2 == 0) continue;
        sum += x ^ i;
    }
    return sum;
}

uint32_t firstBit(uint32_t x, uint32_t y) {
    unsigned i;
    for (i = 0; i < 32; ++i)
        if (((x ^ y) >> i) & 1u) break;
    return i;
}

uint64_t wideMix(uint64_t x, uint64_t y) { return (x * 257u + y) ^ (x >> 33); }
uint64_t wideAverage(uint64_t x, uint64_t y) { return (x & y) + ((x ^ y) >> 1); }

uint32_t trailingBit(uint32_t x, uint32_t y) {
    return x == y ? 32u : (uint32_t)__builtin_ctz(x ^ y);
}

uint64_t leadingBits(uint64_t x) {
    return x == 0 ? 64u : (uint64_t)__builtin_clzll(x);
}

uint32_t population(uint32_t x) { return (uint32_t)__builtin_popcount(x); }

uint32_t rotateBuiltin(uint32_t x, uint32_t y) {
    const unsigned shift = y & 31u;
    return (x << shift) | (x >> ((0u - shift) & 31u));
}

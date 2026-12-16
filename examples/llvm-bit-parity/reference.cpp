// @koichiro file
// @spatial file
// @initcheck file
#include "bits.h"
#include <bit>
#include <cstdint>
#include <iostream>
#include <limits>
#include <type_traits>

using Word = decltype(floorOf(0));
constexpr int width = std::numeric_limits<Word>::digits;
constexpr Word high = Word{1} << (width - 1);
constexpr Word maximum = std::numeric_limits<Word>::max();

static_assert(std::is_unsigned_v<Word>);
static_assert(std::is_same_v<decltype(leadingOnes(0)), int64_t>);
static_assert(std::is_same_v<decltype(trailingOnes(0)), int64_t>);
static_assert(noexcept(leadingOnes(0)) && noexcept(trailingOnes(0)));

struct Counts {
    uint64_t values = 0, ceilings = 0, rotations = 0, shifts = 0;
};

static bool equal(const char* operation, Word x, uint64_t actual, uint64_t expected, int n = 0) {
    if (actual == expected) return true;
    std::cerr << operation << " width=" << width << " x=" << +x << " n=" << n
              << " actual=" << actual << " expected=" << expected << '\n';
    return false;
}

static bool check(Word x, Counts& counts) {
    if (!equal("countl_one", x, leadingOnes(x), std::countl_one(x)) ||
        !equal("countr_one", x, trailingOnes(x), std::countr_one(x)) ||
        !equal("countl_zero", x, leadingZeros(x), std::countl_zero(x)) ||
        !equal("countr_zero", x, trailingZeros(x), std::countr_zero(x)) ||
        !equal("popcount", x, population(x), std::popcount(x)) ||
        !equal("bit_width", x, widthOf(x), std::bit_width(x)) ||
        !equal("bit_floor", x, floorOf(x), std::bit_floor(x)) ||
        !equal("has_single_bit", x, singleBit(x), std::has_single_bit(x))) return false;
    ++counts.values;
    // std::bit_ceil requires a representable result.
    if (x <= high) {
        if (!equal("bit_ceil", x, ceilingOf(x), std::bit_ceil(x))) return false;
        ++counts.ceilings;
    }
    for (int n : {-width - 1, -width, -1, 0, 1, width - 1, width, width + 1}) {
        if (!equal("rotl", x, turnLeft(x, n), std::rotl(x, n), n) ||
            !equal("rotr", x, turnRight(x, n), std::rotr(x, n), n)) return false;
        ++counts.rotations;
        if (n >= 0 && n < width) {
            if (!equal("<<", x, shiftLeft(x, n), static_cast<Word>(x << n), n) ||
                !equal(">>", x, shiftRight(x, n), static_cast<Word>(x >> n), n)) return false;
            ++counts.shifts;
        }
    }
    return true;
}

int main() {
    Counts counts;
    if constexpr (width <= 16) {
        for (uint64_t x = 0; x < (width == 8 ? 256u : 65536u); ++x)
            if (!check(static_cast<Word>(x), counts)) return 1;
    } else {
        for (int i = 0; i < width; ++i) {
            const Word bit = Word{1} << i;
            for (Word x : {bit, Word(bit - 1), Word(bit + 1), Word(maximum ^ bit), Word(maximum << i)})
                if (!check(x, counts)) return 1;
        }
    }
    std::cout << width << ' ' << counts.values << ' ' << counts.ceilings << ' '
              << counts.rotations << ' ' << counts.shifts << '\n';
}

// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>
#include <limits>

namespace {
std::int64_t compound(std::int64_t x) {
    auto a = x;
    a /= 3;
    a %= 7;
    a |= 32;
    a &= 63;
    a ^= 21;
    a <<= 2;
    a >>= 1;
    return a ^ ~x;
}
}

int main() {
    std::int64_t x;
    while (std::cin >> x) {
        const auto count = x & 63;
        const auto minimum = std::numeric_limits<std::int64_t>::min();
        // The source guards the minimum divided by -1, which is undefined.
        const auto quotient = x == minimum ? x : x / -1;
        const auto remainder = x == minimum ? 0 : x % -1;
        const auto left = x << count;
        const auto right = x >> count;
        std::cout << x / 3 << ' ' << x % 3 << ' ' << quotient << ' ' << remainder
                  << ' ' << (x & 85) << ' ' << (x | 85) << ' ' << (x ^ 85) << ' ' << ~x
                  << ' ' << left << ' ' << right << ' ' << (x | (6 ^ (3 & (7 << (1 + 1)))))
                  << ' ' << compound(x) << '\n';
    }
}

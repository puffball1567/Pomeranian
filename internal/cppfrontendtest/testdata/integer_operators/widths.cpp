// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>
#include <type_traits>

namespace {
template<class T>
std::int64_t arithmetic(std::int64_t x) {
    // Native compound assignment: narrow operands compute in int and convert
    // back. The source reduces signed int and long long inputs so that the
    // sequence does not overflow, which would be undefined.
    if constexpr (std::is_signed_v<T> && sizeof(T) >= sizeof(int)) x %= 100000000;
    T v = static_cast<T>(x);
    v += 3;
    v *= 5;
    v -= 7;
    v /= 3;
    v %= 11;
    v ^= 5;
    v |= 2;
    v &= 31;
    v <<= 2;
    v >>= 1;
    ++v;
    --v;
    return static_cast<std::int64_t>(static_cast<T>(-~(+v)));
}

template<class From, class... To>
void row(std::int64_t x) {
    const auto v = static_cast<From>(x);
    ((std::cout << static_cast<std::int64_t>(static_cast<To>(v)) << ' '), ...);
    std::cout << arithmetic<From>(x);
}

template<class... Types>
void matrix(std::int64_t x) {
    bool first = true;
    ((std::cout << (first ? "" : " "), first = false, row<Types, Types...>(x)), ...);
    std::cout << '\n';
}
}

int main() {
    std::int64_t x;
    while (std::cin >> x) {
        matrix<std::int8_t, std::uint8_t, std::int16_t, std::uint16_t,
               std::int32_t, std::uint32_t, std::int64_t, std::uint64_t>(x);
    }
}

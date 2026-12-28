// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <functional>
#include <iostream>

int rank(std::int8_t) { return 0; }
int rank(std::int32_t) { return 1; }
int rank(std::uint32_t) { return 2; }
int rank(std::int64_t) { return 3; }
int rank(std::uint64_t) { return 4; }

int main() {
    const std::int8_t small = -3;
    const std::uint16_t word = 65535;
    const std::int32_t negative = -1;
    const std::uint32_t one = 1;
    const std::int64_t wide = -1;
    const std::uint64_t top = UINT64_MAX;
    const bool pick = small < 0;
    const std::int64_t mixed = pick ? -1 : one;
    const std::array<std::uint64_t, 2> flags{
        pick ? std::uint64_t{0} : std::uint64_t{1},
        pick ? std::uint64_t{42} : std::uint64_t{0}};
    std::cout << rank(small + word) << '\n' << rank(negative + one) << '\n'
              << rank(one + wide) << '\n' << rank(wide + top) << '\n'
              << small + word << '\n' << word - small << '\n' << word * small << '\n'
              << negative / one << '\n' << negative % std::uint32_t{2} << '\n'
              << ((word & small) ^ (small | word)) << '\n'
              << std::less<>{}(negative, one) << '\n' << (wide < one) << '\n'
              << std::equal_to<>{}(top, wide) << '\n'
              << (true == std::int32_t{1}) << '\n'
              << one + negative << '\n' << top + std::int32_t{1} << '\n'
              << rank(pick ? small : word) << '\n' << rank(pick ? small : small) << '\n'
              << rank(pick ? negative : one) << '\n' << (pick ? negative : one) << '\n'
              << mixed << '\n' << flags[0] << ' ' << flags[1] << '\n'
              << rank((one + negative) + wide) << '\n';
}

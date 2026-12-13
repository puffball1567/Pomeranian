// @koichiro
// @spatial
// @initcheck
#include "api.hpp"
#include <iostream>

std::uint64_t apply(sdk::Owner owner, std::uint64_t factor) noexcept {
    return std::move(owner)(factor);
}

int main() {
    sdk::Owner owner(std::uint64_t{10});
    std::cout << (owner = std::uint64_t{20}) << '\n'
              << owner[std::uint16_t{3}] << '\n'
              << (owner + std::uint16_t{5}) << '\n'
              << (owner + std::uint64_t{5}) << '\n'
              << sdk::live_count() << '\n'
              << apply(std::move(owner), 3) << '\n';
    std::cout << sdk::live_count() << '\n'
              << sdk::released_count() << '\n';
}

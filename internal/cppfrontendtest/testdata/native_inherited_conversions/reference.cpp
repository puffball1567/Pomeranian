// @koichiro
// @spatial
// @initcheck
#include "api.hpp"
#include <iostream>
#include <utility>

std::uint16_t take(sdk::Owner owner) noexcept {
    return static_cast<std::uint16_t>(std::move(owner));
}

int main() {
    sdk::Owner owner(20);
    std::cout << static_cast<std::uint64_t>(std::as_const(owner)) << '\n'
              << static_cast<std::uint64_t>(owner) << '\n'
              << static_cast<std::uint64_t>(std::as_const(owner)) << '\n'
              << std::boolalpha << static_cast<bool>(owner) << '\n'
              << static_cast<std::int32_t>(owner) << '\n'
              << sdk::live_count() << '\n'
              << take(std::move(owner)) << '\n';
    std::cout << sdk::live_count() << '\n'
              << sdk::released_count() << '\n';
}

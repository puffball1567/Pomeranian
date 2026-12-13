// @koichiro
// @spatial
// @initcheck
#include "api.hpp"
#include <iostream>
#include <utility>

std::uint64_t take(sdk::Owner owner) noexcept {
    return std::move(owner).take();
}

int main() {
    sdk::Owner counter(20);
    counter.adjust(22);
    std::cout << counter.read() << '\n'
              << counter.inspect() << '\n'
              << sdk::Owner::scale(7) << '\n'
              << take(std::move(counter)) << '\n';
    std::cout << sdk::live_count() << '\n'
              << sdk::released_count() << '\n';
}

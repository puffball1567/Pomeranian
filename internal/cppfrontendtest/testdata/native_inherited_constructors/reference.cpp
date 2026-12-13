// @koichiro
// @spatial
// @initcheck
#include "api.hpp"
#include <iostream>

void show_pair() {
    const sdk::Owner small(std::uint16_t{20});
    const sdk::Handle wide(std::uint64_t{30});
    std::cout << small.total() << '\n'
              << wide.total() << '\n'
              << sdk::live_count() << '\n';
}

int main() {
    show_pair();
    std::cout << sdk::live_count() << '\n'
              << sdk::released_count() << '\n';
}

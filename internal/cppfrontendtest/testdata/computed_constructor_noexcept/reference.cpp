// @koichiro
// @spatial
// @initcheck
#include "api.hpp"
#include <iostream>

void show_values() {
    const std::int32_t seed = 40;
    const computed_constructors::Value direct(seed);
    const computed_constructors::Handle narrow(std::uint16_t{20});
    const computed_constructors::Derived wide(std::uint64_t{30});
    std::cout << direct.read() << '\n'
              << narrow.read() << '\n'
              << wide.read() << '\n'
              << computed_constructors::live_count() << '\n';
}

int main() {
    show_values();
    std::cout << computed_constructors::live_count() << '\n'
              << computed_constructors::released_count() << '\n';
}

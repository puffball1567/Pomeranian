// @koichiro
// @spatial
// @initcheck
#include "api.hpp"
#include <iostream>
#include <type_traits>

static_assert(std::is_same_v<sdk::Handle::Mode, enum_provider::Protocol::Mode>);

int main() {
    const sdk::Handle::Mode first = sdk::initial();
    const enum_provider::Protocol::Mode ready = sdk::Handle::Mode::Ready;
    const sdk::Handle::Mode next = sdk::advance(ready);
    std::cout << static_cast<std::uint16_t>(first) << '\n'
              << static_cast<std::uint16_t>(ready) << '\n'
              << static_cast<std::uint16_t>(next) << '\n';
    switch (next) {
    case enum_provider::Protocol::Mode::Running:
        std::cout << static_cast<std::uint16_t>(sdk::Handle::Mode::Ready) << '\n';
        break;
    default:
        std::cout << -1 << '\n';
    }
}

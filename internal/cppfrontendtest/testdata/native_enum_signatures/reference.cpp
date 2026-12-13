// @koichiro
// @spatial
// @initcheck
#include "api.hpp"
#include <iostream>
#include <type_traits>

static_assert(std::is_same_v<decltype(sdk::initial()), enum_origin::Protocol::Mode>);
static_assert(!std::is_same_v<decltype(sdk::initial()), sdk::View::Mode>);

int main() {
    const auto first = sdk::initial();
    const auto current = sdk::next(sdk::observe(first));
    std::cout << static_cast<std::uint16_t>(first) << '\n'
              << static_cast<std::uint16_t>(current) << '\n'
              << static_cast<std::uint16_t>(sdk::observe(current)) << '\n';
}

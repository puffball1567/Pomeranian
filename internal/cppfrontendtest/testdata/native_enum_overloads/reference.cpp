// @koichiro
// @spatial
// @initcheck
#include "api.hpp"
#include <iostream>

int main() {
    using Mode = enum_overload_origin::Protocol::Mode;
    const auto by_value = static_cast<Mode (*)(Mode) noexcept>(&sdk::step);
    const auto by_reference = static_cast<Mode (*)(const Mode&) noexcept>(&sdk::step);
    const auto by_integer = static_cast<std::uint16_t (*)(std::uint16_t) noexcept>(&sdk::step);
    const auto first = sdk::initial();
    const auto running = by_value(first);
    const auto paused = by_reference(running);
    std::cout << static_cast<std::uint16_t>(first) << '\n'
              << static_cast<std::uint16_t>(running) << '\n'
              << static_cast<std::uint16_t>(paused) << '\n'
              << by_integer(77) << '\n';
}

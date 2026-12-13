#include "api.hpp"
#include <iostream>
#include <type_traits>

static_assert(std::is_same_v<engine::control::Mode, facade::exposed::Mode>);
static_assert(std::is_same_v<api::State, facade::exposed::Mode>);

int main() {
    const engine::control::Mode running = api::next(facade::exposed::Mode::Waiting);
    const api::State waiting = api::next(running);
    std::cout << static_cast<std::uint16_t>(running) << '\n'
              << static_cast<std::uint16_t>(waiting) << '\n'
              << facade::exposed::add(static_cast<std::int64_t>(running), static_cast<std::int64_t>(waiting)) << '\n';
}

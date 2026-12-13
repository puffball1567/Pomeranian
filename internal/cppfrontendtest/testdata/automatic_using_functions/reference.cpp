#include "api.hpp"
#include "provider.hpp"
#include <iostream>

int main() {
    const engine::Mode running = service::advance(engine::Mode::Waiting);
    const engine::Mode waiting = service::advance(running);
    std::cout << static_cast<std::uint16_t>(running) << '\n'
              << static_cast<std::uint16_t>(waiting) << '\n'
              << service::sum(static_cast<std::int64_t>(running), static_cast<std::int64_t>(waiting)) << '\n';
}

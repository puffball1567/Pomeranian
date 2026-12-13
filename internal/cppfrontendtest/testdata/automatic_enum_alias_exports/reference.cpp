#include "api.hpp"
#include "types.hpp"
#include <iostream>
#include <type_traits>

struct Packet { engine::State state; };

static_assert(std::is_same_v<service::Historical, service::Current>);
static_assert(std::is_same_v<engine::State, service::Current>);

int main() {
    const Packet packet{.state = service::Historical::Waiting};
    const engine::State running = service::advance(packet.state);
    std::cout << static_cast<std::uint16_t>(packet.state) << '\n'
              << static_cast<std::uint16_t>(running) << '\n'
              << static_cast<std::uint16_t>(service::advance(service::Current::Running)) << '\n';
}

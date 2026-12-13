#include "model.hpp"
#include "facade.hpp"
#include <iostream>
#include <type_traits>

struct Packet { model::Mode current; };

static_assert(std::is_same_v<model::Mode, facade::Mode>);
static_assert(model::Mode::Ready == facade::Mode::Ready);

int main() {
    const Packet packet{.current = facade::Mode::Idle};
    const model::Mode ready = facade::next(model::initial());
    std::cout << static_cast<std::uint16_t>(facade::next(packet.current)) << '\n'
              << static_cast<std::uint16_t>(ready) << '\n'
              << static_cast<std::uint16_t>(facade::next(model::Mode::Ready)) << '\n';
}

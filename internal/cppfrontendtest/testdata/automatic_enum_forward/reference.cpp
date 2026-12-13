#include "opaque.hpp"
#include "registry.hpp"
#include <iostream>
#include <type_traits>

static_assert(std::is_same_v<motion::State, playback::State>);

int main() {
    constexpr motion::State ready = motion::State::Ready;
    const motion::State running = playback::advance(motion::sample());
    std::cout << static_cast<std::uint16_t>(ready) << '\n'
              << static_cast<std::uint16_t>(running) << '\n'
              << static_cast<std::uint16_t>(playback::advance(motion::State::Running)) << '\n';
}

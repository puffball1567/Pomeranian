// @koichiro file
// @spatial file
// @initcheck file
#include "modes.hpp"
#include <iostream>

using app::Mode;

struct Packet {
  Mode current;
  Mode history[2];
};

constexpr Mode default_mode = Mode::Ready;
constexpr Mode default_alias = default_mode;
static_assert(default_alias == Mode::AlsoReady);
static_assert(static_cast<std::uint16_t>(Mode::Ready) == 42);

static std::int64_t score(Mode mode = Mode::Idle) {
  switch (mode) {
    case Mode::Idle: return 5;
    case Mode::Ready: return 42;
    default: return 0;
  }
}

int main() {
  const Packet packet{Mode::Ready, {Mode::Idle, Mode::AlsoReady}};
  std::cout << score() << '\n'
            << static_cast<std::uint16_t>(packet.history[0]) << '\n'
            << static_cast<std::uint16_t>(packet.history[1]) << '\n'
            << static_cast<std::int16_t>(app::Offset::Low) << '\n'
            << static_cast<std::uint64_t>(app::Mask::All) << '\n'
            << score(packet.current) << '\n';
}

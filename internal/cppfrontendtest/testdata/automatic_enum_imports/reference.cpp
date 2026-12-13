// @koichiro file
// @spatial file
// @initcheck file
#include "api.hpp"
#include <cstddef>
#include <iostream>

struct Packet {
  app::Mode current;
  app::Mode history[2];
};

union Status {
  app::Mode mode;
  std::uint64_t sequence;
};

static Packet update(Packet packet) {
  packet.current = app::advance(packet.current);
  packet.history[1] = packet.current;
  return packet;
}

int main() {
  const Packet packet{app::Mode::Idle, {}};
  const Packet changed = update(packet);
  Status status{.sequence = 17};
  status.mode = changed.history[1];
  std::cout << static_cast<std::uint16_t>(packet.current) << '\n'
            << static_cast<std::uint16_t>(changed.history[0]) << '\n'
            << sizeof(Packet) << '\n'
            << offsetof(Packet, history[1]) << '\n'
            << static_cast<std::uint16_t>(status.mode) << '\n';
}

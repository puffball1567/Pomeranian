// @koichiro file
// @spatial file
// @initcheck file
#include "modes.hpp"
#include <cstddef>
#include <iostream>

using native_fixture::Mode;

struct Packet {
  std::uint8_t tag;
  Mode current;
  Mode history[2][3];
  bool valid;
};

union Status {
  Mode mode;
  std::uint64_t sequence;
};

static Packet update(Packet packet, std::size_t row, std::size_t column, Mode mode) {
  packet.current = mode;
  std::size_t row_index = 0;
  for (auto& values : packet.history) {
    if (row_index++ != row) continue;
    std::size_t column_index = 0;
    for (auto& value : values) {
      if (column_index++ == column) value = mode;
    }
  }
  return packet;
}

static std::uint16_t value(Mode mode) {
  return static_cast<std::uint16_t>(mode);
}

int main() {
  const Packet original{9, Mode::Idle, {{Mode::Idle}}, true};
  const Packet changed = update(original, 1, 2, Mode::Ready);
  const auto history_value = changed.history[1][2];
  Status status{};
  std::cout << value(status.mode) << '\n';
  status.sequence = 17;
  std::cout << status.sequence << '\n';
  status.mode = history_value;
  const Status saved = status;
  status.sequence = 18;
  std::cout << value(saved.mode) << '\n'
            << value(original.current) << '\n'
            << value(original.history[1][2]) << '\n'
            << value(changed.current) << '\n'
            << value(changed.history[0][0]) << '\n'
            << value(changed.history[0][2]) << '\n'
            << sizeof(Packet) << '\n'
            << alignof(Packet) << '\n'
            << offsetof(Packet, history[1][2]) << '\n'
            << sizeof(Status) << '\n'
            << offsetof(Status, mode) << '\n'
            << (history_value == Mode::Ready && changed.valid ? value(history_value) : 0) << '\n';
}

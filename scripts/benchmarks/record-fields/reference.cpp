// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>

struct Block { std::array<std::array<std::int64_t, 3>, 2> cells; };
struct Packet { Block data; };

static std::int64_t evaluate(std::int64_t x, std::uint64_t bits) noexcept {
  Packet packet{.data = {.cells = {{{x, 3, 5}, {7, x, 9}}}}};
  const auto row = bits & 1;
  const auto col = (bits >> 1) % 3;
  packet.data.cells.at(row)[2] ^= x;
  packet.data.cells[1].at(col) = x;
  auto& cell = packet.data.cells[0].at(col);
  cell = static_cast<std::int64_t>(static_cast<std::uint64_t>(cell) + 7);
  return packet.data.cells[1].at(col) ^ packet.data.cells.at(row).at(col) ^ packet.data.cells[0][2];
}

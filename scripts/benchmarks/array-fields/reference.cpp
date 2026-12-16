// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>
#include <cstdlib>

struct Block { std::int64_t cells[2][3]; };
struct Packet { Block data; };

// @invalidates()
// @returns_into(line)
static std::int64_t& at(std::int64_t (&line)[3], std::uint64_t col) noexcept {
  if (col < 3) { return line[col]; }
  std::abort();
}

static std::int64_t evaluate(std::int64_t x, std::uint64_t bits) noexcept {
  Packet packet{.data = {.cells = {{x, 3, 5}, {7, x, 9}}}};
  const auto row = bits & 1;
  const auto col = (bits >> 1) % 3;
  if (row >= 2) std::abort();
  packet.data.cells[row][2] ^= x;
  at(packet.data.cells[1], col) = x;
  auto& cell = at(packet.data.cells[0], col);
  cell = static_cast<std::int64_t>(static_cast<std::uint64_t>(cell) + 7);
  return at(packet.data.cells[1], col) ^ at(packet.data.cells[row], col) ^ packet.data.cells[0][2];
}

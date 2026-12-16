// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <array>

struct Pair { uint64_t first, second; };
template<class T> struct Header { T tag; };
template<class T> struct Packet { Header<T> header; uint64_t size; };
struct Payload { std::array<uint64_t, 2> data; };
struct Row { uint64_t value; };
struct Page { std::array<Payload, 2> rows; };

uint64_t replaceField(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  Pair pair{y, x};
  pair.first = *word ^ y;
  delete word;
  return pair.first + pair.second;
}

uint64_t nestedHeader(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint32_t(static_cast<uint32_t>(x));
  Packet<uint32_t> packet{{*word}, y};
  packet.header.tag += static_cast<uint32_t>(y);
  delete word;
  return static_cast<uint64_t>(packet.header.tag) ^ packet.size;
}

uint64_t replaceHeader(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y);
  Packet<uint64_t> packet{{x}, x};
  packet.header = {*word};
  delete word;
  return packet.size - packet.header.tag;
}

uint64_t fieldArray(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  Payload packet{{*word, y}};
  packet.data[1] ^= packet.data[0];
  delete word;
  return packet.data[1];
}

uint64_t rowField(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  std::array<Row, 2> rows{{{*word}, {y}}};
  const auto index = y & 1;
  rows[index].value += *word;
  delete word;
  return rows[0].value ^ rows[1].value;
}

uint64_t replaceRow(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y);
  std::array<Row, 2> rows{{{x}, {y}}};
  rows[0] = {*word + x};
  delete word;
  return rows[0].value;
}

uint64_t copyRow(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  std::array<std::array<uint64_t, 2>, 2> grid{{{*word, y}, {y, x}}};
  const auto original = grid[0];
  grid[0][1] += *word;
  delete word;
  return grid[0][1] ^ original[1];
}

uint64_t copyPayload(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  Payload packet{{y, *word}};
  const auto copy = packet.data;
  packet.data[0] = *word;
  delete word;
  return copy[0] + packet.data[0];
}

uint64_t patchCell(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  Page page{{Payload{{x, y}}, Payload{{y, x}}}};
  const auto row = x & 1;
  const auto column = y & 1;
  page.rows[row].data[column] = *word - y;
  delete word;
  return page.rows[0].data[1] ^ page.rows[1].data[0];
}

uint64_t checkedField(uint64_t x, uint64_t y) noexcept {
  struct Sum { bool overflow; uint64_t value; };
  struct Result { Sum sum; };
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  Result result{};
  result.sum.overflow = __builtin_add_overflow(*word, y, &result.sum.value);
  delete word;
  if (result.sum.overflow) return y;
  return result.sum.value;
}

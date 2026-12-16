// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>

struct Packet { std::int64_t samples[3]; };

// @invalidates()
static Packet make_packet(std::int64_t x) {
  return {{x, x + 7, x + 19}};
}

// @invalidates()
static Packet advance(std::uint64_t& cursor, std::int64_t x) {
  cursor = (cursor + 1) % 3;
  return make_packet(x);
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  auto cursor = bits % 3;
  const auto i = bits % 3;
  if (i >= 3) return 0;
  const auto& first = make_packet(x).samples[i];
  const auto& packet = advance(cursor, x);
  const auto j = cursor % 3;
  if (j >= 3) return 0;
  const auto& second = packet.samples[j];
  const auto& third = make_packet(x).samples[j];
  return first + second * 3 + third * 5;
}

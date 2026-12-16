// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>

struct Line { std::int64_t samples[2]; };
struct Matrix { std::int64_t samples[2][3]; };
struct Packet { Line header; Matrix data; };

static Packet make_packet(std::int64_t x) {
  return {{{x, x + 3}}, {{{1, x, 7}, {x + 1, 5, x + 2}}}};
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  const auto i = bits % 2;
  const auto j = bits % 3;
  if (i >= 2 || j >= 3) return 0;
  auto packet = make_packet(x);
  const auto copy = packet;
  auto& edit = packet.header.samples[i];
  const std::int64_t (&row)[3] = copy.data.samples[i];
  edit += row[j];
  std::int64_t (&dest)[3] = packet.data.samples[i];
  dest[j] += edit;
  const std::int64_t (&first)[3] = copy.data.samples[0];
  const auto& snapshot = make_packet(x).header.samples[i];
  return dest[j] + row[j] * 3 + snapshot * 5 + edit + first[j];
}

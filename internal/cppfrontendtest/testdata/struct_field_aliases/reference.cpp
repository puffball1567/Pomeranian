// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>

struct Item { std::int64_t value; std::uint64_t flags; };
struct Packet { Item item; };

static std::int64_t change(Packet* const p, std::int64_t amount) {
  Item& item = p->item;
  const std::int64_t& view = item.value;
  auto* const edit = &p->item.value;
  *edit += amount;
  item.flags ^= 5;
  return view;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  Packet packet{{x, bits}};
  auto& value = packet.item.value;
  const auto before = value;
  const auto after = change(&packet, 2);
  ++value;
  auto* const flags = &packet.item.flags;
  return before + after * 3 + packet.item.value * 7 +
         static_cast<std::int64_t>(*flags & 15);
}

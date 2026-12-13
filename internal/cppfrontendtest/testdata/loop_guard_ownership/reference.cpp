// @koichiro file
#include <cstdint>
#include <memory>
#include <utility>

struct Entry {
  std::unique_ptr<std::int64_t> data;
  std::int64_t tag;
};

std::int64_t take(std::unique_ptr<std::int64_t> p, std::int64_t& calls) {
  ++calls;
  return *p;
}

Entry entry_of(std::int64_t value) { return {std::make_unique<std::int64_t>(value), value * 2}; }

std::int64_t take_entry(Entry entry) { return *entry.data + entry.tag; }

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  auto remaining = x < 0 ? -(x % 8) : x % 8;
  auto value = std::make_unique<std::int64_t>(remaining);
  std::int64_t calls = 0;
  std::int64_t total = 0;
  while (take(std::move(value), calls) > 0) {
    --remaining;
    switch (remaining) {
      case 5: value = std::make_unique<std::int64_t>(remaining); continue;
      case 4: break;
      default: total += remaining;
    }
    if (remaining == 3 && x < 0) break;
    if (remaining == 2 && (bits & 1) != 0) return 500 + total * 100 + calls;
    value = std::make_unique<std::int64_t>(remaining);
  }
  value = std::make_unique<std::int64_t>(total);
  auto left = x < 0 ? 0 : x % 4;
  auto entry = entry_of(left);
  while (take_entry(std::move(entry)) != 0) {
    total += left;
    entry = entry_of(--left);
  }
  auto optional = std::make_unique<std::int64_t>(0);
  while ((bits & 1) == 0 && take(std::move(optional), calls) > 0) {
    optional = std::make_unique<std::int64_t>(0);
  }
  auto selected = std::make_unique<std::int64_t>(x % 3);
  switch (take(std::move(selected), calls)) {
    case -1: total += 9; [[fallthrough]];
    case 0: selected = std::make_unique<std::int64_t>(3); break;
    case 1: selected = std::make_unique<std::int64_t>(10); break;
    default: selected = std::make_unique<std::int64_t>(20);
  }
  return (total + *value + *selected) * 100 + calls;
}

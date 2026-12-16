// @koichiro file
// @refcheck file
#include <cstdint>

static std::int64_t add(std::int64_t& dst, std::int64_t delta) {
  dst += delta;
  return dst;
}

static std::int64_t observe(std::int64_t* const p, const std::int64_t& view) {
  *p += 2;
  return view;
}

static std::int64_t read_value(const std::int64_t* const p) {
  return *p;
}

static std::int64_t forward_value(std::int64_t* const p) {
  const auto snapshot = read_value(p);
  return add(*p, snapshot);
}

static void toggle(std::uint64_t* const mask) {
  *mask ^= 3;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  auto slot = x;
  auto* const p = &slot;
  auto& alias = slot;
  const auto observed = observe(p, alias);
  const auto doubled = forward_value(&alias);
  const auto delta = add(alias, 1);
  const auto nested = add(slot, delta);
  const auto snapshot = read_value(&nested);
  auto word = bits;
  toggle(&word);
  return observed * 5 + doubled * 7 + snapshot * 11 + slot + static_cast<std::int64_t>(word & 7);
}

// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <algorithm>
#include <memory>
#include <new>
#include <utility>

uint64_t limitValue(uint64_t x, uint64_t a, uint64_t b) noexcept {
  const auto bounds = std::minmax(a, b);
  return std::clamp(x, bounds.first, bounds.second);
}

uint8_t withinBounds(uint64_t x, uint64_t a, uint64_t b) noexcept {
  const auto bounds = std::minmax(a, b);
  return x >= bounds.first && x <= bounds.second;
}

uint64_t valueTotal(uint64_t x, uint64_t a, uint64_t b) noexcept {
  return x + a + b;
}

using Counter = std::unique_ptr<uint64_t>;

// @borrows(counter)
static void add(Counter& counter, uint64_t delta) noexcept {
  if (!counter) __builtin_trap();
  *counter += delta;
}

static void release(Counter owner) noexcept {
  delete owner.release();
}

uint64_t boxTotal(uint64_t x, uint64_t a, uint64_t b) noexcept {
  Counter counter(new (std::nothrow) uint64_t(x));
  if (!counter) __builtin_trap();
  add(counter, a);
  add(counter, b);
  if (!counter) __builtin_trap();
  const auto total = *counter;
  release(std::move(counter));
  return total;
}

static void addRaw(uint64_t& counter, uint64_t delta) noexcept {
  counter += delta;
}

uint64_t rawTotal(uint64_t x, uint64_t a, uint64_t b) noexcept {
  // @mem total { free: delete, owner: counter }
  uint64_t* const counter = new uint64_t(x);
  addRaw(*counter, a);
  addRaw(*counter, b);
  const auto total = *counter;
  delete counter;
  return total;
}

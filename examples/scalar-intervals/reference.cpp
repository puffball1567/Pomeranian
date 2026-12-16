// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <algorithm>
#include <cstdint>
#include <exception>
#include <iterator>
#include <memory>
#include <new>
#include <vector>

using Owner = std::unique_ptr<uint64_t>;
using List = std::vector<Owner>;

static Owner makeOwner(uint64_t value) noexcept {
  Owner result(new (std::nothrow) uint64_t(value));
  if (!result) std::terminate();
  return result;
}

static List sequence(uint64_t x, uint64_t y) noexcept {
  List items;
  items.reserve(3);
  items.push_back(makeOwner(x));
  items.push_back(makeOwner(y));
  items.push_back(makeOwner(x + y));
  return items;
}

// @invalidates()
static int64_t offset(int64_t index, int64_t size) noexcept {
  return index < 0 ? std::max(int64_t{0}, size + index) : std::min(size, index);
}

static List selectInterval(List& items, int64_t begin, int64_t end, bool erase) noexcept {
  const auto first = items.begin() + offset(begin, items.size());
  const auto last = items.begin() + offset(end, items.size());
  if (first >= last) return {};
  List selected(std::make_move_iterator(first), std::make_move_iterator(last));
  if (erase) items.erase(first, last);
  return selected;
}

uint64_t extractInterval(uint64_t x, uint64_t y) noexcept {
  auto items = sequence(x, y);
  auto selected = selectInterval(items, static_cast<int64_t>(x), static_cast<int64_t>(y), true);
  return items.size() + (selected.empty() ? 0 : *selected.front().get());
}

uint64_t sliceInterval(uint64_t x, uint64_t y) noexcept {
  auto items = sequence(x, y);
  auto selected = selectInterval(items, static_cast<int64_t>(x), static_cast<int64_t>(y), false);
  return selected.size() + (selected.empty() ? 0 : *selected.front().get());
}

// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <algorithm>
#include <cstddef>
#include <memory>
#include <new>
#include <utility>
#include <vector>

using Counter = std::unique_ptr<uint64_t>;

static Counter counter(uint64_t value) noexcept {
  Counter result(new (std::nothrow) uint64_t(value));
  if (!result) __builtin_trap();
  return result;
}

static std::vector<Counter> counters(uint64_t x, uint64_t y) noexcept {
  auto first = counter(x);
  auto second = counter(y);
  std::vector<Counter> result;
  result.reserve(2);
  result.push_back(std::move(first));
  result.push_back(std::move(second));
  return result;
}

uint64_t moveBox(uint64_t x, uint64_t y) noexcept {
  auto owner = counter(x);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y);
  auto next = std::move(owner);
  *next.get() += *word;
  delete word;
  return *next;
}

uint64_t assignBox(uint64_t x, uint64_t y) noexcept {
  auto target = counter(x);
  auto source = counter(y);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  *word += *target.get();
  target = std::move(source);
  const auto result = *word ^ *target.get();
  delete word;
  return result;
}

struct Page { Counter count; uint64_t mask; };

uint64_t replaceField(uint64_t x, uint64_t y) noexcept {
  Page page{counter(x), y};
  auto incoming = counter(x ^ y);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(*page.count);
  page.count = std::move(incoming);
  page.mask += *word;
  delete word;
  return page.mask ^ *page.count;
}

uint64_t movePage(uint64_t x, uint64_t y) noexcept {
  Page page{counter(y), x};
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  auto next = std::move(page);
  next.mask ^= *word + *next.count.get();
  delete word;
  return next.mask;
}

uint64_t moveList(uint64_t x, uint64_t y) noexcept {
  auto values = counters(x, y);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y & 1);
  auto next = std::move(values);
  const auto value = *word < next.size() ? *next[*word].get() : 0;
  delete word;
  return value;
}

uint64_t replaceItem(uint64_t x, uint64_t y) noexcept {
  auto values = counters(x, y);
  auto incoming = counter(x ^ y);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y & 3);
  const bool ok = *word < values.size();
  if (ok) values[*word] = std::move(incoming);
  else incoming.reset();
  const auto value = *values[0].get();
  delete word;
  return ok ? value : value + 1;
}

static bool reserve(std::vector<Counter>& values, uint64_t count) noexcept {
  if (count > values.max_size()) return false;
  try {
    values.reserve(count);
    return true;
  } catch (const std::bad_alloc&) {
    return false;
  }
}

static bool push(std::vector<Counter>& values, Counter incoming) noexcept {
  if (values.size() == values.max_size()) return false;
  try {
    values.push_back(std::move(incoming));
    return true;
  } catch (const std::bad_alloc&) {
    return false;
  }
}

uint64_t growList(uint64_t x, uint64_t y) noexcept {
  auto values = counters(x, y);
  auto incoming = counter(x + y);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(3 + (x & 7));
  const bool reserved = reserve(values, *word);
  const bool enough = values.capacity() >= *word;
  const bool added = push(values, std::move(incoming));
  const bool present = !values.empty();
  const auto value = present ? *values.back().get() : 0;
  if (present) values.pop_back();
  delete word;
  return reserved && enough && added && present ? value ^ x : y;
}

static bool insert(std::vector<Counter>& values, uint64_t index, Counter incoming) noexcept {
  if (index > values.size() || values.size() == values.max_size()) return false;
  try {
    values.insert(values.begin() + static_cast<std::ptrdiff_t>(index), std::move(incoming));
    return true;
  } catch (const std::bad_alloc&) {
    return false;
  }
}

static uint64_t removeAt(std::vector<Counter>& values, std::size_t index) noexcept {
  if (index >= values.size()) return 0;
  const auto value = *values[index];
  values.erase(values.begin() + static_cast<std::ptrdiff_t>(index));
  return value;
}

uint64_t insertItem(uint64_t x, uint64_t y) noexcept {
  auto values = counters(x, y);
  auto incoming = counter(x + y);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x & 3);
  const bool ok = insert(values, *word, std::move(incoming));
  const auto value = removeAt(values, 1);
  delete word;
  return ok ? value : value ^ x;
}

static bool moveToSecond(std::vector<Counter>& values, uint64_t index) noexcept {
  if (index >= values.size() || values.size() < 2) return false;
  auto start = values.begin();
  if (index == 0) std::rotate(start, start + 1, start + 2);
  if (index > 1) std::rotate(start + 1, start + index, start + index + 1);
  return true;
}

uint64_t reorderList(uint64_t x, uint64_t y) noexcept {
  auto values = counters(x, y);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x & 3);
  const bool swapped = *word < values.size();
  if (swapped) std::swap(values[0], values[*word]);
  const bool moved = moveToSecond(values, *word);
  const auto value = removeAt(values, 0);
  delete word;
  return swapped && moved ? value : value + y;
}

static bool truncateList(std::vector<Counter>& values, int64_t length) noexcept {
  if (length < 0 || static_cast<uint64_t>(length) > values.size()) return false;
  values.erase(values.begin() + length, values.end());
  return true;
}

uint64_t drainList(uint64_t x, uint64_t y) noexcept {
  auto values = counters(x, y);
  // @mem value { free: delete, owner: word }
  auto* const word = new int64_t(static_cast<int64_t>(x));
  const bool ok = truncateList(values, *word);
  const auto count = values.size();
  values.clear();
  const bool empty = values.empty();
  if (!empty) values.pop_back();
  delete word;
  return ok && empty ? y + count : y ^ count;
}

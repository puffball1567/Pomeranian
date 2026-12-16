// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <algorithm>
#include <cstddef>
#include <initializer_list>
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

using List = std::vector<Counter>;

static List counters(std::initializer_list<uint64_t> data) noexcept {
  List result;
  result.reserve(data.size());
  for (auto value : data) result.push_back(counter(value));
  return result;
}

uint64_t swapStorage(uint64_t x, uint64_t y) noexcept {
  auto left = counters({x, y});
  auto right = counters({x ^ y});
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x & 1);
  left.swap(right);
  const auto item = *word < right.size() ? *right[*word].get() : 0;
  const auto front = left.empty() ? 0 : *left.front().get();
  delete word;
  return front + item;
}

uint64_t swapEmpty(uint64_t x, uint64_t y) noexcept {
  auto src = counters({x, y});
  List dest;
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y & 1);
  const bool before = dest.empty();
  dest.swap(src);
  const bool ok = before && src.empty() && !dest.empty();
  const auto item = *word < dest.size() ? *dest[*word].get() : 0;
  delete word;
  return ok ? item : x ^ y;
}

static bool transfer(List& dest, List& src, uint64_t index) noexcept {
  if (&dest == &src || index >= src.size() || dest.size() == dest.max_size()) return false;
  try {
    dest.push_back(std::move(src[index]));
  } catch (const std::bad_alloc&) {
    return false;
  }
  src.erase(src.begin() + index);
  return true;
}

uint64_t transferOne(uint64_t x, uint64_t y) noexcept {
  auto src = counters({x, y});
  auto dest = counters({x ^ y});
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y & 3);
  const bool ok = transfer(dest, src, *word);
  const auto tail = dest.empty() ? 0 : *dest.back().get();
  const auto head = src.empty() ? 0 : *src.front().get();
  delete word;
  return ok ? tail + 3 * head : tail ^ head;
}

// @distinct(src, dest)
static bool transferRange(List& dest, List& src, uint64_t start, uint64_t count) noexcept {
  if (&src == &dest || start > src.size() || count > src.size() - start ||
      count > dest.max_size() - dest.size()) return false;
  try {
    dest.reserve(dest.size() + count);
  } catch (const std::bad_alloc&) {
    return false;
  }
  auto first = src.begin() + start;
  auto last = first + count;
  for (auto it = first; it != last; ++it) dest.push_back(std::move(*it));
  src.erase(first, last);
  return true;
}

uint64_t transferBatch(uint64_t x, uint64_t y) noexcept {
  auto src = counters({x, y});
  auto dest = counters({x + y});
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x & 3);
  const bool ok = transferRange(dest, src, *word, y & 3);
  const auto tail = dest.empty() ? 0 : *dest.back().get();
  const auto count = src.size();
  delete word;
  return ok ? tail + count : tail ^ count;
}

uint64_t transferEvery(uint64_t x, uint64_t y) noexcept {
  auto src = counters({x, y});
  auto dest = counters({x ^ y});
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y & 3);
  const bool ok = transferRange(dest, src, 0, src.size());
  const bool found = *word < dest.size();
  const auto item = found ? *dest[*word].get() : 0;
  const bool moved = ok && src.empty();
  delete word;
  return moved && found ? item : y + 1;
}

uint64_t exchangeItem(uint64_t x, uint64_t y) noexcept {
  auto left = counters({x, y});
  auto right = counters({x ^ y, x + y});
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y & 3);
  const bool ok = (x & 3) < left.size() && *word < right.size();
  if (ok) std::swap(left[x & 3], right[*word]);
  const auto first = *left.front().get();
  const auto last = *right.back().get();
  delete word;
  return ok ? first + last : first ^ last;
}

// All fixture lengths fit in int64_t. Add a negative position to the
// length before clamping so that INT64_MIN needs no negation.
static std::size_t offset(int64_t pos, std::size_t size) noexcept {
  const auto n = static_cast<int64_t>(size);
  return static_cast<std::size_t>(std::clamp<int64_t>(pos < 0 ? n + pos : pos, 0, n));
}

uint64_t fillTail(uint64_t x, uint64_t y) noexcept {
  auto list = counters({x, y});
  // @mem value { free: delete, owner: word }
  auto* const word = new int64_t(static_cast<int64_t>(x));
  const auto start = offset(*word, list.size());
  for (auto i = start; i < list.size(); ++i) *list[i].get() = x ^ y;
  const auto result = *list[1].get() + list.size() - start;
  delete word;
  return result;
}

uint64_t copyOverlap(uint64_t x, uint64_t y) noexcept {
  auto list = counters({x, y, x ^ y, x + y});
  // @mem value { free: delete, owner: word }
  auto* const word = new int64_t(static_cast<int64_t>(x & 1));
  const auto dest = offset(*word, list.size());
  const auto src = offset(1 - *word, list.size());
  const auto count = list.size() - (src > dest ? src : dest);
  for (std::size_t i = 0; i < count; ++i) {
    const auto j = dest > src ? count - i - 1 : i;
    *list[dest + j].get() = *list[src + j].get();
  }
  const auto first = *list[1].get();
  const auto last = *list[2].get();
  delete word;
  return first + 3 * last + count;
}

static void rotateReverseList(List& list, int64_t pivot) noexcept {
  std::rotate(list.begin(), list.begin() + offset(pivot, list.size()), list.end());
  std::reverse(list.begin(), list.end());
}

uint64_t rotateReverse(uint64_t x, uint64_t y) noexcept {
  auto list = counters({x, y, x ^ y});
  // @mem value { free: delete, owner: word }
  auto* const word = new int64_t(static_cast<int64_t>(y));
  const auto n = list.size();
  rotateReverseList(list, *word);
  const auto item = *list.front().get();
  delete word;
  return item + n + list.size();
}

static std::size_t erase(List& list, int64_t start, int64_t end) noexcept {
  const auto first = offset(start, list.size());
  const auto last = offset(end, list.size());
  if (first >= last) return 0;
  list.erase(list.begin() + first, list.begin() + last);
  return last - first;
}

uint64_t eraseSlice(uint64_t x, uint64_t y) noexcept {
  auto list = counters({x, y, x ^ y});
  // @mem value { free: delete, owner: word }
  auto* const word = new int64_t(static_cast<int64_t>(x));
  const auto n = erase(list, *word, static_cast<int64_t>(y));
  const auto result = list.empty() ? y : *list.front().get() + n;
  delete word;
  return result;
}

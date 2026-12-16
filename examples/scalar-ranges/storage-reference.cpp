// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>
#include <memory>
#include <vector>

using List = std::vector<std::unique_ptr<std::uint64_t>>;
extern "C" void swapStorage(List& left, List& right) noexcept {
  left.swap(right);
}
extern "C" bool isEmpty(const List& items) noexcept {
  return items.empty();
}
extern "C" bool swapElements(List& items, uint64_t i, uint64_t j) noexcept {
  if (i >= items.size() || j >= items.size()) return false;
  items[i].swap(items[j]);
  return true;
}
extern "C" bool exchangeElements(List& left, List& right, uint64_t i, uint64_t j) noexcept {
  if (i >= left.size() || j >= right.size()) return false;
  left[i].swap(right[j]);
  return true;
}
extern "C" uint64_t readDefault(const List& items, int64_t i, uint64_t fallback) noexcept {
  if (i < 0 || static_cast<uint64_t>(i) >= items.size()) return fallback;
  return *items[static_cast<std::size_t>(i)].get();
}
extern "C" uint64_t relativeDefault(const List& items, int64_t i, uint64_t fallback) noexcept {
  const int64_t offset = i < 0 ? i + static_cast<int64_t>(items.size()) : i;
  return readDefault(items, offset, fallback);
}

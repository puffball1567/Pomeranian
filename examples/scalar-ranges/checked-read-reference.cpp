// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>
#include <memory>
#include <vector>

using List = std::vector<std::unique_ptr<std::uint64_t>>;

// Preserve the Box invariant check even when the index is in bounds.
extern "C" uint64_t readDefault(const List& items, int64_t i, uint64_t fallback) noexcept {
  if (i < 0 || static_cast<uint64_t>(i) >= items.size()) return fallback;
  const auto& item = items[static_cast<std::size_t>(i)];
  if (item) return *item;
  __builtin_trap();
}

extern "C" uint64_t relativeDefault(const List& items, int64_t i, uint64_t fallback) noexcept {
  const int64_t offset = i < 0 ? i + static_cast<int64_t>(items.size()) : i;
  return readDefault(items, offset, fallback);
}

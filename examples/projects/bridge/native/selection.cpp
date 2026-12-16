#include "selection.hpp"

std::int64_t selection::clampIndex(std::int64_t index, std::int64_t count) noexcept {
  if (count <= 0) return -1;
  if (index < 0) return 0;
  return index < count ? index : count - 1;
}

#include <cstdint>
#include <initializer_list>
#include <limits>
#include <type_traits>

template <typename T, typename Compare>
static bool check(Compare compare) {
  if constexpr (sizeof(T) == 1) {
    for (unsigned i = 0; i < 256; ++i) {
      for (unsigned j = 0; j < 256; ++j) {
        if (!compare(static_cast<T>(i), static_cast<T>(j))) return false;
      }
    }
    return true;
  }
  const auto values = {std::numeric_limits<T>::min(), T(-1), T(0), T(1),
                       T(0x5555555555555555ULL), T(0xaaaaaaaaaaaaaaaaULL),
                       std::numeric_limits<T>::max()};
  for (T x : values) {
    for (T y : values) {
      if (!compare(x, y)) return false;
    }
  }
  return true;
}

// @koichiro file
// @spatial file
// @initcheck file
#include "kernels.hpp"

namespace text_cost {
std::string lower(std::string value) noexcept {
  for (char& c : value) {
    if (c >= 'A' && c <= 'Z') c += 'a' - 'A';
  }
  return value;
}

std::string upper(std::string value) noexcept {
  for (char& c : value) {
    if (c >= 'a' && c <= 'z') c -= 'a' - 'A';
  }
  return value;
}

// Use the original buffer for deletion and stream expanding replacements
// into a single result, without constructing an array of fields.
std::string rejoin(std::string value) noexcept {
  std::string result;
  result.reserve(value.size());
  std::size_t start = 0;
  for (;;) {
    const auto next = value.find(',', start);
    result.append(value, start, next - start);
    if (next == std::string::npos) return result;
    result.append("::");
    start = next + 1;
  }
}

std::string compact(std::string value) noexcept {
  std::erase(value, ',');
  return value;
}
}

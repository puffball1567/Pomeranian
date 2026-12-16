// @koichiro file
// @spatial file
// @initcheck file
#include "kernels.hpp"
#include <vector>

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

template<bool insertSeparator>
static std::string combine(const std::string& value) noexcept {
  std::vector<std::string> fields;
  std::size_t start = 0;
  for (;;) {
    const auto next = value.find(',', start);
    fields.push_back(value.substr(start, next - start));
    if (next == std::string::npos) break;
    start = next + 1;
  }
  std::string result;
  std::size_t size = 0;
  for (const auto& field : fields) size += field.size();
  result.reserve(size + (insertSeparator ? (fields.size() - 1) * 2 : 0));
  for (std::size_t i = 0; i < fields.size(); ++i) {
    if (insertSeparator && i != 0) result.append("::");
    result.append(fields.at(i));
  }
  return result;
}

std::string rejoin(std::string value) noexcept {
  return combine<true>(value);
}

std::string compact(std::string value) noexcept {
  return combine<false>(value);
}
}

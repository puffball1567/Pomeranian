// @koichiro file
// @spatial file
// @initcheck file
#include "record_encoding.hpp"
#include <algorithm>
#include <charconv>
#include <stdexcept>

namespace source_frontend {
// Length framing keeps embedded record strings literal. Repeated JSON quoting
// would otherwise double each escape at every level of nesting.
bool compact_record(const RecordFields& fields) {
  return std::ranges::any_of(fields, [](const auto& field) {
    return field.second.size() >= 128 && field.second.find("record:") != std::string::npos;
  });
}

RecordFields compact_fields(const std::string& type) {
  RecordFields result;
  std::size_t pos = 8; // record:!
  while (pos < type.size()) {
    const auto end = type.find(':', pos);
    if (end == std::string::npos || end == pos)
      throw std::runtime_error("invalid record field name");
    const auto start = type.find(':', end + 1);
    if (start == std::string::npos) throw std::runtime_error("missing record field length");
    std::size_t length = 0;
    const auto number = std::from_chars(type.data() + end + 1, type.data() + start, length);
    if (number.ec != std::errc{} || number.ptr != type.data() + start ||
        length == 0 || length > type.size() - start - 1)
      throw std::runtime_error("invalid record field length");
    result.emplace_back(type.substr(pos, end - pos), type.substr(start + 1, length));
    pos = start + 1 + length;
  }
  return result;
}
}

#pragma once

#include <algorithm>
#include <cstddef>
#include <string>
#include <string_view>
#include <vector>

namespace source_frontend {
struct SourceLocation {
  std::size_t offset = std::string::npos;
  std::size_t line = 0;
  std::size_t column = 0;
};

class SourceLines {
  std::vector<std::size_t> starts{0};
public:
  explicit SourceLines(std::string_view text) {
    for (std::size_t i = 0; i < text.size(); ++i) {
      const char byte = text.at(i);
      if (byte != '\r' && byte != '\n') continue;
      if (byte == '\r' && i + 1 < text.size() && text.at(i + 1) == '\n') ++i;
      starts.push_back(i + 1);
    }
  }
  void resolve(SourceLocation& location) const {
    if (location.offset == std::string::npos) return;
    const auto after = std::ranges::upper_bound(starts, location.offset);
    location.line = static_cast<std::size_t>(after - starts.begin());
    location.column = location.offset - starts.at(location.line - 1) + 1;
  }
};
}

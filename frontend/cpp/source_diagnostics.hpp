#pragma once

#include <cstddef>
#include <stdexcept>
#include <string>
#include <string_view>

namespace source_frontend {
class SourceError : public std::runtime_error {
public:
  const std::size_t offset;
  SourceError(const std::string& message, std::size_t position)
      : std::runtime_error(message + " at byte " + std::to_string(position)), offset(position) {}
};

template <typename Parse>
auto with_source_location(const std::string& path, std::string_view source, Parse parse) {
  try {
    return parse();
  } catch (const SourceError& error) {
    std::size_t line = 1, column = 1;
    bool previous_cr = false;
    for (unsigned char byte : source.substr(0, error.offset)) {
      if (byte == '\r' || byte == '\n') {
        if (byte != '\n' || !previous_cr) ++line;
        column = 1;
      } else if ((byte & 0xc0) != 0x80) {
        ++column;
      }
      previous_cr = byte == '\r';
    }
    throw std::runtime_error(path + ":" + std::to_string(line) + ":" +
                             std::to_string(column) + ": " + error.what());
  }
}
}

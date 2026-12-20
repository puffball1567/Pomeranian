package cppfrontendtest

// Use the checked string view accessor for both nibbles, including embedded NULs.
const nativeHexTextCPP = `#include <string_view>
static void Text(const std::string& value) {
  constexpr std::string_view hex = "0123456789abcdef";
  std::cout << 'h';
  for (unsigned char c : value) std::cout << hex.at(c >> 4) << hex.at(c & 15);
}
`

// @koichiro
#include "integer_literals.hpp"
#include <charconv>
#include <cstdint>
#include <limits>
#include <string>
#include <stdexcept>
#include <vector>

namespace source_frontend {
namespace {
IntegerDataModel selected_data_model{32, 64, 64};

int digit_value(char c) {
  if (c >= '0' && c <= '9') return c - '0';
  if (c >= 'a' && c <= 'f') return c - 'a' + 10;
  if (c >= 'A' && c <= 'F') return c - 'A' + 10;
  return -1;
}

// C++ integer-suffix: an optional unsigned-suffix (u/U) combined in either
// order with an optional long-suffix (l/L) or long-long-suffix (ll/LL).
// Returns the canonical lowercase suffix, or throws for other spellings.
std::string canonical_suffix(const std::string& suffix) {
  std::string rest = suffix;
  bool unsigned_suffix = false;
  if (!rest.empty() && (rest.front() == 'u' || rest.front() == 'U')) { unsigned_suffix = true; rest.erase(0, 1); }
  else if (!rest.empty() && (rest.back() == 'u' || rest.back() == 'U')) { unsigned_suffix = true; rest.pop_back(); }
  std::string length;
  if (rest == "l" || rest == "L") length = "l";
  else if (rest == "ll" || rest == "LL") length = "ll";
  else if (!rest.empty()) throw std::runtime_error("invalid integer literal suffix: " + suffix);
  return (unsigned_suffix ? "u" : "") + length;
}

std::string fixed_type(bool is_unsigned, unsigned bits) {
  return std::string(is_unsigned ? "u" : "i") + std::to_string(bits);
}

bool magnitude_fits(std::uint64_t value, const std::string& type) {
  const bool is_unsigned = type.front() == 'u';
  const unsigned bits = static_cast<unsigned>(std::stoul(type.substr(1)));
  const std::uint64_t maximum = is_unsigned ?
      (bits == 64 ? std::numeric_limits<std::uint64_t>::max() : (std::uint64_t(1) << bits) - 1) :
      (std::uint64_t(1) << (bits - 1)) - 1;
  return value <= maximum;
}
}

IntegerDataModel integer_data_model_widths(const std::string& data_model) {
  if (data_model.empty() || data_model == "lp64") return {32, 64, 64};
  if (data_model == "ilp32" || data_model == "llp64") return {32, 32, 64};
  throw std::runtime_error("unsupported C++ data model");
}
const IntegerDataModel& integer_data_model() { return selected_data_model; }
void set_integer_literal_data_model(const std::string& data_model) {
  selected_data_model = integer_data_model_widths(data_model);
}

std::string normalize_integer_literal(const std::string& spelling) {
  // Normalized tokens can be normalized again (for example by template
  // argument parsing); keep their category.
  if (spelling.find('#') != std::string::npos) return spelling;
  int base = 10;
  std::size_t start = 0;
  if (spelling.size() >= 2 && spelling.at(0) == '0') {
    const auto prefix = spelling.at(1);
    if (prefix == 'x' || prefix == 'X') { base = 16; start = 2; }
    else if (prefix == 'b' || prefix == 'B') { base = 2; start = 2; }
    else if (prefix == 'o' || prefix == 'O') { base = 8; start = 2; }
  }
  // The suffix starts at the first u/U/l/L; none of them is a digit in any
  // supported base.
  auto end = spelling.find_first_of("uUlL", start);
  if (end == std::string::npos) end = spelling.size();
  const auto suffix = canonical_suffix(spelling.substr(end));
  std::string digits;
  bool previous_digit = false;
  for (std::size_t i = start; i < end; ++i) {
    const char c = spelling.at(i);
    if (c == '_') {
      if (!previous_digit) throw std::runtime_error("numeric separator must be between digits");
      previous_digit = false; continue;
    }
    const auto digit = digit_value(c);
    if (digit < 0 || digit >= base) throw std::runtime_error("invalid digit in integer literal");
    digits += c; previous_digit = true;
  }
  if (!previous_digit) throw std::runtime_error("integer literal must end in a digit");
  std::uint64_t value = 0;
  const auto parsed = std::from_chars(digits.data(), digits.data() + digits.size(), value, base);
  if (parsed.ec != std::errc{} || parsed.ptr != digits.data() + digits.size())
    throw std::runtime_error("integer literal exceeds uint64 magnitude");
  // KIR receives canonical decimal text, so downstream readers cannot treat
  // leading decimal zeroes as an implicit octal prefix.
  const std::string category = (base == 10 ? "" : "x") + suffix;
  return std::to_string(value) + (category.empty() ? "" : "#" + category);
}

std::string split_integer_literal_category(const std::string& token, std::string& category) {
  const auto marker = token.find('#');
  if (marker == std::string::npos) { category.clear(); return token; }
  category = token.substr(marker + 1);
  return token.substr(0, marker);
}

bool integer_literal_may_be_unsigned(const std::string& category) {
  return category.find('x') != std::string::npos || category.find('u') != std::string::npos;
}

std::string integer_literal_type(const std::string& text, const std::string& category) {
  const auto digits = !text.empty() && text.front() == '-' ? text.substr(1) : text;
  std::uint64_t value = 0;
  const auto parsed = std::from_chars(digits.data(), digits.data() + digits.size(), value);
  if (parsed.ec != std::errc{} || parsed.ptr != digits.data() + digits.size())
    throw std::runtime_error("integer literal exceeds uint64 magnitude");
  const bool nondecimal = category.find('x') != std::string::npos;
  const bool unsigned_suffix = category.find('u') != std::string::npos;
  const auto length = category.find("ll") != std::string::npos ? 2 : category.find('l') != std::string::npos ? 1 : 0;
  // [lex.icon] table: candidates in order of increasing rank, with widths
  // from the selected data model.
  const auto& model = integer_data_model();
  struct Candidate { bool is_unsigned; unsigned bits; };
  std::vector<Candidate> candidates;
  const auto add = [&](bool is_unsigned, unsigned bits) {
    if (unsigned_suffix && !is_unsigned) return;
    if (!unsigned_suffix && is_unsigned && !nondecimal) return;
    candidates.push_back({is_unsigned, bits});
  };
  if (length == 0) { add(false, model.int_bits); add(true, model.int_bits); }
  if (length <= 1) { add(false, model.long_bits); add(true, model.long_bits); }
  add(false, model.long_long_bits); add(true, model.long_long_bits);
  for (const auto& candidate : candidates) {
    const auto type = fixed_type(candidate.is_unsigned, candidate.bits);
    if (magnitude_fits(value, type)) return type;
  }
  // No standard type can represent the value. Clang and GCC accept such a
  // decimal literal as unsigned long long with a warning; keep that
  // behavior so existing uint64 maxima remain expressible.
  return "u64";
}
}

// @spatial
// @initcheck

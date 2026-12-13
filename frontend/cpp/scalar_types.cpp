// @koichiro
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "native_enums.hpp"
#include <charconv>
#include <cstdint>
#include <limits>
#include <stdexcept>

namespace source_frontend {
std::string source_scalar_type(const std::string& name) {
  if (name == "boolean") return "bool";
  if (name == "string") return "string";
  if (name == "float32") return "f32";
  if (name == "float64") return "f64";
  if (name == "complex64") return "c64";
  if (name == "complex128") return "c128";
  for (const auto width : {8, 16, 32, 64}) {
    const auto bits = std::to_string(width);
    if (name == "int" + bits) return "i" + bits;
    if (name == "uint" + bits) return "u" + bits;
  }
  return "";
}
bool integer_type(const std::string& type) {
  if (integer_parameter_type(type)) return true;
  return type == "i8" || type == "i16" || type == "i32" || type == "i64" ||
         type == "u8" || type == "u16" || type == "u32" || type == "u64";
}
bool integer_parameter_type(const std::string& type) {
  return type.rfind("parameter-integer:", 0) == 0 ||
         type.rfind("parameter-signed-integer:", 0) == 0 ||
         type.rfind("parameter-unsigned-integer:", 0) == 0;
}
bool signed_integer_type(const std::string& type) {
  return type.rfind("parameter-signed-integer:", 0) == 0 ||
         type == "i8" || type == "i16" || type == "i32" || type == "i64";
}
bool numeric_parameter_type(const std::string& type) {
  return integer_parameter_type(type) || type.rfind("parameter-number:", 0) == 0 ||
         type.rfind("parameter-floating:", 0) == 0;
}
bool floating_parameter_type(const std::string& type) {
  return type.rfind("parameter-floating:", 0) == 0;
}
bool unsigned_integer_type(const std::string& type) {
  return type.rfind("parameter-unsigned-integer:", 0) == 0 ||
         type == "u8" || type == "u16" || type == "u32" || type == "u64";
}
bool native_aggregate_scalar(const std::string& type) {
  return type == "bool" || floating_type(type) || native_enum_type(type) ||
         (integer_type(type) && !integer_parameter_type(type));
}
bool literal_fits(const std::string& text, const std::string& type) {
  if (!integer_type(type)) return false;
  const unsigned bits = type.substr(1) == "8" ? 8 : type.substr(1) == "16" ? 16 : type.substr(1) == "32" ? 32 : 64;
  if (type.at(0) == 'u') {
    std::uint64_t value = 0;
    const auto parsed = std::from_chars(text.data(), text.data() + text.size(), value);
    const auto maximum = bits == 64 ? std::numeric_limits<std::uint64_t>::max() : (std::uint64_t(1) << bits) - 1;
    return parsed.ec == std::errc{} && parsed.ptr == text.data() + text.size() && value <= maximum;
  }
  std::int64_t value = 0;
  const auto parsed = std::from_chars(text.data(), text.data() + text.size(), value);
  const auto maximum = bits == 64 ? std::numeric_limits<std::int64_t>::max() : (std::int64_t(1) << (bits - 1)) - 1;
  const auto minimum = bits == 64 ? std::numeric_limits<std::int64_t>::min() : -maximum - 1;
  return parsed.ec == std::errc{} && parsed.ptr == text.data() + text.size() && value >= minimum && value <= maximum;
}
void check_integer_literal(const std::string& text, const std::string& type) {
  if (!literal_fits(text, type)) throw std::runtime_error(type + " literal out of range: " + text);
}
}

// @spatial
// @initcheck

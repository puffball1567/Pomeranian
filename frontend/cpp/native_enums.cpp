// @koichiro
#include "native_enums.hpp"
#include "native_objects.hpp"
#include "function_types.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include <charconv>
#include <stdexcept>
#include <string_view>
#include <utility>

namespace source_frontend {
std::string native_enum_type(const std::string& header,const std::string& symbol,const std::string& underlying, bool unscoped) {
  // Share the header/qualified-identifier checks with native object identities.
  native_object_type(header,symbol);
  if (!integer_type(underlying) || integer_parameter_type(underlying)) throw std::runtime_error("CppEnum requires a fixed-width underlying integer type");
  return "cpp-enum:{\"header\":"+json_string(header)+",\"symbol\":"+json_string(symbol)+",\"underlying\":"+json_string(underlying)+(unscoped ? ",\"unscoped\":true}" : "}");
}
bool native_enum_type(const std::string& type) {return type.rfind("cpp-enum:",0)==0;}
std::string native_enum_underlying(const std::string& type) {
  if (!native_enum_type(type)) return "";
  const std::string marker=",\"underlying\":\"";
  const auto at=type.rfind(marker);
  if (at==std::string::npos||type.size()<at+marker.size()+3) throw std::runtime_error("invalid native enum encoding");
  const auto start=at+marker.size();
  const auto end=type.find('"',start);
  if (end==std::string::npos) throw std::runtime_error("invalid native enum underlying type");
  return type.substr(start,end-start);
}
std::string unscoped_enum_base(const std::string& type) {
  if (!native_enum_type(type) || !type.ends_with(",\"unscoped\":true}")) return {};
  return native_enum_underlying(type);
}

// Keep the original enum identity for overloads and inferred variables. At an
// integral boundary, extract the exact base before any narrowing or promotion.
void lower_unscoped_enum(Expression& value, const std::string& target) {
  const auto base = unscoped_enum_base(value.type);
  if (base.empty()) return;
  const bool cast = !target.empty() && target != base;
  if (cast && target != "bool" && !floating_type(target) &&
      (!integer_type(target) || integer_parameter_type(target))) return;

  Expression result{"enum-value", "", {}, base};
  result.arguments.emplace_back();
  if (cast) {
    Expression outer = target == "bool" ? Expression{"binary", "!=", {}, "bool"}
                                       : Expression{"convert", target, {}, target};
    outer.arguments.push_back(std::move(result));
    if (target == "bool") outer.arguments.push_back(Expression{"literal", "0", {}, base});
    result = std::move(outer);
  }
  // Finish allocating the wrapper before replacing the caller's expression.
  auto& extraction = cast ? result.arguments.front() : result;
  std::swap(value, extraction.arguments.front());
  std::swap(value, result);
}

void check_native_enum(Expression& e) {
  if (e.arguments.size()!=1||!e.type_arguments.empty()) throw std::runtime_error("native enum conversion requires one argument");
  if (e.kind=="enum-value") {
    const auto underlying=native_enum_underlying(e.arguments.at(0).type);
    if (underlying.empty()) throw std::runtime_error("enumValue requires a CppEnum value");
    e.type=underlying;
  } else {
    const auto underlying=native_enum_underlying(e.type);
    if (underlying.empty()||e.arguments.at(0).type!=underlying) throw std::runtime_error("enumFromValue requires its exact underlying integer type");
  }
  e.text.clear();
}
namespace {
bool uses_enum_type(std::string_view type) {
  if (type.find("cpp-enum:") != std::string_view::npos) return true;
  // Symbolic alignas operands use hex so nested type punctuation cannot
  // collide with the alignment descriptor separators.
  for (auto start = type.find("align="); start != std::string_view::npos;
       start = type.find("align=", start + 6)) {
    auto slots = type.substr(start + 6);
    slots = slots.substr(0, slots.find(':'));
    for (auto marker = slots.find('@'); marker != std::string_view::npos;
         marker = slots.find('@', marker + 1)) {
      auto hex = slots.substr(marker + 1);
      hex = hex.substr(0, hex.find_first_of(",+"));
      std::string decoded;
      for (std::size_t i = 0; i + 1 < hex.size(); i += 2) {
        const auto pair = hex.substr(i, 2);
        unsigned byte = 0;
        const auto last = pair.data() + pair.size();
        const auto parsed = std::from_chars(pair.data(), last, byte, 16);
        if (parsed.ec != std::errc{} || parsed.ptr != last) break;
        decoded.push_back(static_cast<char>(byte));
      }
      if (decoded.size() * 2 == hex.size() && uses_enum_type(decoded)) return true;
    }
  }
  return false;
}

bool uses_enum(const Expression& e) {
  if (uses_enum_type(e.type)) return true;
  if ((e.kind=="layout-size"||e.kind=="layout-align"||e.kind=="layout-offset") && uses_enum_type(e.text)) return true;
  for (const auto& t:e.type_arguments) if(uses_enum_type(t)) return true;
  for (const auto& a:e.arguments) if(uses_enum(a)) return true;
  return false;
}
bool uses_enum(const std::vector<Statement>& body) {
  for(const auto& s:body) {
    if(uses_enum_type(s.type)||uses_enum(s.value)||uses_enum(s.index)||uses_enum(s.body)||uses_enum(s.alternative))return true;
    for(const auto& i:s.indices)if(uses_enum(i))return true;
    for(const auto& p:s.path)if(uses_enum(p.index))return true;
    for(const auto& c:s.cases)if(uses_enum(c.value)||uses_enum(c.body))return true;
  }
  return false;
}
}
bool functions_use_native_enums(const std::vector<Function>& functions) {
  for(const auto& f:functions) {
    if(uses_enum_type(f.result_type)||uses_enum(f.body))return true;
    for(const auto& p:f.parameters)if(uses_enum_type(p.type)||uses_enum(p.default_value))return true;
  }
  return false;
}
}
// @spatial
// @initcheck
// @koichiro

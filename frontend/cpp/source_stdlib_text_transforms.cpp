// @koichiro
#include "source_stdlib.hpp"

namespace source_frontend {
std::string standard_text_transforms_source() {
  return R"source(
export function join(parts:Array<string>,separator:string=""):string {
  return parts.join(separator);
}
export function toLowerAscii(value:string):string {
  return value.toLowerAscii();
}
export function toUpperAscii(value:string):string {
  return value.toUpperAscii();
}
)source";
}
}

// @spatial
// @initcheck

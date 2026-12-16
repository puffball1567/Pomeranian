// @koichiro
#include "source_stdlib.hpp"

namespace source_frontend {
std::string standard_text_source() {
  return std::string(R"source(
function asciiSpace(value:uint8):boolean {
  return value==uint8(32)||value==uint8(9)||value==uint8(10)||
         value==uint8(11)||value==uint8(12)||value==uint8(13);
}
export function isEmpty(value:string):boolean { return len(value)==0; }
export function isBlankAscii(value:string):boolean {
  for(let i=0;i<len(value);i+=1) { if(!asciiSpace(value[i])) { return false; } }
  return true;
}
export function trimAsciiStart(value:string):string {
  return value.trimAsciiStart();
}
export function trimAsciiEnd(value:string):string {
  return value.trimAsciiEnd();
}
export function trimAscii(value:string):string {
  return value.trimAscii();
}
export function stripPrefix(value:string,prefix:string):string {
  return value.stripPrefix(prefix);
}
export function stripSuffix(value:string,suffix:string):string {
  return value.stripSuffix(suffix);
}
export function cut(value:string,separator:string):{found:boolean,before:string,after:string} {
  return value.cut(separator);
}
export function cutLast(value:string,separator:string):{found:boolean,before:string,after:string} {
  return value.cutLast(separator);
}
export function splitN(value:string,separator:string,limit:int64):Array<string> {
  return value.splitN(separator,limit);
}
export function split(value:string,separator:string):Array<string> {
  return value.split(separator);
}
)source") + standard_text_transforms_source() + standard_text_hex_source() + standard_text_base64_source() +
      standard_text_bytes_source() + standard_text_utf8_source() + standard_text_sizing_source();
}
}

// @spatial
// @initcheck

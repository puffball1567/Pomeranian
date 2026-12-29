// @koichiro file
// @spatial file
// @initcheck file
#include "source_stdlib.hpp"

namespace source_frontend {
std::string standard_text_source() {
  return R"source(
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

export function join(parts:Array<string>,separator:string=""):string {
  return parts.join(separator);
}
export function toLowerAscii(value:string):string {
  return value.toLowerAscii();
}
export function toUpperAscii(value:string):string {
  return value.toUpperAscii();
}

export function encodeHex(value:string):{ok:boolean,value:string} { return value.encodeHex(); }
export function decodeHex(value:string):{ok:boolean,value:string} { return value.decodeHex(); }

export function encodeBase64(value:string):{ok:boolean,value:string} { return value.encodeBase64(); }
export function decodeBase64(value:string):{ok:boolean,value:string} { return value.decodeBase64(); }
export function encodeBase64Url(value:string):{ok:boolean,value:string} { return value.encodeBase64Url(); }
export function decodeBase64Url(value:string):{ok:boolean,value:string} { return value.decodeBase64Url(); }

export function toBytes(value:string):Array<uint8> { return stringToBytes(value); }
export function fromBytes(value:Array<uint8>):string { return stringFromBytes(value); }

export function isValidUtf8(value:string):boolean { return value.isValidUtf8(); }
export function countUtf8CodePoints(value:string):{ok:boolean,value:int64} { return value.countUtf8CodePoints(); }
export function decodeUtf8(value:string):{ok:boolean,value:Array<uint32>} { return value.decodeUtf8(); }
export function encodeUtf8(value:Array<uint32>):{ok:boolean,value:string} { return value.encodeUtf8(); }
export function utf8CodePointAt(value:string,index:int64):{ok:boolean,value:uint32} { return value.utf8CodePointAt(index); }
export function sliceUtf8CodePoints(value:string,start:int64,end:int64):{ok:boolean,value:string} { return value.sliceUtf8CodePoints(start,end); }
export function indexOfUtf8(value:string,needle:string):{ok:boolean,value:int64} { return value.indexOfUtf8(needle); }
export function lastIndexOfUtf8(value:string,needle:string):{ok:boolean,value:int64} { return value.lastIndexOfUtf8(needle); }
export function splitUtf8(value:string,separator:string):{ok:boolean,value:Array<string>} { return value.splitUtf8(separator); }
export function splitNUtf8(value:string,separator:string,limit:int64):{ok:boolean,value:Array<string>} { return value.splitNUtf8(separator,limit); }
export function replaceUtf8(value:string,needle:string,replacement:string):{ok:boolean,value:string} { return value.replaceUtf8(needle,replacement); }
export function replaceAllUtf8(value:string,needle:string,replacement:string):{ok:boolean,value:string} { return value.replaceAllUtf8(needle,replacement); }

export function repeatBytes(value:string,count:int64,maxBytes:int64):{ok:boolean,value:string} {
  return value.repeatBytes(count,maxBytes);
}
export function padStartBytes(value:string,width:int64,pattern:string,maxBytes:int64):{ok:boolean,value:string} {
  return value.padStartBytes(width,pattern,maxBytes);
}
export function padEndBytes(value:string,width:int64,pattern:string,maxBytes:int64):{ok:boolean,value:string} {
  return value.padEndBytes(width,pattern,maxBytes);
}
)source";
}
}

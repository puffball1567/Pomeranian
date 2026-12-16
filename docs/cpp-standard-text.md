# Standard text utilities

`std/text` exports 37 ordinary source functions. It provides byte-oriented
operations and checked UTF-8 APIs over Pomeranian's owning strings and arrays.
Results own their storage.

```ts
import { trimAscii, splitN, cut } from "std/text"

function result(): int64 {
  const value = trimAscii("  host:8080  ")
  const endpoint = cut(value, ":")
  const parts = splitN(value, ":", 2)
  return endpoint.found ? len(parts) : 0 // 2
}
```

## Exports

The table lists the accepted arguments for each function. The join separator
is optional and defaults to `""`.

| Function | Result | Contract |
| --- | --- | --- |
| `isEmpty(value)` | `boolean` | True exactly when the input has zero bytes. |
| `isBlankAscii(value)` | `boolean` | True for empty input or only bytes 9–13/32. |
| `trimAsciiStart(value)` | `string` | Remove leading ASCII whitespace. |
| `trimAsciiEnd(value)` | `string` | Remove trailing ASCII whitespace. |
| `trimAscii(value)` | `string` | Remove ASCII whitespace at both ends. |
| `stripPrefix(value, prefix)` | `string` | Remove one exact prefix; otherwise return the input unchanged. An empty prefix changes nothing. |
| `stripSuffix(value, suffix)` | `string` | Remove one exact suffix; otherwise return the input unchanged. An empty suffix changes nothing. |
| `cut(value, separator)` | `{found: boolean, before: string, after: string}` | Split around the first exact match, excluding the matched separator. |
| `cutLast(value, separator)` | Same record | Split around the last exact match. |
| `split(value, separator)` | `Array<string>` | All non-overlapping fields, including leading/trailing empty fields. |
| `splitN(value, separator, limit)` | `Array<string>` | Zero limit returns an empty array; any negative limit is unlimited; a positive limit returns at most that many fields, retaining the unprocessed suffix as the final field. |
| `join(parts, separator = "")` | `string` | Concatenate string elements with the exact separator between elements, never before or after. Empty input returns `""`. No implicit element conversion. |
| `toLowerAscii(value)` | `string` | Convert only ASCII `A`–`Z` to `a`–`z`; preserve every other byte. |
| `toUpperAscii(value)` | `string` | Convert only ASCII `a`–`z` to `A`–`Z`; preserve every other byte. |
| `toBytes(value)` | `Array<uint8>` | Independent owning copy of every string byte. |
| `fromBytes(value)` | `string` | Independent owning byte string from an `Array<uint8>`. |
| `encodeHex(value)`, `decodeHex(value)` | `{ok: boolean, value: string}` | [Checked hexadecimal conversion](cpp-text-hex.md). |
| `encodeBase64(value)`, `decodeBase64(value)` | Same record | [Checked standard Base64 conversion](cpp-text-base64.md). |
| `encodeBase64Url(value)`, `decodeBase64Url(value)` | Same record | Checked unpadded URL alphabet conversion. |
| `repeatBytes(value, count, maxBytes)` | Same record | Repeat the byte string within an `int64` output limit. |
| `padStartBytes(value, width, pattern, maxBytes)`, `padEndBytes(value, width, pattern, maxBytes)` | Same record | Pad with a repeated byte pattern within an `int64` output limit. [Byte sizing](cpp-text-sizing.md) |
| `isValidUtf8(value)` | `boolean` | Strict scalar-value UTF-8 validation. |
| `countUtf8CodePoints(value)` | `{ok:boolean,value:int64}` | Checked Unicode scalar count. |
| `decodeUtf8(value)` | `{ok:boolean,value:Array<uint32>}` | Checked independent code points. |
| `encodeUtf8(value)` | `{ok:boolean,value:string}` | Checked encoding from an owning uint32 array. |
| `utf8CodePointAt(value, index)` | `{ok:boolean,value:uint32}` | Checked scalar lookup at a zero-based int64 position. |
| `sliceUtf8CodePoints(value, start, end)` | `{ok:boolean,value:string}` | Checked half-open range of Unicode scalars. |
| `indexOfUtf8(value, needle)` | `{ok:boolean,value:int64}` | First exact scalar match. A valid miss returns -1. |
| `lastIndexOfUtf8(value, needle)` | `{ok:boolean,value:int64}` | Last exact scalar match. A valid miss returns -1. |
| `splitUtf8(value, separator)` | `{ok:boolean,value:Array<string>}` | Checked splitting on a UTF-8 separator. An empty separator splits by scalar. |
| `splitNUtf8(value, separator, limit)` | `{ok:boolean,value:Array<string>}` | Checked splitting with an int64 field limit and an unsplit final remainder. |
| `replaceUtf8(value, needle, replacement)` | `{ok:boolean,value:string}` | Checked first-match literal replacement with owning output. |
| `replaceAllUtf8(value, needle, replacement)` | `{ok:boolean,value:string}` | Checked non-overlapping literal replacement. Empty needles select scalar boundaries. |

ASCII whitespace is exactly space, tab, LF, VT, FF and CR: bytes 32 and 9–13.
NUL, non-breaking space and other Unicode whitespace are not trimmed. Byte
matching preserves embedded NUL, invalid UTF-8 and all other bytes unchanged.

For both cut functions, no match returns `{found: false, before: value,
after: ""}`. Empty separators match at the beginning for `cut` and at the end
for `cutLast`. The presence flag distinguishes these successful empty matches
from absence.

An empty separator splits a nonempty string into individual **bytes**, not
Unicode scalars, grapheme clusters or JavaScript UTF-16 units. An empty input
with an empty separator yields `[]`; with a nonempty separator it yields `[""]`
unless the limit is zero. Thus `split("🐱", "")` has four one-byte fields,
which need not individually be valid UTF-8. `splitN("abc", "", 2)` yields
`["a", "bc"]`. A separator is required; omitting it is a compile-time error.
Limits do not use JavaScript's unsigned-32-bit coercion.

Joining preserves empty elements, embedded NUL and invalid UTF-8. For example,
`join(["a", "", "b"], ",")` yields `"a,,b"`, while `join(["a", "b"])`
yields `"ab"`. Input arrays and strings remain independent owning values.
ASCII case conversion is locale-independent and length-preserving: non-ASCII
letters such as `İ`, `ß` and `Σ` remain unchanged rather than being normalized,
expanded or case-folded.

```ts
import { join, toLowerAscii } from "std/text"

function normalize(words: Array<string>): string {
  return toLowerAscii(join(words, " "))
}
```

## Representation and limits

The standard module registry is shared by import validation and loading.
Aliases and diamond imports reuse the same module; its private `asciiSpace`
helper cannot be imported or intercepted by an unrelated user declaration.
Relative user modules and `std/numeric` compose normally. Unknown `std/...`
paths remain errors instead of filesystem fallbacks. Public C++/C APIs can use
the utilities privately while retaining their existing scalar ABI limits.
These named source imports require file/module compilation, as with
`std/numeric`; raw stdin-only frontend mode does not resolve source imports.

The standard module body passes through the same checks, encoding and C++
emission as user functions. The trim, strip, cut, split, join, ASCII case
and checked byte-sizing functions use the same KIR operations as the
corresponding value methods. Trimming scans boundaries and copies the
retained range once. Splitting searches the original input by position.
Joining computes the exact byte count with overflow checks, reserves
space for the result and appends the fields and separators. ASCII case
conversion updates a private string in place.

The C++ emitter can remove a plain forwarding call for read-only arguments
passed in parameter order, including a trailing default string literal.
Calls with effects, argument snapshots and functions with explicit source
contracts retain their call boundaries. This optimization matches the KIR
body and ownership modes independently of the function name. A function
whose only statement returns an ASCII conversion of its own by-value
parameter can transfer that parameter to the converter. The caller retains
its input. Results, snapshots and by-value arguments can still allocate.
For a nonempty literal delimiter and a literal join separator, the C++
emitter can combine a split and its sole use in a join. It recognizes both
nested expressions and a declaration followed immediately by a terminal
return. For example, this function can stream the replacement into the
result without allocating a field array.

```ts
import { split, join } from "std/text";

function showPath(value: string): string {
  const parts = split(value, "/");
  return join(parts, " > ");
}
```

An empty split delimiter has different boundary semantics. Limited splits,
runtime separators and observable intermediate arrays keep the separate
operations. Eligible one-byte deletions can reuse the private input buffer.
See the [execution order and generated code study](verification/text-order.md).
The [original text cost report](verification/text-cost.md) records measurements
for selected workloads. Owning strings and arrays require the hosted profile.

Eligible whole-string assignments such as `result += part` lower to
`std::string::append` when the suffix is independently read-only and cannot
observe or modify the destination. Calls, unknown operations, self/slice reads
and non-value parameter destinations retain the ordinary snapshot lowering.
This assignment optimization applies to user code as well.

The UTF-8 functions support validation, encoding, scalar lookup, slicing,
search, splitting and literal replacement. Unicode normalization, Unicode case mapping, grapheme
segmentation, formatting and console I/O remain future work. [UTF-8 contracts](cpp-text-utf8.md)

## Verification

The source tests compare sixteen complete result fields across 384 deterministic
input/separator/limit rows with independently written Go logic. Cases include
all ASCII whitespace, NUL, invalid UTF-8, Unicode payloads, empty and overlapping
separators, long strings and minimum/maximum `int64` limits. Additional tests
cover aliases, private-helper isolation, diamond imports, function references,
defaults, independent array copies, `std/numeric` composition and separate
scalar C++/C library clients. Frontend and generated C++ pass Koichiro before
compilation; applicable sanitizer/Valgrind results and exclusions are recorded
in [compiler verification](koichiro-compiler-verification.md).

Additional tests compare nine complete join/case results and eight complete
append/fallback strings plus a call trace across 387 executed rows. They include
the entire ASCII alphabet, non-ASCII letters, NUL/invalid UTF-8, empty arrays and
separators, long payloads, self concatenation, destination-dependent slices,
effectful calls and lexical shadowing. Independent Go byte mapping and string
joining provide the expected results; the old trim/split/cut profile remains
under regression tests.

[Owning byte conversion](cpp-byte-api.md) also connects ordinary imports to
callback and function-value positions. The standard functions accept dynamic
byte storage; fixed `[N]uint8` arrays use the intrinsic or `toByteString` method.
The same profile provides `text.toBytes()` for direct method chains.

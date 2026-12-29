# Checked UTF-8 and Unicode scalar APIs

Pomeranian strings remain owning byte strings. UTF-8 interpretation is explicit;
byte length/indexing, byte-preserving operations and ASCII helpers keep their
existing meanings.

| Method | Result | Contract |
| --- | --- | --- |
| `text.isValidUtf8()` | `boolean` | Strict UTF-8 scalar-value validation, without allocating output. |
| `text.countUtf8CodePoints()` | `{ok:boolean,value:int64}` | Count Unicode scalar values; invalid input yields false/zero. |
| `text.decodeUtf8()` | `{ok:boolean,value:Array<uint32>}` | Independent owning code points; invalid input yields false/empty. |
| `points.encodeUtf8()` | `{ok:boolean,value:string}` | Encode fixed or owning uint32 scalar values; invalid input yields false/empty. |
| `text.utf8CodePointAt(index)` | `{ok:boolean,value:uint32}` | Read a scalar at a zero-based int64 position. Failure returns false and zero. |
| `text.sliceUtf8CodePoints(start, end)` | `{ok:boolean,value:string}` | Copy the bytes in the half-open int64 scalar range. Failure returns false and an empty string. |
| `text.indexOfUtf8(needle)` | `{ok:boolean,value:int64}` | Find the first exact match at a zero-based scalar position. |
| `text.lastIndexOfUtf8(needle)` | `{ok:boolean,value:int64}` | Find the last exact match at a zero-based scalar position. |
| `text.splitUtf8(separator)` | `{ok:boolean,value:Array<string>}` | Split valid UTF-8 into independently owned strings. |
| `text.splitNUtf8(separator, limit)` | `{ok:boolean,value:Array<string>}` | Apply a signed int64 limit to the number of fields. |
| `text.replaceUtf8(needle, replacement)` | `{ok:boolean,value:string}` | Replace the first exact match with literal text. |
| `text.replaceAllUtf8(needle, replacement)` | `{ok:boolean,value:string}` | Replace every non-overlapping exact match with literal text. |

`std/text` exports the same twelve names as ordinary functions. Its `encodeUtf8`
wrapper takes `Array<uint32>`; the method also accepts `[N]uint32`, including
zero length. The other wrappers take a byte string first. Typed wrapper function
values and normal source imports/reexports use the existing callable rules.

```typescript
import {decodeUtf8, encodeUtf8} from "std/text";
const text = "A\0🐱";
const decoded = decodeUtf8(text);             // [65, 0, 0x1f431]
const round = encodeUtf8(decoded.value);      // same bytes, including NUL
const bytes = text.length;                   // 6
const scalars = text.countUtf8CodePoints();   // {ok:true,value:3}
const invalid = "\xc0\x80".decodeUtf8();      // {ok:false,value:[]}
```

Encoding and decoding empty input succeed with empty output. Counting an
empty string returns zero. Scalar values cover U+0000 through
U+10FFFF except U+D800–U+DFFF. Unassigned values, noncharacters, U+FEFF and the
literal replacement character U+FFFD remain ordinary valid scalar values.
Decoding rejects overlong encodings, stray/invalid continuations, truncated
sequences, encoded surrogates and out-of-range values. It never substitutes
replacement characters for malformed input or exposes a partial result.

Scalar access succeeds for `0 <= index < count`. Slicing succeeds for
`0 <= start <= end <= count`, including an empty range at the end. Success
requires valid UTF-8 throughout the input, including bytes after the selected
range. Both operations scan the byte string once. Scalar access returns a
number and slicing copies the selected bytes. Position expressions evaluate
once from left to right after the text expression. The compiler snapshots the
text when later position expressions can change its storage.

```typescript
const text = "A\0🐱日本語";
const cat = text.utf8CodePointAt(int64(2));                     // {ok:true,value:0x1f431}
const part = text.sliceUtf8CodePoints(int64(2), int64(4));      // {ok:true,value:"🐱日"}
const empty = text.sliceUtf8CodePoints(int64(6), int64(6));     // {ok:true,value:""}
```

Search requires valid UTF-8 throughout both operands, including bytes beyond a
match. Malformed input returns `{ok:false,value:0}`. A valid miss returns
`{ok:true,value:-1}`. An empty needle matches at position zero in the forward
direction and at the scalar count in the reverse direction. Matching compares
exact scalar sequences, including NUL, and considers overlapping occurrences.
The compiler evaluates the text before the needle and snapshots the text when
the needle expression can change its storage. The search helpers allocate no
decoded arrays.

```typescript
const text = "A🐱B🐱";
const first = text.indexOfUtf8("🐱");      // {ok:true,value:1}
const last = text.lastIndexOfUtf8("🐱");  // {ok:true,value:3}
const tail = text.lastIndexOfUtf8("");    // {ok:true,value:4}
```

Splitting validates the whole text and separator before allocating fields,
including when the limit is zero or a malformed suffix would fall into the
last field. Failure returns `{ok:false,value:[]}`. A nonempty separator matches
exact scalar sequences from left to right without overlap. Adjacent separators
and separators at either end preserve empty fields. An empty separator
produces one string per scalar, with zero fields for empty input.

`splitNUtf8` accepts an int64 limit. Negative limits allow every field. Zero
returns a successful empty array for valid input. A positive limit retains the
unsplit remainder in the last field when needed. Output fields own their
bytes. The compiler evaluates the text, separator and limit in that order.

```typescript
const fields = "A🐱B🐱".splitUtf8("🐱");       // {ok:true,value:["A","B",""]}
const scalars = "A🐱B".splitUtf8("");         // {ok:true,value:["A","🐱","B"]}
const prefix = "A🐱B".splitNUtf8("", int64(2)); // {ok:true,value:["A","🐱B"]}
```

Replacement validates the entire text, needle and replacement before output
allocation. A valid miss returns an owning copy of the input. Malformed UTF-8
or an output length exceeding string capacity or int64 returns
`{ok:false,value:""}`. The compiler checks the exact output byte count and
reserves that capacity before copying bytes.

An empty needle matches at the beginning for `replaceUtf8`, and at every
scalar boundary, including the final boundary, for `replaceAllUtf8`.
For empty text this inserts the replacement once. Replacement text is literal,
including NUL, dollar signs and sequences such as `$&`. The compiler evaluates
text, needle and replacement in order and snapshots earlier strings when a
later operand can affect their storage.

```typescript
const first = "A🐱B🐱".replaceUtf8("🐱", "猫");  // {ok:true,value:"A猫B🐱"}
const all = "A🐱B🐱".replaceAllUtf8("🐱", "猫"); // {ok:true,value:"A猫B猫"}
const each = "A🐱".replaceAllUtf8("", "|");      // {ok:true,value:"|A|🐱|"}
```

Encoding and decoding validate the whole input before reserving output storage.
Decoding reserves the exact scalar count; encoding reserves the exact byte
count after checking representable string capacity and the language's int64
length bound. These checks do not introduce a new allocation-failure policy.
A single read-only operand is evaluated once and borrowed only within the
immediate generated expression. Returned arrays/strings own independent values;
callers do not manage their lifetimes manually.

These APIs do not add Unicode normalization, case folding, grapheme segmentation,
UTF-16 indexing, locale behavior, replacement decoding or npm/JavaScript
compatibility. Source extension precedence and ordinary type/arity checks still
apply. Storing a builtin method directly, optional builtin invocation and explicit
builtin type arguments retain their existing restrictions; use an imported
wrapper for an ordinary function value. Hosted strings/arrays retain existing
freestanding and native ABI restrictions. Module constant folding for these
operations is not added.

The [executable example](../examples/text-utf8.kirsrc) returns 42. See
[verification evidence](verification/text-utf8.md) for complete scalar/byte
comparisons and memory checks.

The scalar access example also returns 42. [Example](../examples/text-utf8-access.kirsrc) · [Verification](verification/text-utf8-access.md)

The search example combines both directions with scalar slicing and returns 42.
[Example](../examples/text-utf8-search.kirsrc) · [Verification](verification/text-utf8-search.md)

The split example checks owning results, bounded splitting and invalid input.
[Example](../examples/text-utf8-split.kirsrc) · [Verification](verification/text-utf8-split.md)

The replacement example checks first-match and all-match replacement and
owning output after input reassignment.
[Example](../examples/text-utf8-replace.kirsrc) · [Verification](verification/text-utf8-replace.md)

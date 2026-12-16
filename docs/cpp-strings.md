# Hosted string values

The source `string` type is an owning, length-bearing byte string. It can hold
UTF-8 text, embedded zero bytes and arbitrary byte values without a terminator
convention. It is not JavaScript UTF-16 string semantics.

```ts
function surround(text: string, suffix: string = "!"): string {
  return "[" + text + "]" + suffix;
}
function result(): int64 {
  let text = surround("日本語");
  text += "\0";
  const content = slice(text, 1, len(text) - 3);
  assert(content == "日本語");
  return indexOf(text, content);
}
```

Supported operations:

| Syntax | Meaning |
| --- | --- |
| `"text"`, `'text'` | Byte string literal; quotes do not change the type |
| `a + b`, `a += b` | Concatenation of strings, with no implicit numeric conversion |
| `a == b`, `a != b` | Byte-for-byte equality, including embedded NUL |
| `a < b`, `a <= b`, `a > b`, `a >= b` | Lexicographic unsigned-byte ordering |
| `len(text)` | Byte length as int64 |
| `text[index]` | Bounds-checked byte as uint8 |
| `slice(text, start, end)` | Owning copy of bytes in `[start, end)` |
| `indexOf(text, needle, position = 0)` | First matching byte offset at or after the clamped position, or -1 |
| `lastIndexOf(text, needle, position = len(text))` | Last match whose starting byte offset is at or before the clamped position, or -1 |
| `startsWith(text, prefix, position = 0)` | Prefix test beginning at the clamped position |
| `endsWith(text, suffix, endPosition = len(text))` | Suffix test ending immediately before the clamped end position |
| `includes(text, needle, position = 0)` | Whether a byte substring occurs at or after the clamped position |
| `replace(text, needle, replacement)` | Replace the first literal byte match; return an owning value |
| `replaceAll(text, needle, replacement)` | Replace non-overlapping literal byte matches left to right |
| `stringFromBytes(bytes)` | Owning string copied from a fixed `[N]uint8` array |
| `stringToBytes<N>(text)` | Owning `[N]uint8` copy; traps unless byte length equals N |
| `formatInteger(value, base = 10)` | Locale-independent base-2-through-36 string for a fixed-width integer |
| `parseInteger<T>(text, base = 10)` | Checked integer parse as `{ok: boolean, value: T}` |

Indexing and slicing offsets are integer values; negative offsets, reversed
slices and offsets beyond the bounds trap. A slice may end at the length and may be empty. Byte
indexing requires an existing byte. Slicing may split a UTF-8 encoding; this
profile does not validate or normalize Unicode. Byte assignment through an
index is rejected: assign or concatenate a new string value instead.

Literals accept raw source bytes and `\n`, `\r`, `\t`, `\0`, `\\`, escaped
quotes and `\xHH`. Unicode escapes, raw newlines and interpolation are not yet
supported. A literal is limited to 65,536 decoded bytes. KIR stores literal
payloads as canonical lowercase hex, keeping arbitrary bytes out of JSON string
and generated C++ token interpretation. Runtime string length is not limited to
the literal-size cap.

## Byte ordering

Ordering compares the first differing byte as a value from 0 through 255.
When one string is a prefix of the other, the shorter string sorts first;
identical strings satisfy `<=` and `>=`, but not `<` or `>`. Empty strings and
embedded NUL use the same rules. Both operands must be strings: there is no
implicit number conversion, locale collation, Unicode normalization or
JavaScript UTF-16 ordering. For example, `"\x7f" < "\x80"` and `"a" < "a\0"`.
Comparisons evaluate each operand once, left to right, preserving its value
before comparing. They return boolean values usable in branches, loops and
array callbacks. The generated comparison uses `std::string::compare`, with
unsigned-byte character traits. Operands borrow internally when later operand
evaluation is proven read-only; otherwise they retain owning snapshots.
Snapshot copies may allocate, while comparison itself does not allocate.

## Literal search and replacement

`lastIndexOf` selects the rightmost literal match, including overlapping matches:
`lastIndexOf("aaaa", "aa")` is 2. Empty input with an empty needle returns 0;
a needle longer than the input returns -1. Both search functions return int64
byte offsets, evaluate their operands once left to right, and do not interpret
regular expressions or Unicode characters. Search, includes, prefix and suffix
operations accept an optional exact `int64` position. Negative positions clamp
to zero, and positions above the byte length clamp to the length. Both signed
extremes are valid, with no unchecked signed arithmetic or indexing. Unlike
[fixed-array search starts](cpp-array-value-search.md), negative string positions
are **not** end-relative. Other integer widths require explicit conversion.

```ts
indexOf("ababa", "aba", 1);       // 2
lastIndexOf("ababa", "aba", 1);   // 0
lastIndexOf("ababa", "aba", 2);   // 2: bounds the start, not the match end
startsWith("abcdef", "cd", 2);    // true
endsWith("abcdef", "cd", 4);      // true: considers the prefix "abcd"
includes("ababa", "aba", -1);     // true: position clamps to zero
```

Searching for an empty needle returns the clamped position. `includes`,
`startsWith` and `endsWith` accept an empty needle at every clamped position,
including an empty input. Input, needle and explicit position are evaluated
once in source order before range checking, even when the input or needle is
empty. The generated operation borrows internally when subsequent operand
evaluation is proven read-only, retaining owning snapshots otherwise. It does
not mutate the input, create a substring for a prefix/suffix test, or add a
dynamic search container. Snapshot copies can allocate. These semantics also apply
to pure module constants; a folded numeric result can provide an array extent.

Search and replacement use literal bytes, not regular expressions. Replacement
bytes such as `$&` have no special expansion. Inserted bytes are never searched
again: `replaceAll("aa", "a", "aa")` produces `"aaaa"`. A missing match preserves
the content; an empty replacement deletes matched bytes. Empty search has an
explicit byte-based rule: `replace(text, "", value)` prepends once, while
`replaceAll(text, "", value)` inserts before, between and after all bytes. For
empty input both produce `value`. This may split UTF-8 characters and is not
JavaScript UTF-16 or Go rune-boundary replacement semantics. Each operand is
evaluated once, left to right, before replacement starts. Ordinary user-defined
functions may shadow these built-in names.

## Byte iteration

```ts
function checksum(text: string): int64 {
  let sum = 0;
  for (const [index, value] of text.entries()) {
    sum += (index + 1) * int64(value);
  }
  return sum;
}
```

`for (const value of text)` binds each byte as uint8; `entries()` additionally
binds its zero-based int64 byte offset. This is byte iteration, not JavaScript
string iteration or Go's rune-based string range. UTF-8 characters may span
multiple iterations; NUL and invalid UTF-8 bytes are preserved.

The source expression is evaluated once into an owning snapshot. Reassigning
the original string inside the loop does not alter the snapshot or its length.
Each iteration creates fresh bindings; `let` permits local changes to the byte
or index without changing the snapshot or cursor, while `const` rejects them.
Empty strings execute no body iterations. Nesting, break, continue and early
return use the same lowering as fixed-array loops. The snapshot is released on
normal loop exit. `entries()` is loop syntax, not an escaping iterator value;
Unicode iteration and user-defined iterators remain unsupported.

## Fixed byte-array boundaries

```ts
export function packetText(bytes: [4]uint8): [4]uint8 {
  const text = stringFromBytes(bytes);
  return stringToBytes<4>(slice(text, 1, 4) + "!");
}
```

These conversions preserve every byte, including NUL and invalid UTF-8. They do
not add terminators, validate Unicode, truncate or pad. `N` is a literal length
from 0 through 4096. An empty array converts to an empty string, and
`stringToBytes<0>("")` is valid. Length mismatch is a runtime fail-stop check.
The input is evaluated once and borrowed only during the conversion; the result
owns independent storage. No source-visible pointer or borrowed view escapes.

Native C++ callers can pass and receive the existing `std::array<uint8_t, N>`
public interface while the implementation uses strings internally. This does
not expose `std::string` ABI or add arrays to C ABI exports.

## String switches

```ts
function command(text: string): int64 {
  switch (text) {
    case "start": return 1;
    case "stop": return 0;
    default: return -1;
  }
}
```

Switch subjects are owning snapshots evaluated once. Cases must be strings and
compare exact bytes, including NUL and invalid UTF-8. Runtime case expressions
are evaluated left to right until the first match; later expressions are not
evaluated. `default` is selected only if no case matches, irrespective of its
position. Duplicate literal byte strings are rejected, including differently
escaped spellings of the same bytes. Dynamic cases may match the same value;
the first match wins.

The existing source fallthrough rules apply: reaching the end of a case enters
the next case body without evaluating its label. `break` leaves the switch,
`continue` targets an enclosing loop and `return` exits the function. Nested
switches, empty switches and case-local blocks are supported. String snapshots
and case-local owning values are released on ordinary scope exits. Move-only
owner transfers across switch joins remain subject to the existing restriction.

## Integer conversion and radix

```ts
function result(): int64 {
  const parsed = parseInteger<int64>("+0042");
  if (!parsed.ok) { return -1; }
  assert(formatInteger(parsed.value) == "42");
  return parsed.value;
}
```

`T` is an integer type (or integer alias): int8/int16/int32/int64 or their
unsigned counterparts. The optional fixed-integer `base` selects 2 through 36;
omitting it retains decimal behavior. A base outside this range traps, including
when parsing empty text. There is no base-zero autodetection. Formatting uses
lowercase `a` through `z` above digit nine; parsing accepts either ASCII case.
Negative signed values use a minus sign, not a two's-complement bit pattern.

Parsing accepts digits valid in the selected base, optional leading
`+`, and leading zeroes. Signed targets also accept `-`; unsigned targets reject
every negative spelling, including `-0`. At least one digit is required. Whitespace,
separators, decimals, Unicode digits, NUL, trailing bytes and
values outside the target range are rejected. The entire input must match:
there is no partial parse or truncation. Failure returns `ok=false, value=0`;
success returns `ok=true` with the exact value. This differs from JavaScript
`parseInt` prefix parsing and does not imply floating-point support.

Radix prefixes have no special meaning: `"0xff"` fails in base 16, but `"0x"`
is valid base-36 digits. `formatInteger(255, 16)` returns `"ff"` and
`parseInteger<uint8>("FF", 16)` returns `{ok: true, value: 255}`.

Formatting has no padding, prefixes or leading plus. Booleans, strings and
aggregates are not implicitly converted. Each operand is evaluated once,
left to right. The C++ helpers use `std::to_chars` and `std::from_chars`;
parsing borrows the input during the helper call and returns a plain record
without allocating a result string. With an explicit radix, the input is
snapshotted before evaluating the radix expression; that copy may allocate.
Formatting uses a 66-byte stack scratch buffer and returns an owning string.
Hosted memory policy still
applies, including when string-valued callbacks or aggregate algorithms compose
these operations. Allocation failure follows the existing fail-stop policy.

## Fixed arrays and records

```ts
type Item = { name: string, tags: [2]string };
function build(name: string): Item {
  return { name: name, tags: [name, "default"] };
}
function result(): int64 {
  let item = build("example");
  const saved = item;
  item.tags[0] = "edited";
  assert(saved.tags[0] == "example");
  const lengths = map(saved.tags, (s: string): int64 => len(s));
  return reduce(lengths, (a: int64, n: int64): int64 => a + n, 0);
}
```

Fixed arrays and structural records can contain owning strings, including
nested arrays/records. Construction, return, assignment and updates preserve
independent value copies. Empty arrays have explicit types, such as `[0]string`.
Equality compares content recursively; callback-bearing aggregates remain
noncomparable. Existing destructuring/rest patterns, range iteration,
`concat`, `repeat`, `slice`, `toReversed`, `withElement`, `map`, folds and
predicate algorithms also accept the corresponding string-containing types.
String accumulators are supported by `reduce` and `reduceRight`.

The existing shape budget counts aggregate slots, not heap bytes: up to 4096
storage units does not bound the total string payload. Copies may allocate and
the ordinary hosted allocation-failure policy applies. RAII destroys each
contained string on ordinary scope exit or reassignment.

Write a new value or use `+=` to append to a mutable string field/array element,
including mixed nested paths such as `items[index()].name += suffix()`.
Selectors are evaluated once from left to right, then the right-hand side is
evaluated once into an owning snapshot, then the checked target is read and
updated. Self-append is valid. Bounds checks occur after right-hand-side
evaluation, matching existing indexed compound updates. Other string compound
operators and implicit numeric conversion are rejected, as is const mutation.
String-bearing aggregates cannot cross public native/C ABI signatures, and
`sizeOf`, `alignOf`, `offsetOf` and bit casts do not expose their representation.

## Ownership and target limits

String-valued callbacks use the existing function-value machinery:

```ts
type Transform = (text: string) => string;
function bracket(text: string): string { return "[" + text + "]"; }
function apply(text: string, transform: Transform = bracket): string {
  return transform(text);
}
function result(): int64 {
  const steps: [1]Transform = [bracket];
  return len(apply("hello", steps[0]));
}
```

Capture-free callbacks can be selected, returned, forwarded, stored in arrays
or records, and given defaults. String parameters and results retain owning
value semantics. Callback storage remains a function pointer, not a heap-backed
closure environment. Nullable callbacks support existing coalescing and
discarded optional calls; invoking null without a guard traps.

Existing nonescaping `const` captures also accept strings. Such bound local
callables can be invoked or given further `const` aliases in their lexical
scope, including use as synchronous fixed-array callbacks. They cannot be
returned or passed to arbitrary callback parameters. Mutable captures and escaping captured closures
remain rejected. Capturing strings does not introduce borrowed string views.

Hosted memory is required even when strings occur only in a nested callback
signature, such as an array of records containing callbacks in an unused
function. This conservative rule ensures that callback use cannot silently add
a hosted dependency to a freestanding module.

Local variables, assignments, aliases, direct function parameters/results,
defaults, conditional values and loops support strings. Assignment and argument
passing have value semantics: changing a copy does not change the original.
The C++ representation is initially `std::string`, using automatic RAII release,
not GC, user-managed allocation or borrowed views. Returning a slice or a
temporary cannot leave a view into a destroyed object.

Allocating strings require KIR `memory: hosted`, emitted by the source frontend
when strings are used. The KIR validator rejects an implicit heap in a module
without this policy, including unused functions. The retained Go emitter rejects
this string path. Strings cannot cross the executable or selected library C ABI.
Ordinary native C++ exports support [owning string and fixed-array signatures](cpp-library-strings.md).
Floating-point text
conversion is not connected yet.

This hosted storage policy belongs to the string API. Allocator selection, shared
resource budgets, fixed-capacity strings and freestanding strings remain future
work. Allocation failure follows the generated noexcept boundary's fail-stop
behavior; there is no recovery or unwinding guarantee for that failure.

## Cost model and verification

Length lookup borrows internally for the duration of the operation and adds no
string copy. String operations stage operands once, left to right. A string is
borrowed for the operation when every later operand is a recognized read-only
expression; calls, unknown operations and generic operators conservatively
retain the earlier owning snapshot. This also avoids copying an entire string
for ordinary byte indexing. The borrow never escapes the operation and does
not change the independence of user-visible string, array or record copies.

Value-callable invocation still snapshots its actual arguments left to right,
then moves private staged strings, arrays and records into by-value parameters.
It never moves the caller's original storage.

Terminal record/array construction can also transfer independently owning
string storage from locals or by-value parameters into the returned value.
This applies only when the complete return expression consists of aggregate
builders, plain variable reads and literals, and the transferred variable is
read exactly once across that tree. Repeated sources retain copies. Borrowed
parameters, projections, calls, conditionals and unknown operations do not gain
this optimization. Nonterminal construction still copies normally, and a
whole-variable return is left to native return-value optimization/implicit moves.
There is no user-written move or change to the function ABI.

A freshly declared value record can transfer its owning string-bearing fields
into immediately adjacent field-local declarations. Each transferred field must
be read only once in that run, with no later mention of the source record,
including nested branches, loops, captures, write targets and index expressions.
Repeated fields retain copies; unrelated disjoint fields can still transfer.
An intervening operation ends the eligible run. Parameters and other nonlocal
storage are not candidates. Transfers apply to the selected field, never the
whole record, and ordinary independent copies remain independent.

Concatenation, substrings and required value copies can still allocate. No
general performance or maximum-memory bound is claimed for this hosted profile.

Differential tests use handwritten Go byte-string operations with empty strings,
UTF-8 bytes, NUL and non-UTF-8 bytes. Separate generated-program tests repeatedly
exercise strings longer than typical small-string buffers, copying, assignment,
nested scopes, byte-array round trips and early returns under ASan/UBSan,
Valgrind and standalone LSan.
Compiler memory checks and generated-program lifetime checks are reported
separately in the verification record.

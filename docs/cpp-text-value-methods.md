# Text value methods

Byte strings and string arrays expose six text methods without importing a
standard module. Results use automatically managed independent storage. The
contracts match the corresponding functions in `std/text`.

For ASCII case conversion, prefix/suffix removal and checked first/last cuts,
see [text transforms](cpp-text-transforms.md).

| Receiver | Method | Result |
| --- | --- | --- |
| `string` | `trimAscii()` | A copy without leading or trailing ASCII whitespace. |
| `string` | `trimAsciiStart()` | A copy without leading ASCII whitespace. |
| `string` | `trimAsciiEnd()` | A copy without trailing ASCII whitespace. |
| `string` | `split(separator)` | An owning `Array<string>` of all parts. |
| `string` | `splitN(separator, limit)` | An owning `Array<string>` limited as described below. |
| `Array<string>` or fixed string array | `join(separator = "")` | An owning string containing all elements with separators between them. |

```ts
function result(): int64 {
  const parts = " 40 : 2 ".trimAscii().split(":")
  const cleaned = parts.map((part: string): string => part.trimAscii())
  assert(cleaned.join("+") == "40+2")
  return 42
}
```

The [runnable example](../examples/text-value-methods.kirsrc) parses the two
cleaned fields and returns their sum. Literal method selectors such as
`text["split"](separator)` and `parts["join"]()` use the same checking.

## Byte and limit contracts

ASCII whitespace is exactly space, tab, LF, VT, FF and CR. Trimming does not use
the process locale and does not remove non-ASCII whitespace. NUL and arbitrary
non-ASCII bytes remain ordinary data.

Separators are literal byte strings. Nonempty separators are matched from left
to right without overlaps; leading, adjacent and trailing separators preserve
empty fields. An empty separator splits individual bytes, including the bytes
within UTF-8 sequences. Splitting an empty string with an empty separator returns
an empty array; a nonempty separator returns a single empty field.

`splitN` requires an `int64` limit:

- Zero returns an empty array.
- A negative limit performs an unlimited split.
- A positive limit returns at most that many parts. The last part contains the
  unprocessed suffix, including any remaining separators.

For example, `"a,b,c".splitN(",", 2)` returns `["a", "b,c"]`.
`"abc".splitN("", 2)` returns `["a", "bc"]`.
`split` is the unlimited form. This bounded-suffix contract is the existing
Pomeranian text contract; it does not truncate the suffix as JavaScript split's
limit would.

`join` accepts string elements only and preserves empty elements. An empty
array produces an empty string, and a one-element array receives no separator.
Omitting the separator means an empty separator. No implicit conversion of
numbers, booleans or null values is performed.

## Evaluation, storage and implementation

The receiver is evaluated once before explicit arguments, from left to right.
Results remain independent of their inputs and of later returned updates.
Read-only operand staging can borrow input storage when later operands are
proven not to change it; calls and unknown effects retain a snapshot. This
preserves the source value observed before a later argument's effects.

The frontend lowers methods into six KIR text operations, with independent
arity, operand/result and metadata validation. The C++ runtime uses native
byte-string searches, including single-byte search for one-byte delimiters.
Splitting builds the output vector in place. Joining checks the total byte
count against the result string's maximum size before reserving space and
appending the parts. These paths are shared with the corresponding
[standard functions](cpp-standard-text.md). See the
[measured workloads](verification/text-cost.md) for allocation counts.
The text-processing helper prelude is emitted only in modules that use these
operations; other byte-string programs do not acquire the additional helpers.

Methods retain the [collection lookup rules](cpp-collection-methods.md#lookup-and-evaluation).
Declared extensions retain priority; ordinary free/local names do not replace
builtin properties. Builtin saved references, optional builtin calls and
explicit builtin method type arguments remain rejected. Allocating text
operations require the hosted profile. RegExp, Unicode text processing and JS
dynamic behavior are not added.

See the [progress checklist](cpp-source-progress.md) and
[executed verification results](koichiro-compiler-verification.md).

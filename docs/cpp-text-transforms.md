# ASCII and literal text transforms

Byte strings offer six direct methods with the same contracts as their
`std/text` counterparts. They return automatically owned values; no import or
manual lifetime management is required.

| Method | Result |
| --- | --- |
| `toLowerAscii()` | A string with ASCII `A`–`Z` converted to `a`–`z`. |
| `toUpperAscii()` | A string with ASCII `a`–`z` converted to `A`–`Z`. |
| `stripPrefix(prefix)` | A string with at most one matching literal prefix removed. |
| `stripSuffix(suffix)` | A string with at most one matching literal suffix removed. |
| `cut(separator)` | `{found, before, after}` split around the first literal match. |
| `cutLast(separator)` | The same record shape, using the last literal match. |

```ts
function result(): int64 {
  const text = "PREFIX:40+2:TAIL".stripPrefix("PREFIX:").stripSuffix(":TAIL")
  const pieces = text.cut("+")
  assert(pieces.found && pieces.before == "40" && pieces.after == "2")
  assert("aZ".toUpperAscii().toLowerAscii() == "az")
  return 42
}
```

The [runnable example](../examples/text-transforms.kirsrc) parses the resulting
fields and adds them. Literal selectors such as `text["cutLast"](separator)`
have the same checking as dot syntax. Cuts produce ordinary owning records
usable in variables, arrays, supported Maps, parameters/results and field access.

## Exact byte contracts

Case conversion changes only ASCII letters. NUL, invalid UTF-8 bytes and every
byte above `0x7f` remain unchanged. No locale lookup, Unicode case folding or
normalization occurs. Lowercase and uppercase conversion are each idempotent.

Prefix/suffix matching uses exact bytes. A missing match returns unchanged
contents; an empty prefix or suffix also leaves the contents unchanged. Removal
happens once, so `"aaaa".stripPrefix("aa")` returns `"aa"`.

Cuts preserve the separator-free portions and remove exactly the selected
match. For example:

| Expression | Result |
| --- | --- |
| `"a:b:c".cut(":")` | `{found: true, before: "a", after: "b:c"}` |
| `"a:b:c".cutLast(":")` | `{found: true, before: "a:b", after: "c"}` |
| `"abc".cut(":")` | `{found: false, before: "abc", after: ""}` |
| `"abc".cut("")` | `{found: true, before: "", after: "abc"}` |
| `"abc".cutLast("")` | `{found: true, before: "abc", after: ""}` |

The empty separator is found even in an empty string, producing two empty
fields and `found: true`. First/last matching also applies to overlapping
separators: `"aaaaa".cutLast("aa")` returns `before: "aaa"` and `after: ""`.
Missing matches are ordinary results, without deliberate crashes or traps.

## Evaluation and implementation

The receiver runs once before the explicit operand. Independent owning results
preserve their inputs. Existing operand staging borrows storage only when later
operands are proven read-only; calls and unknown effects require snapshots.
The [collection method lookup rules](cpp-collection-methods.md#lookup-and-evaluation)
retain declared extension priority and ordinary-name isolation. Builtin saved
references, optional calls and explicit method type arguments remain rejected.

The frontend lowers to six KIR transform operations with independent arity,
operand/result and metadata validation. C++ uses native literal searches
and selects record fields from the validated record layout. The ASCII
converter updates its private string in place. It can take over a by-value
parameter in a direct return and copies input that must remain observable.
The [text cost report](verification/text-cost.md) measures both ASCII
conversions. Only modules using these operations receive the transform
helpers. Allocation requires the hosted profile.

See [split/join/trim methods](cpp-text-value-methods.md),
[the progress checklist](cpp-source-progress.md) and
[executed verification](koichiro-compiler-verification.md).

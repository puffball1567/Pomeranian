# Function overloads across source modules

An ordinary named overload group can be published as one source name. Importing
it retains its original candidates, including their parameter types and
default arguments.

```ts
// measures.kirsrc
export function measure(value: int64 = 3): int64 { return value + 1; }
export function measure(value: string): int64 { return len(value); }
export { measure as size };
export default measure;
```

```ts
import Measure, * as API from "./measures.kirsrc";
function result(): int64 {
  const textSize: (value: string) => int64 = API.size;
  return Measure() + API.measure(int64(1)) + textSize("hello");
}
```

Direct exports, local lists and default named declarations/references select the
whole supported defining group. Publishing one declaration in a same-named group
publishes its supported candidates; declarations do not have separate source
visibility within that group. Missing or private groups remain inaccessible.
Named/default/namespace imports, local forwarding, named export-from and star
diamonds keep one group identity, without cloning candidates, runtime dispatch
objects or a new KIR operation. Imported concrete type aliases retain their
ordinary canonical shapes.

## Selection, defaults and function references

Calls first check arity, including default arguments. Neither the result
type nor the number of omitted defaults breaks a tie. When the remaining
parameters agree on a type, it supplies context for expressions such as
empty arrays and null callbacks.

### Numeric arguments

Every call, including a call to a single declaration or a group with one
candidate, checks viability and the implicit conversion of each argument
in the same way ([over.match.viable], [over.best.ics]). An arithmetic,
`bool` or unscoped enum argument can initialize any arithmetic or `bool`
parameter. Each supplied argument ranks an exact type match first, a
promotion second and any other standard conversion third ([over.ics.rank]):

- Promotions: `bool` and signed or unsigned 8-bit and 16-bit integers to
  `int` ([conv.prom]), and `float` to `double` ([conv.fpprom]). `int` is
  `int32_t` in every supported [data model](cpp-target-width.md#c-integer-data-models).
- Conversions, all of equal rank: integral ([conv.integral]), floating-point
  ([conv.fpconv]), floating-integral ([conv.fpint]) and boolean ([conv.bool]).

A candidate wins only if it is at least as good for every argument and
better for at least one against each alternative.

```ts
function width(value: int64_t): int64_t { return 64; }
function width(value: int32_t): int64_t { return 32; }
function flag(value: bool): int64_t { return value ? 1 : 0; }

function result(): int64_t {
  const n: int16_t = 7;
  return width(n) + flag(int64_t(2)); // 32 + 1
}
```

`width(uint32_t(7))` is ambiguous because both candidates require an
ordinary conversion. Likewise, `f(int32_t)` and `f(bool)` are ambiguous for
an `int64_t` argument, and `f(float)` and `f(double)` are ambiguous for an
`int32_t` argument. Select a width explicitly in those cases. A conversion
that is valid but narrows does not remove a candidate before ranking, so a
diagnostic never turns an ambiguous C++ call into a call to a different
function. An integer literal argument has its C++ type: `width(7)` passes
an `int` and selects `width(int32_t)`, and `3000000000` is a `long`
(`int64_t` under LP64). See
[integer literal types](cpp-integer-conversion.md#integer-literal-types).

Only the selected call receives conversions. Integral narrowing keeps the
low-order bits of the value, as C++20 specifies. A floating-integral
conversion truncates toward zero; when the truncated value does not fit
the parameter type, or the value is NaN, C++ leaves the behavior undefined
and the generated program traps instead. Use `tryInteger` to test such a
value without trapping. Alias parameters bind storage and still require
their exact type. Function values do not convert between function types.
Methods select the receiver type before ranking explicit arguments.

An array or record literal argument for which the candidates do not agree
on a parameter type is typed on its own, and it must then match a
candidate's parameter type exactly. Implicit conversion sequences for
braced initializer lists ([over.ics.list]) are not ranked yet. When all
candidates agree on the parameter type, the literal is list-initialized
from it as described in
[implicit arithmetic conversions](cpp-integer-conversion.md#implicit-arithmetic-conversions).

Defaults retain defining-module constants/functions and imports. Same-spelled
names in the importing file do not replace them. Only the selected function's
omitted defaults are evaluated, using the existing private adapters. Ordinary
overload recursion, scalar/aggregate parameters and void calls compose.
[Rest candidates](cpp-rest-overloads.md) can also participate, with fixed-slot
and spread-position checks before exact type selection.

A group value needs a complete supported function type, including its result,
to select one candidate. This supports typed callback parameters, locals,
arrays/records of callbacks and existing bound-callable composition. The selected
function pointer does not carry declaration defaults: its indirect call must
supply its full function-type arity. Bare inferred group values reject. A direct callback in an
[array algorithm](cpp-array-callback-overloads.md) can instead use the input
and reduction seed as exact operand context; ambiguous callback arities still
require an explicit annotation.

## Source and native publication

Entry-file overload publication is source-only, like generic source publication.
It does not automatically expose a native C++ overload interface or C ABI name.
Explicit concrete wrappers remain the native boundary:

```ts
import Measure from "./measures.kirsrc";
export function Run(value: int64): int64 { return Measure(value); }
export c function runC(value: int64): int64 { return Measure(value); }
```

A library containing only source overload publications rejects for lack of a
native export. Stdin-only public overloads retain the existing native-wrapper
requirement; source publication needs file/module loading.

## Current limits and verification

Supported groups contain ordinary named, non-generic source functions with
fixed or rest parameter lists. Generic/native groups, independent member-group publication, arrows or constants
mixed with functions, C ABI overload groups and overloaded executable entries reject.
Duplicate canonical parameter signatures reject, including aliases, return-only
differences and default-only differences. Fixed/rest modes distinguish source
signatures even when their lowered Array parameter vectors match. Rest candidates
cannot become function values; fixed candidates retain contextual selection.
User-defined conversions and general C++ overload discovery remain unsupported.
Existing source graph/declaration and value limits apply.

`TestCPPFrontendModuleOverloads` compares complete results with handwritten Go
through direct-export and local-list module graphs, source defaults, namespace
and named imports and star diamonds. It checks all integer widths, floating
payload bits, owning strings, callbacks, full fixed arrays and string-bearing
records, including independent copies. Separate C++/C clients use concrete
wrappers. Accepted/rejected compiler inputs and generated programs are checked
with Koichiro before compilation, ASan/UBSan and Valgrind. See
[executed verification](koichiro-compiler-verification.md) for measured results and
LSan availability. These checks do not establish bare-metal/cross-target execution.

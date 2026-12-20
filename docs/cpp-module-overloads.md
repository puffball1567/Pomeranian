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

For a fixed-parameter overload group, each supplied argument ranks an
exact type match first, a promotion second and an ordinary arithmetic
conversion third. A candidate wins only if it is at least as good for
every argument and better for at least one against each alternative.

```ts
function width(value: int64_t): int64_t { return 64; }
function width(value: int32_t): int64_t { return 32; }

function result(): int64_t {
  const n: int16_t = 7;
  return width(n); // 32
}
```

The supported targets promote `bool` and signed or unsigned 8-bit and
16-bit integers to `int32_t`, and `float` to `double`. For example,
`width(uint32_t(7))` is ambiguous because both candidates require an
ordinary conversion. Select a width explicitly in that case. Standalone
integer literals with no agreed parameter context retain the source
language's `int64_t` default. Use a typed argument when comparing against
a C++ program.

Only the selected call receives conversions. A winning floating-to-integer
conversion requires an explicit checked conversion with `tryInteger`.
Alias parameters still require their exact storage type. Methods select
the receiver type before ranking explicit arguments.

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

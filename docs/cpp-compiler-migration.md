# C++ compiler migration

## Direction

The new sibling language's compiler is being implemented in C++ to support
Clang integration and incremental future self-hosting. Kinmokusei's Go
implementation remains a syntax/behavior reference, and existing Go KIR and
backend code remains available for comparison. KIR is still the intermediate
representation, not the source language.

The independent C++ frontend in `frontend/cpp/` supports TS-style declarations
and [C and C++ scalar names](native-type-names.md). Kinmokusei served as a
syntax reference. Its frontend is not required to compile Pomeranian.

## Naming boundaries

The source language is Pomeranian, and its user-facing
command is `pomec`. KIR names the intermediate representation, not the source
language or the complete compiler. The C++ frontend executable retains the
internal development name `kir-source`. The legacy Go driver at
`tools/kir-source` remains a compatibility entry sharing the implementation of
`tools/pomec`. The canonical CLI also has a checked hosted
[`build` subcommand](native-build.md); the legacy entries retain source generation.

The public source extension is `.pome`. Historical fixtures retain their
original extensions. KIR has its own versioned format.
Directory placement does not select language semantics or target features.

## Current compiler boundaries

The project now includes an independent source-language compiler frontend,
not only an intermediate-representation library. The current pipeline is:

```text
Pomeranian source (TS-like syntax)
  -> C++ frontend: parsing, source type/nominal checks and value rules
  -> KIR: typed, checked intermediate representation
  -> Go implementation of KIR validation and C++ source generation
  -> Clang/GCC: native object code and final linking
```

This is a compiler with a C++ source-generation backend; it delegates native
code generation to the target C++ toolchain. The source frontend, KIR model and
backend are separate layers. Source-only operations are normalized before KIR,
so the backend does not parse class declarations or TS-like syntax. The existing
KIR implementation is not yet ported to C++; implementing the frontend does not
complete compiler migration or self-hosting.

The source language is TS-like in spelling, not a TypeScript/JavaScript
implementation. Its checked owning values and C++ integration have their own
semantics. Kinmokusei remains a reference; the retained Go-to-Nim tools are a
separate legacy path, not a dependency of this frontend-to-C++ pipeline.

Class syntax also supports explicit public member modifiers and
[constructor parameter properties](cpp-value-methods.md#constructor-parameter-properties-and-public-members).
These lower to existing owning value fields and checked initialization; they
do not add native class ABI identity or private/protected access control.

Class/alias-qualified [static getters](cpp-value-methods.md#qualified-static-class-getters)
compute owning values without an instance or static storage. Reached reads run
once; returned callbacks use ordinary indirect-call semantics.
[Static setters](cpp-class-static-setters.md) lower ordered writes to existing
calls/branches. Mutable static storage and native class ABI remain separate
capabilities.

[Instance setter properties](cpp-class-setters.md) update mutable copyable
class bindings through checked receiver replacement. Saved copies and bound
methods retain their former snapshots. Owning-record class storage instead
uses checked mutable-borrow setters and read-only getters. Its ordinary methods
[infer nonconsuming read-only or mutable receiver borrows](cpp-owned-methods.md).
Whole-owner moves remain tracked.

Typed [static readonly class constants](cpp-value-methods.md#qualified-static-class-constants)
reuse module-constant folding. Class/alias qualifiers are resolved independently
of instance layout, allowing a class's constants to determine its own fixed-array
capacities. No runtime static initialization or shared mutable state is added.

[Floating-point values](cpp-source-overview.md#floating-point-values) have a
separate scalar checking/emission path for IEEE float32/float64. Ordinary
arithmetic, comparisons, explicit numeric conversion into floating types and
source calls compose with basic fixed storage and scalar native/C ABI exports.
Module constant folding and target-specific FP/freestanding contracts remain
separate work; the retained Go emitter rejects floating KIR.

[Owned dynamic arrays](cpp-source-overview.md#dynamic-array-values) add hosted
`Array<T>` literals, length, append, independent copies and explicit checked
reads/writes for scalar and string elements. Private storage composes with
functions/callbacks and scalar C/C++ exports; shared slices, public vector ABI
and bounded allocators remain separate work. Safe self-appends reuse ownership
without changing source value semantics.

Hosted [Map values](cpp-source-overview.md#map-values) add `new Map<K,V>()`,
length, membership, checked lookup, copy-producing insert/update and deletion.
Integer/boolean/string keys and scalar/string values compose with private
aggregates and synchronous callbacks. Safe whole-value self-updates reuse their
owned hash table; snapshots remain independent. Iteration, general key/value
shapes, public container ABI transport and bounded allocation remain separate.

## Breadth-first implementation policy

The next implementation phase prioritizes usable connections for pending source
capabilities over extending already partial capabilities. The target is 100%
reach of the unchanged 48-goal checklist, not complete support of every goal.
The [generated implementation queue](cpp-source-progress.md#breadth-first-implementation-order)
records the order and a concrete first usable scope for every currently pending
goal; it is also available as `reachPlanV1` in the JSON report.

Common programming needs come first: floating-point arithmetic, variable-length
arrays, maps, source modules, a small standard-library surface, tuple results,
rest/spread calls and basic generic functions. Resource ownership, safe native
objects and error cleanup follow, then the remaining goals. Dependency work and
correctness/security fixes may precede their scheduled group. Source-module
imports require checked exports even though native library exports already exist.
Catalog names retained from the common plan do not reintroduce Go output or
require adopting Go-specific syntax.

A capability becomes partial only after a useful source program type-checks,
lowers to KIR and executes through generated C++, with executed semantic and
appropriate memory-safety evidence. Unsupported forms must produce controlled
diagnostics; accepting syntax or adding a placeholder is not implementation.
Remaining limitations stay in the catalog. Once all goals have a usable subset,
systematically extend existing scopes toward completion. No denominator is
removed or status upgraded merely to achieve the reach target.

## Optional statement terminators

Complete statements and declarations accept omitted semicolons before a newline,
closing brace or end of file. This applies to local declarations, assignments,
updates, calls, return, break/continue, do/while, module constants, type aliases,
top-level arrows, native declarations and named C++ imports. Record type members
also accept newline separators. Explicit semicolons remain supported.

```ts
type Integer = int64
function add(value: Integer): Integer {
  const next = value + 1
  return next
}
```

The lexer preserves newline trivia, including CRLF and block comments, without
inserting separator tokens. Parsers recognize terminators only after complete
syntax: calls, operators, types and parameter lists may span lines. Consequently
`return value` followed on the next line by `+ 1` remains one return expression.
A newline immediately after `return`, `break` or `continue` instead ends that
statement; it cannot consume a value or label from the next line. Newlines inside
template text do not count as statement boundaries.

Same-line adjacent statements still need a semicolon. Three-clause for headers
and declaration/action initializers in if/switch retain mandatory explicit
separators. Commas in parameter lists, literals and destructuring patterns are
unchanged. This follows Kinmokusei's optional-terminator model for the supported
source subset, not JavaScript's complete automatic-semicolon-insertion grammar.

The source driver provides a [scalar freestanding profile](cpp-freestanding-source.md)
for allocation-free core functions and target object audits.

[C linkage contracts](cpp-c-linkage.md) allow separately compiled C functions
to coexist with native C++ imports without C++ exception specifiers in C headers.
[Output-result contracts](cpp-foreign-out-results.md) adapt trailing C/C++ output
pointers and pointer/capacity pairs to initialized scalar/fixed-array return values.
[Status-and-output contracts](cpp-foreign-out-status.md) return an exact native
integer status alongside the initialized output, without assuming success rules.
[Multiple scalar outputs](cpp-foreign-out-fields.md) extend this to ordinary
records, with an explicit catalog mapping from fields to trailing native pointers.
[Per-field output modes](cpp-foreign-output-passing.md) also support mixed fixed
buffers and C++ mutable scalar references with independent capacity arguments.
[Native argument placement](cpp-foreign-argument-order.md) permutes expanded
inputs and outputs while preserving source evaluation order and exact native types.
[Borrowed pointer-copy results](cpp-foreign-pointer-result.md) add C/C++ flat
integer-pointer returns with fixed extents, independent copies and null guards.
[Scalar and optional pointer modes](cpp-foreign-optional-pointer.md) extend this
to one integer or `{present; value}` results with an explicit absence policy.
[Read-only pointer inputs](cpp-foreign-pointer-input.md) complement these results
with scalar, optional-scalar and uncounted fixed-array arguments; native pointers
can refer to input snapshots through the immediate result copy.
Optional fixed-array inputs also preserve the distinction between absence and
a present empty array, with an optional native element count.
[Copy-in/copy-out native adapters](cpp-foreign-inout.md) return updates to a
scalar or fixed array from C/C++ mutable-pointer APIs without exposing a
source pointer or requiring caller-managed storage.

Backtick-delimited [typed template strings](cpp-template-strings.md) support
string, integer and boolean interpolation through existing hosted KIR operations.

## Module constants

[Byte conversions](cpp-byte-constants.md) support constant string/array and
explicit-endian integer conversion, including pure array-builder bounds.

Module-level `const` declarations can define fixed-width integer, boolean, byte-string or comparable fixed-array/record
constant expressions. They are visible from functions regardless of declaration order;
ordinary local bindings can shadow them:

```ts
function adjust(value: int64): int64 { return value + OFFSET; }
const OFFSET: int64 = BASE * 2 - 1;
const BASE: int64 = -3;
```

The frontend resolves dependencies, checks types and computes each value before
KIR emission. References retain their declared type; changing integer width
requires an explicit conversion. Constants also work in default
parameters and internal functions of a native C++ library. This creates no
global storage, runtime initialization or function call. The colon
distinguishes this syntax from a top-level `const name = (...) => ...`
function. Initializers support scalar literals, other module constants,
integer conversions, unary operators, arithmetic, bit operations, comparisons,
boolean operators and conditional expressions. Arithmetic wraps at the declared
operand width, as in ordinary source expressions; a literal outside its
contextual type's range is still rejected. Signed division truncates toward
zero, including the existing minimum-value divided by minus-one wrap rule.
Large shifts use the same zero/sign-extension rules as runtime shifts.

Conditional branches and `&&`/`||` are evaluated lazily. All branches must
still type-check and refer only to supported constant expressions. Executed
zero division/remainder and negative shift counts are compile-time errors.
Cycles and unknown dependencies are rejected even in unused declarations or
unselected branches. Dependency traversal is iterative, and each value is
folded before substitution to avoid expanding shared expression trees.
User-defined function calls, target layout queries, callable constants, mutable
globals and runtime cross-module initialization remain unsupported here.
[Typed source exports and named constant imports](cpp-module-constants.md)
resolve compile-time values across source files without native public storage.

Typed [byte-string constants](cpp-string-constants.md) also support concatenation,
templates, length/index/slice, search, literal replacement and integer formatting.
Every evaluated string, including intermediate results, is bounded to 65536
bytes. Runtime uses materialize ordinary owning strings; folded scalar-only
uses can remain freestanding without a string runtime.

[Array and record constants](cpp-aggregate-constants.md) support nested literals,
spread, projection, equality, direct array builders/search/sort and value copies.
Their declared array extents accept pure typed constant expressions,
including through aliases. A joint type/value resolver supports alternating
dependencies. Expansion has separate value-node and aggregate string-byte limits.

[Checked result constants](cpp-result-constants.md) include `checkedAdd`,
`checkedSub`, `checkedMul` and `parseInteger<T>`. Their record fields compose
with forward references, scalar projections, array extents and freestanding
configuration values without introducing runtime global initialization.

Fixed-array `repeat`/`slice` bounds and `flat` depth also accept named constants
and [pure typed constant expressions](cpp-constant-bounds.md). Runtime dependencies
are rejected before folding; ordinary value/source arguments remain evaluated
exactly once, even when the resulting array is empty.

### Integer builtins in constants

The following existing integer operations also work in module constant
initializers, with the same operand types and result widths as at runtime:

- `min`, `max` (including multiple arguments);
- `popcount`, `countLeadingZeros`, `countTrailingZeros`, `countLeadingOnes`, `countTrailingOnes`
- `bitWidth`, `bitFloor`, `bitCeil`, `hasSingleBit`;
- `rotateLeft`, `rotateRight`, `reverseBits`, `reverseBytes`;
- `saturatingAdd`, `saturatingSub`, `saturatingMul`.

```ts
const CAPACITY: uint16 = bitCeil(REQUESTED);
const REQUESTED: uint16 = 33;
const MASK: uint8 = reverseBits(uint8(3));
const LIMIT: int8 = saturatingAdd(int8(120), int8(20));
type Buffer = [CAPACITY]uint8;
```

Here `CAPACITY`, `MASK` and `LIMIT` become 64, 192 and 127 respectively.
The frontend folds these operations before emitting KIR. They can therefore
feed array lengths, default arguments and named-constant `staticAssert`
conditions without adding runtime calls. Signed and unsigned rotation counts
are normalized to the operand width, including minimum signed counts.
Saturation clamps at the operand type's minimum/maximum rather than wrapping.
`bitCeil` is a compile-time error when its result cannot fit its operand type.

Builtin arguments are evaluated eagerly; an unused argument of `min` or a
zero multiplicand does not suppress an invalid evaluated operation. Enclosing
`?:`, `&&` and `||` retain lazy evaluation, but all branches must type-check.
A user function that shadows a builtin name is not executed by constant
evaluation. General compile-time function execution is not supported.

### Named fixed-array lengths

An integer module constant or pure typed expression can supply the length in ordinary fixed-array types,
including aliases, record fields, callback signatures and function parameters
or results. It can also supply the length in `stringToBytes<LENGTH>(value)`:

```ts
type Buffer = [LENGTH]uint8;
const LENGTH: uint16 = BASE + 1;
const BASE: uint16 = 2;

function copy(bytes: [LENGTH]uint8): Buffer { return bytes; }
```

[Type aliases and constants](cpp-module-resolution.md) resolve jointly in
dependency order, including module constants whose declared type has named
extents. Cycles through types and values are rejected. Declaration order does
not matter. The resulting KIR and C++
contain concrete fixed lengths, including native library headers; no runtime
length calculation or allocation is added.

Lengths must evaluate to integers in 0..4096. Existing rank and aggregate
storage-unit limits still apply. Inline expressions such as `[BASE + 1]uint8`
use the same parser, checker and constant evaluator as value expressions.
For `stringToBytes`, parenthesize nested generic operations or `>` comparisons
inside the length argument. Boolean, negative and oversized values are rejected. Length
names always refer to module constants, not parameters or local bindings:
shadowing a constant in a value expression does not change a type's shape.
`stringToBytes` still checks the actual string length at runtime.

With the freestanding array limits enabled, nested element assignments and
compound updates such as `grid[row][column] += delta` are also available.
Every index expression is checked against the profile, and generated C++ keeps
the ordinary bounds checks at each array dimension.

## Explicit pointer-width integers

`isize`, `usize` and `uintptr` are available with an explicit 32/64-bit pointer
profile. They resolve to fixed-width integer types, compose with existing value
features and carry a KIR target contract checked in generated C++ and library
headers. No host inference or pointer operations are introduced. See the
[target-width profile](cpp-target-width.md) for commands and verification limits.

## Fixed-width bit counts

For exact-width population counts and leading/trailing zero or one counts, see
[bit-count builtins](cpp-bit-count.md). These lower to C++20 standard bit
operations and do not imply general native-intrinsic coverage.

## Scoped conditional initialization

`if` and `switch` accept a `let` or `const` declaration list before the condition
or subject, separated by a semicolon:

```ts
if (const {x, y} = point; x < y) {
    return x;
} else {
    return y;
}
switch (let mode = selectedMode(); mode) {
    case 0: return 10;
    default: return 20;
}
```

The initializer runs once, before evaluating the condition/subject, even if no
branch is taken. Bindings are visible in the condition, case labels, branch bodies
and subsequent else-if/else alternatives, but not after the complete statement.
An else-if initializer runs only if that alternative is reached. Existing nested
block shadowing rules apply; unlike a direct C++ init-statement translation,
source branch blocks retain their ordinary nested lexical scopes.

Scalar, aggregate, callable and destructured declarations use the existing type,
const and initialization-order checks. Conditions accept booleans and concrete numeric
values. Switch subjects retain their own type rules. Lowering wraps declarations and the conditional
in a lexical block; break/continue/return behavior is unchanged. There is no new
runtime allocation mechanism. Assignment, update, call and destructuring action
lists are also supported; see [conditional actions](cpp-condition-actions.md).

### Condition declarations

`if`, `switch`, `while` and `for` also accept a single initialized `let` or `const`
binding as the condition or subject. `if` and `switch` can combine it with an
initializer. `while` creates a new binding for each test, including the final
false test. Its body can read or update the current binding, subject to `const`,
and `continue` runs the next initializer. The binding leaves scope when the
iteration or enclosing selection ends.

```ts
if (const threshold = 10; const available = count - threshold) {
    print(available);
}
switch (const mode = selectedMode()) {
    case 0: return 10;
    default: return 20;
}
for (let remaining = 10; const item = next(remaining); remaining -= item) {
    if (item == 1) { continue; }
    print(item);
}
```

For `if`, `while` and `for` condition declarations, booleans are tested directly and
integers and floating-point values compare unequal to zero. Both floating-point
zeros are false and NaNs are true. The same rule applies to ordinary expressions
in `if`, `else if`, `while`, `do…while` and three-clause `for` statements.
Each test evaluates its expression once. For example, `if (count)` tests
`count != 0`, and `while (remaining)` repeats until the value compares equal
to zero. Logical operands, ternary tests and boolean assignments still
require booleans. Strings, objects and handles have no implicit truth value.
See [numeric condition verification](verification/control-values.md). Switch decision bindings use the existing subject type rules.
The `for` update can read the condition binding and modify a `let` binding.
Normal completion of the loop body and `continue` targeting that loop run the
update after leaving the body scope. A failed condition, `break` targeting the
loop or `return` skips the update. Each new test initializes a fresh binding.
See [selection and while verification](verification/decision-conditions.md)
and [for verification](verification/for-decision.md).

## Native C++ library output

The frontend accepts `--library` to produce library KIR without an executable
`result` entry. The [source generation command](cpp-source-driver.md) can drive this
frontend and emit the corresponding C++ implementation or header directly.
Mark the public API with `export function` or `export const` for
top-level arrows:

```ts
function increment(x: int64): int64 { return x + 1; }
export function add(x: int64, y: int64): int64 { return increment(x) + y; }
export const positive = (x: int64): boolean => x > 0;
```

Pass the decoded module to `kir.EmitLibrary(module, kir.BackendCPP, "sample")` to
obtain a C++ translation unit and self-contained public header. The header exposes
only selected functions in the requested namespace. Compile the implementation
and consumer separately, then link them using compatible C++ toolchains. These
ordinary exports use native C++ linkage and `noexcept`. Selected `export c`
declarations additionally publish a global C ABI; see
[selected C ABI exports](cpp-source-cabi.md). The frontend command
still emits KIR; it does not itself package or link a library.

Public native signatures accept fixed-width integer/boolean and owning string
values and their fixed arrays, plus void results; see
[native array APIs](cpp-library-arrays.md) and
[owning string APIs](cpp-library-strings.md).
Public C ABI signatures support fixed-width scalars and nested by-value
records with scalar fields. See the [C layout contract](cpp-source-cabi.md#pass-records-by-value).
At least one explicit export is required; executable mode rejects export syntax.
The current KIR public-name portability checks apply, including rejection of
keywords, leading underscores and capitalization collisions. Defaults remain
internal call conveniences; generated C++ public declarations require all arguments.

## Structural value records

The independent C++ frontend accepts transparent module-level record aliases,
including forward dependencies, and constructs values with named fields:

```ts
type Point = { x: int64; y: int64; };
function move(point: Point): Point {
  return { x: point.x + 1, y: point.y + 2 };
}
function result(): int64 {
  const point: Point = { y: 4, x: 3 };
  let copy = point;
  copy = move(copy);
  return point.x + copy.x;
}
```

Records have structural value semantics: identical named field types share a
representation, independently of declaration order. Construction evaluates fields
in source order. Copies and whole-value replacement do not mutate earlier values.
Literals may infer their shape; declared contexts check exact fields and provide
integer widths and nullable callback signatures. Missing, extra, duplicate and
mistyped fields are rejected.

Fields can contain integers, booleans, fixed arrays, nested records and native
function pointers. Field reads compose with indexing and calls; callback fields
also support discarded optional invocation. Records work as function parameters,
results, conditional branches, fixed-array elements and immutable local captures.
No heap allocation, reference counting or manual release is introduced for these
value records. Large copies remain an optimization concern, not an implicit
reference-sharing policy.

Each record is limited to 64 fields and a 65,536-byte canonical type encoding.
Combined record/array shapes are bounded by 4,096 scalar storage units, treating
empty records and zero array extents as at least one unit. These are compiler
resource guards, not target-specific byte budgets or execution-time guarantees.
Recursive aliases are rejected. Record types can be written inline in parameters,
results, local annotations, array elements and callback signatures. Fields accept
comma or semicolon separators. Literals support shorthand `{x, y}` for
`{x: x, y: y}`, including mixtures with explicit fields.

Records and fixed arrays containing records support `==`/`!=` and their strict
spellings when all leaves are integers or booleans. Comparison requires identical
structural types and compares values, not identity. Both operand constructions
are evaluated even if an early field differs. Callback-containing values,
including zero-length arrays of callback records, are not comparable yet.
Nominal [source value classes](cpp-value-methods.md#nominal-source-value-classes)
now add generated/checked explicit construction and read-only methods on this storage foundation.
Explicit constructor and same-class method overloads share the exact-type/arity
resolver, selected parameter defaults and typed bound-method references.
Complete constructor decision trees support conditional first initialization
and ordered local calculations without exposing incomplete objects. Non-fallthrough
if arms, lexical blocks and switch cases can instead first-initialize local fields
and return the complete constructor result. Initialization state is path-local,
and only the selected path executes; a completing path skips the remaining body.
Mixed completing/continuing if arms are normalized into one reached guard and a
scoped continuation. The continuing arm can use existing fresh-field groups,
while its locals stay isolated from the following constructor statements.
General conditional first initialization, shared/reference fields, user destructors, inheritance and native
foreign class ABI layouts remain unsupported.

```ts
function make(x: int64, y: int64): { x: int64; y: int64 } {
  return { x, y };
}
function same(a: { x: int64; y: int64 }, b: Point): boolean {
  return a == b;
}
```

### Destructured function parameters

Named functions, top-level arrows and local arrows accept typed nested array or
record parameter patterns:

```ts
function sum({x, y}: {x: int64; y: int64}): int64 { return x + y; }
const first = ([value]: [2]int64): int64 => value;
```

Each parameter retains its complete aggregate type in the callable signature.
The compiler introduces a private parameter and expands bindings at function
entry, before the user body. Calls, recursion, returned/referenced capture-free
functions and callback signature matching use ordinary aggregate arguments.
Bindings are mutable value copies like ordinary parameters; updating an extracted
array/record does not update the caller. Empty patterns still require compatible
types and do not suppress argument evaluation. Duplicate names across patterns,
ordinary parameters or direct body declarations are rejected.

Named functions and top-level arrows may provide a default for the entire
aggregate parameter. Existing required/default ordering applies. Defaults cannot
refer to names introduced inside parameter patterns; those names become available
only on entry to the function body. [Local arrows](cpp-local-defaults.md) also
support whole-parameter defaults, including initialized const captures under
the nonescaping rules. Per-field defaults remain unsupported.
See [array rest](cpp-array-rest.md) and [record rest](cpp-record-rest.md)
for remainder bindings. Capturing a mutable extracted parameter remains
subject to the existing capture restriction; an explicit const snapshot is needed.

### Destructuring in fixed-array iteration

Normal fixed-array iteration accepts array or record patterns, recursively:

```ts
for (const [first, second] of rows) { /* values from each row */ }
for (let [index, { position: { x }, samples: [first] }] of points.entries()) {
  x += index;
}
```

Plain iteration destructures each element. The `.entries()` form requires exactly
two outer positions: an index identifier and a value binding/pattern, not an
outer hole. Empty array/record value patterns are allowed. Nested patterns and holes are allowed
inside that value pattern. Outer holes, extra positions and destructuring the
index are rejected. Both forms evaluate and snapshot the array once before the
loop. Extracted values follow the declared `let`/`const` rules, and modification
of the original array does not change the snapshot. Empty arrays still require
valid element shapes and bindings. Source initialization remains eager even when
the pattern binds no names or the first iteration immediately exits.

### Record destructuring declarations

`let` and `const` declarations can extract selected fields with shorthand or
renamed bindings. Patterns can be typed, appear in declaration lists and for-loop
initializers, and extract arrays, nested records or callback values:

```ts
const point = { x: 3, y: 4 };
let { x, y: height } = point;
const { value }: { value: uint8 } = { value: 7 };
```

The complete RHS is evaluated once into a value snapshot before bindings are
initialized. Unselected fields still evaluate; an empty pattern still requires
a record and evaluates its RHS. Extracted aggregates are independent value
copies. Repeated field reads with different binding names are allowed; duplicate
bindings, missing fields and reads of uninitialized bindings are rejected.
`const` bindings retain deep read-only protection. Array and record patterns may
nest within each other, including holes and renamed fields:

```ts
const { point: { x }, samples: [first, , third] } = measurement;
```

Each nested shape is checked, including empty patterns. The outer RHS snapshot
protects all extractions from earlier reassignment targets. Patterns are limited
to depth 32, 64 fields per record, 4,096 positions per array and 8,192 expanded
statements. These are compiler resource guards, not target stack budgets.
Defaults inside patterns remain unsupported. Reassignment patterns accept
initialized mutable variable-rooted field and indexed targets, including mixed
paths and static bracket keys. Declarations, parameter bindings and iteration
bindings still introduce simple names at their leaves.

Existing local variables can be reassigned with a parenthesized pattern:
`({x, y: height} = point)`. The RHS snapshot precedes all writes; repeated targets
are written left to right, and const or incompatible targets are rejected.
Reassignment works as a statement or for-loop action, not a value expression.

```ts
let point = { x: 0, y: 0 };
let rows = [[0, 0], [0, 0]];
let index = 0;
[index, rows[index][1], point.x] = [1, 7, 9];
({ x: point["y"], values: [rows[0][0], rows[0][1]] } =
  { x: 5, values: [3, 4] });
```

The complete right-hand value is evaluated before any target selector or write.
Targets are then evaluated and assigned left to right: the example writes row
one after updating `index`. Repeated targets keep the final write. Each selector
is evaluated once, and the immutable source snapshot is unaffected by earlier
assignments. Rest targets can also select fields/elements with the exact derived
fixed-array or structural-record type. Const roots, unknown fields, incompatible
types and constant out-of-range indices are rejected; dynamic indices retain
ordinary checked KIR writes. Paths are capped at 32 selectors. Calls, optional
chains, arbitrary temporary roots and dereference targets are not assignable.

Fixed record arrays accept `for (const {x, y: height} of points)` and the `let`
variant, including nested record/array field patterns. The source array is
evaluated once and copied before iteration. Each
iteration binds fields in the body's lexical scope; `let` values can change
without modifying the source, while `const` retains read-only protection.
Break, continue and return use existing range-loop control flow. Empty patterns
still check the element type and evaluate the source; missing fields and duplicate
bindings are rejected even in empty arrays.

### Field and mixed-path updates

Initialized mutable bindings support field assignment and mixed record/array
paths, including `box.rows[index].x += delta`, `++box.rows[index].x`, and
replacement of complete subrecords, arrays or callback fields. All eight fixed
integer widths support arithmetic, remainder, bitwise and shift compound updates
and prefix/postfix increment/decrement as statements (including for-loop posts).
Selectors and RHS expressions are emitted once in source order through KIR's
checked value-path write operations. Bounds and arithmetic failure behavior is
the same as existing array updates. Updating a copy or a by-value parameter does
not mutate its source. This path does not allocate or copy intermediate records
to access a field.

`const` remains deeply read-only in this source profile, unlike JavaScript's
binding-only const: field writes through const bindings or immutable captures
are rejected. Undefined/uninitialized roots, unknown fields, incorrect index
types, statically out-of-bounds indices and incompatible RHS values are rejected.
Paths are bounded to 32 selectors. Temporary/call-returned roots, dereferences,
assignment expressions remain unsupported.

Boolean fields and indexed boolean leaves support `&&=` and `||=`; nullable
function-pointer fields support `??=`. These are source-language conveniences,
not C++ spellings. Each nonliteral selector is captured once in source order,
then a checked read decides whether to execute the RHS and write. A skipped RHS
cannot call a function or trigger a runtime arithmetic trap, but both branches
must still type-check. Even skipped writes reject const/uninitialized targets,
unknown fields and incompatible RHS types. Null-coalescing is limited to the
currently supported nullable callable values, not general nullable objects.
Lowering is isolated in `frontend/cpp/value_logical_lower.cpp` and uses ordinary
KIR blocks, conditionals and checked value writes; it introduces no heap closure
or additional memory-management mechanism.

## Integer extrema

`min` and `max` are ordinary call spellings resolved to the existing KIR
`minmax` operation when no source function with that name is declared. A local
binding shadows the name and is not callable. Source functions retain their
own signatures; an arity mismatch does not fall back to a builtin.

```ts
function clamp(value: int16): int16 {
  return min(max(value, -100), 100);
}
```

Each call accepts one or more same-width, same-signedness integer operands.
Direct literals adopt the typed operands' type and are range checked, regardless
of argument position. Literal-only calls use an enclosing expected integer type,
or `int64` when none exists. Nested nonliteral expressions are independently
checked; this is not general bidirectional inference from sibling arguments.
Explicit integer conversions resolve mixed-width expressions. Booleans, floats,
strings and collection expansion are not supported by these builtins.

Operands are eagerly evaluated once in source order through the existing KIR
sequencing machinery; conditional branches retain lazy evaluation. Calls may
also be used as statements to evaluate and discard the result. Type resolution
is isolated in `frontend/cpp/minmax.cpp`; no runtime allocation or ownership
policy change is introduced.

## Executable slice

- One-dimensional fixed scalar arrays: `T[N]` types, literals, checked reads
  and writes, `len`, value copies, parameters and results.
- Optional trailing commas in nonempty parameter, call and integer-conversion
  lists; missing arguments, repeated commas and general comma expressions remain
  rejected.
- Module-level scalar/fixed-array `type` aliases, forward references and alias chains.
- Top-level typed `const` arrow function declarations with expression or block
  bodies, including default parameters and mixed arrow/function calls.
- Trailing default parameters, including references to earlier parameters and
  calls in default expressions; omitted defaults are evaluated left to right.
- Strict scalar equality `===`/`!==` and short-circuit boolean assignment
  `&&=`/`||=`, including for-loop initializer/update actions.
- Integer `min(...)` and `max(...)`, with one or more arguments, all eight
  fixed widths, nested calls and statement-position result discard.
- ASCII names, decimal/hexadecimal/binary/explicit-octal integer literals,
  numeric separators, whitespace, line/block comments.
- Signed/unsigned 8/16/32/64-bit integer and `boolean` function signatures,
  mixed typed parameters, forward calls
  and nested calls.
- `void` helper functions, empty bodies, implicit fallthrough and explicit
  `return;`. Direct call statements accept void, integer or boolean results;
  scalar results are evaluated and discarded. Calls can also appear in `for`
  initializer/update clauses. Self-recursive and mutually recursive functions
  use the same predeclared signature checks as forward calls.
- Parentheses, unary plus/minus/complement, integer `+`, `-`, `*`, `/`, `%`,
  `&`, `|`, `^`, `<<`, `>>`, with TS/C++ operator precedence.
- Duplicate declarations, unknown names, arity and entry-signature validation.
- Initialized `let`/`const` locals (all eight integer types and `boolean`), with explicit or
  inferred types; assignments, lexical blocks, `if`/`else if`/`else`, nested
  branches and early returns.
  Comma-separated declaration lists initialize bindings from left to right.
- Boolean literals, negation, short-circuit conjunction/disjunction, equality
  and ordered integer comparisons, with checked operand/result types.
- Conditional value expressions `condition ? consequent : alternative` for
  matching scalar or fixed-array branches, including nested expressions and calls.
- Scalar `switch` with ordered case expressions, default, implicit fallthrough,
  grouped labels and correctly scoped break/continue targets.
- Scalar `while` loops, nested loops, `break`, `continue`, and returns from
  inside a loop. Loop conditions accept booleans or concrete numeric values.
  Unlabeled jumps target the nearest
  enclosing loop. A loop alone does not satisfy the function's return
  requirement, since its body may execute zero times.
- Three-clause `for` loops with optional initializer, condition and update.
  Initializers accept a declaration list or a comma-separated list of assignments,
  updates and calls; updates accept a list of assignments, updates and calls.
  Statement-position prefix/postfix `++`/`--` and scalar `+=`, `-=`, `*=`,
  `/=`, `%=`, `&=`, `|=`, `^=`, `<<=`, `>>=`
  are supported, including in update clauses. Updates do not produce values.
- `do { ... } while (condition);` loops execute the body at least once.
  Continue tests the condition, while break/return skip it. Conditions must
  be boolean, and nested loops preserve nearest-loop jump targets.
- Const-assignment rejection, scoped name visibility and all-path return checks.
  Nested and sibling blocks can shadow variables (including parameter names)
  with distinct internal identities. Same-scope duplicates and accesses before
  initialization are rejected; declarations shadow outer names throughout their
  block, including in their own initializers.
- Validated source lowers to version-1 KIR JSON on stdout. Errors produce no
  partial artifact. Function symbols use ordinals rather than source names.

The temporary stdin CLI selects `result` as its zero-argument entry. It emits
IR, not C++ itself. The current integration test decodes that IR with the
existing Go KIR validator and invokes the existing C++ emitter. KIR validation
and backend emission have **not** been ported to C++ yet.

Unsupported source is rejected. This profile does not yet include floating-point
types, source-module imports, user-defined templates or general resource-owner
source values. The canonical
`-9223372036854775808` spelling is supported; a standalone positive magnitude
outside int64 remains rejected without unsigned type context or an explicit
integer conversion. Parsing has explicit resource limits;
these are implementation limits rather than the final language specification.

## Structure and verification

`syntax.hpp` defines owned value AST nodes. `lexer.cpp`, `parser.cpp`,
`check.cpp` and `lower.cpp` separate tokenization, syntax, semantic checks and
serialization. `control_flow.cpp` distinguishes escaping returns/continues from
switch-local breaks and follows fallthrough paths. `integer_literals.cpp` validates radix/separator spellings and
normalizes decimal KIR values. `scalar_types.cpp` centralizes type spellings and literal range
checks. `operators.cpp` centralizes binary precedence and integer/update
operator classification; `for_lower.cpp` and `do_lower.cpp` handle loop desugaring.
`minmax.cpp` resolves integer extrema types; `default_parameters.cpp` builds
arity adapters without extending backend call semantics.
`type_aliases.cpp` resolves module-level scalar/fixed-array aliases before body parsing.
`main.cpp` owns input/output. Standard RAII containers own the
compiler's memory; no explicit allocation or deallocation API is used.

Build with CMake, or run the integrated checks from the repository root:

```sh
KIR_KOICHIRO=<path-to-koichiro-executable> go test -buildvcs=false ./internal/cppfrontendtest -count=1 -v
```

The suite builds the C++ frontend, checks emitted KIR and generated native
programs, rejects malformed/unsupported inputs, and exercises the frontend
under ASan/UBSan and Valgrind. Test artifacts use automatically cleaned temporary
directories. ASan leak detection is disabled; Valgrind is a separate leak check.
The standalone LSan test requires a positive control that detects an intentional
32-byte leak. A ptrace restriction produces a skip, not leak-free evidence.

Koichiro markers are enabled on each implementation translation unit. A clean
diagnostic list is not sufficient evidence when coverage reports zero relevant
functions; full safety coverage must not be claimed from that result.

### Recorded initial results

The focused suite passed: five source-to-KIR-to-native result cases and twelve
invalid-input cases, plus frontend ASan/UBSan and Valgrind checks. Expected
results are explicit fixtures, not yet a comprehensive independent-frontend
differential corpus. Valgrind initially could not read the compiler's default
debug information; the verification build uses DWARF 4 and the rerun passed.
This run did not execute the full repository regression or standalone LSan.

Koichiro was run over all five implementation translation units with C++20 flags,
both using the available binary and a freshly built local source version.
Both reported no findings and `memoryFunctions: 0`, `verified: 0`,
`coveragePct: 0`. No unsafe suppressions were reported. This result does not
establish memory-safety coverage of the compiler's STL-backed value AST.

These counters are retained as historical tool output, not evidence of a
koichiro defect. Current development accepts correctly configured, error-free
koichiro runs; only confirmed false positives are reported upstream. See the
[static-check acceptance policy](koichiro-compiler-verification.md).

## Control-flow slice verification

The full `internal/cppfrontendtest` suite passed after extending the frontend
with locals, assignments and branches. `TestCPPFrontendControlDifferential`
compares 205 inputs (including signed integer extremes) against an independent
handwritten Go function. Generated C++ matched at O0 and O2, both instrumented
with UBSan. This exercises all six comparisons, boolean logic, branch-local
declarations, assignments and early returns. The five earlier native-result
cases remain passing. There are now 27 invalid-input cases, including type
mismatches, const writes, out-of-scope names, missing returns, unreachable
statements, unsupported increment/decrement and excessive nesting.

Frontend ASan/UBSan exercised valid scalar/control-flow inputs and parse-error
paths; Valgrind checked the control-flow compilation workload. Both passed.
Standalone LSan was initially skipped because its positive control encountered
a ptrace restriction; that skip is not a leak-free result. The focused suite
took 43.648 seconds, excluding the initial Go cache build. A full repository
regression was not run.

The separate unrestricted `TestCPPFrontendLSan` rerun passed in 7.275 seconds.
Its positive control detected the intentional 32-byte leak (exit code 23), then
the instrumented frontend completed the control-flow input and const-assignment
error path without leak reports. Temporary binaries and private build caches
were removed after both runs.

A fresh koichiro source build again reported no findings and zero memory-function
coverage for the implementation units. Counters are recorded as reported by
the checker; they do not suspend development under the acceptance policy.

## Subsequent migration verification

### Boolean signatures and lexical identity

Boolean results, boolean/integer parameter mixtures and typed call checking are
connected through source checking, KIR and native emission. Parameters and
locals receive deterministic internal identities, so different lexical bindings
with the same source name cannot alias during lowering. Nested blocks may use
a different type or mutability for a shadowing declaration. Duplicate names in
one scope, parameter redeclaration in the function body and accesses in the
temporal dead zone are rejected. This includes a shadowing declaration's own
initializer; it does not implicitly read the outer variable.

The complete C++ frontend test package passed in 64.290 seconds, excluding
checker/cache builds. There are 12 native-result fixtures and 39 invalid-source
fixtures. The new mixed-signature/scope differential workload has 406 inputs;
together with the existing 205-input workload, 611 inputs match independent
handwritten Go at O0 and O2 with UBSan. The new workload checks boolean parameter
mutation, caller value preservation, cross-type shadowing and sibling scopes.

Koichiro was built from the local source and run with the implementation units and
C++20 flags; the check and double-free positive control passed, satisfying the
static-check gate. Frontend ASan/UBSan and Valgrind also passed with the expanded
workload. LSan was initially skipped due to a ptrace restriction on its positive
control; that skip is not a leak-free result. No whole-repository regression was
run. KIR validation and C++ emission remain in the retained Go implementation.

The separate unrestricted LSan rerun passed in 11.288 seconds, including the
intentional 32-byte leak positive control, both control-flow source workloads
and the const-assignment rejection path. No frontend leak was reported. Owned
temporary artifacts and private compiler caches were removed after testing.

### While-loop slice verification

`while`, `break` and `continue` now lower through the independent C++ frontend
to validated KIR and native C++. A control transfer terminates its current
block path; an enclosing loop consumes its own break/continue transfers without
terminating the surrounding function. Conditions are re-evaluated on each
iteration, including when expressed as a boolean function call. Non-boolean
conditions are rejected. [Loop labels](cpp-labeled-loops.md) additionally allow
checked break/continue transfers to enclosing for/while/do/range loops.

`TestCPPFrontendLoopDifferential` compares 203 inputs with independent
handwritten Go at O0/O2, both with UBSan. It covers zero-trip loops, nested
loops, nearest-loop jumps, per-iteration declarations, return from inside a
loop and signed integer extremes. Generated loop programs are run with a
timeout so a faulty loop cannot hang verification indefinitely.

The complete C++ frontend test package passed in 102.045 seconds excluding
checker/cache builds: 814 differential inputs across three workloads, 12
native-result fixtures and 50 rejection fixtures. The new rejection cases
cover out-of-loop jumps, unreachable statements after jumps, body-local names
escaping a loop, invalid conditions and missing returns after possibly empty
loops. Koichiro passed on all implementation units with the intended C++20 flags.
Frontend ASan/UBSan and Valgrind passed with the loop workload. LSan was initially
skipped because its positive control encountered a ptrace restriction; this is
not counted as a successful leak check. No whole-repository regression was run.

The separate unrestricted LSan run passed in 10.420 seconds. The positive
control detected its deliberate 32-byte leak; the instrumented frontend then
processed all three differential source workloads and the const-assignment
error path without leak reports. Temporary artifacts and private build caches
were removed on completion. KIR validation and C++ emission still use the
retained Go backend during this frontend migration.

### For-loop slice verification

Ordinary three-clause loops retain a `for` operation in KIR. An enclosing
lexical block holds the initializer, which runs once. The loop carries its
`condition`, ordered `post` actions and `body` separately. The C++ backend
emits a native `for` header with the original condition and updates. Simple
assignments use the same arithmetic and conversion rules as standalone
statements. Updates that need temporary storage, such as indexed writes, use
a scoped immediately invoked lambda. Array and string iteration can use the
same loop operation after their source snapshot and cursor are initialized.

Both normal completion and a `continue` targeting the loop leave the body
scope before the updates. A `break`, `return` or escaping exception skips
them. Ownership and active union members follow these same paths. A loop
with a variable declaration in the condition still uses the separate
decision lowering to keep that variable alive through the update.

`TestCPPFrontendNativeForShape` checks the generated KIR and C++ for a
fixed-trip bit count. `TestCPPFrontendNativeForDifferential` compares
ordered updates, labeled jumps, shadowed names, indexed writes and early
exits with [handwritten C++](../internal/cppfrontendtest/testdata/native_for/reference.cpp).
See the [native loop verification and timing sample](verification/native-for.md).

`TestCPPFrontendForDifferential` compares 203 inputs with handwritten Go at
O0/O2 with UBSan, covering nested loops, continue, break, early return, repeated
updates and signed extremes. Native-result fixtures additionally test body
shadowing, a break skipping the update, zero-trip loops, omitted clauses and
postfix/compound assignment statements. Unsupported update declarations,
const writes, out-of-scope initializer variables and invalid types are rejected.

The complete C++ frontend test package passed in 115.577 seconds excluding
checker/cache builds: 1,017 differential inputs across four workloads, 16
native-result fixtures and 61 rejection fixtures. Koichiro checked all six
implementation translation units and passed, including its double-free positive
control. Frontend ASan/UBSan and Valgrind passed with the for-loop workload.
Standalone LSan was initially skipped because of a ptrace restriction; that
skip is not counted as leak-free evidence. No whole-repository regression or
performance benchmark was run. KIR validation and C++ emission remain in Go.

The separate unrestricted LSan rerun passed in 9.537 seconds. Its positive
control detected the intentional 32-byte leak, followed by clean frontend runs
for all four differential source workloads and the const-assignment error path.
Owned temporary artifacts and private build caches were removed on completion.

## Integer operator slice

The C++ frontend now connects integer division/remainder, bitwise operations,
shifts and their compound assignments through typed KIR to the existing C++
runtime. These operations apply to `int64` variables, parameters, calls and
expressions, including `for` updates; they are not special-cased to test inputs.

The surface uses TS/C++ precedence, not Go precedence. For example,
`x | 6 ^ 3 & 7 << 1 + 1` groups as
`x | (6 ^ (3 & (7 << (1 + 1))))`. Equality binds more tightly than bitwise AND,
so `1 & 2 == 2` is rejected as mixed integer/boolean operands; use parentheses
to express the intended comparison.

Integer values retain all 64 bits, unlike JavaScript's 32-bit bitwise coercion.
Division truncates toward zero; remainder has the dividend's sign. Minimum
int64 divided by minus one returns minimum int64, and its remainder is zero.
Left shifts discard high bits; right shifts sign-extend. Counts at least 64
produce zero (left shift) or the sign fill (right shift), without masking the
count. Negative counts and zero divisors explicitly trap. These are existing
KIR integer semantics, not unchecked native C++ arithmetic. Trap handling is
not a recoverable Go panic mechanism. `>>>`, assignment expressions and
implicit boolean/integer conversions remain unsupported.

`TestCPPFrontendIntegerOperatorsDifferential` checks twelve operations on
203 inputs including both signed extremes against a [handwritten C++20
reference](../internal/cppfrontendtest/testdata/integer_operators/reference.cpp).
The reference handles exceptional division and oversized shifts explicitly.
Additional tests check invalid types, compound const writes, operator/comment
tokenization, associativity, short-circuit suppression of traps and four runtime
trap paths. Frontend sanitizer and Valgrind workloads include the new syntax.
These frontend additions do not change the retained backend checklist's scope
or constitute a percentage of the full planned language.

The frontend regression passed in 48.753 seconds, including 3,453 differential
inputs at O0/O2 with UBSan, 19 native-result fixtures, 74 source rejections and
four explicit arithmetic-trap cases. Koichiro passed before compilation for all
seven implementation translation units; frontend ASan/UBSan and Valgrind also
passed. See [verification results](koichiro-compiler-verification.md) for the
separate LSan status and scope of these checks. No whole-repository regression
was run for this source-frontend-only increment.

## Void functions and call statements

Void functions are available as helpers alongside integer/boolean functions:

```ts
function checkNonnegative(n: int64): void {
  if (n >= 0) { return; }
  fail();
}
function fail(): int64 { return 1 / 0; }
function result(): int64 {
  checkNonnegative(5);
  return 42;
}
```

Calls are still evaluated when their result is unused. Statement-position calls
lower to KIR `discard`; bare returns lower without a value. A void function may
fall through, whereas a scalar function must return on every reachable path
under the existing conservative control-flow checks. Calls in loop update
clauses retain the existing continue/break behavior.

`void` is allowed only as a function result type, not a variable or parameter
type. Using a void result as an initializer, argument, operand, condition or
returned value is rejected before JSON emission. `return otherVoid();` is not
supported; write `otherVoid(); return;`. Only direct named calls are accepted as
call statements, not arbitrary expression statements or indirect calls.
Unreachable statements after a bare return remain errors.

The temporary CLI still requires a zero-argument, value-returning `result`
entry; void helpers do not introduce a new executable-entry convention. Void
entry support, imports and observable I/O remain separate work.

`calls_test.go` checks 203 handwritten-Go differential inputs with bounded
self-recursion, mutual recursion, discarded integer/boolean calls and void
calls in loop clauses. Six runtime-trap cases check that unused calls and
their arguments actually execute, including a for-update reached by continue.
Native fixtures separately check empty/fallthrough functions, bare returns,
loop returns and skipping the update after break. Rejection cases exercise
void misuse, call signatures, shadowing and unreachable code. Shared trap-test
execution lives in `trap_test.go` rather than being duplicated per feature.

The complete frontend regression passed in 46.346 seconds: 3,656 differential
inputs at O0/O2 with UBSan, 23 native-result fixtures, 93 source rejections and
ten runtime-trap cases. Koichiro passed before compilation; frontend ASan/UBSan
and Valgrind passed with the new workload. Separate LSan results are recorded
in [compiler verification](koichiro-compiler-verification.md). KIR validation and
C++ emission still use the retained Go implementation.

## Conditional value expressions

```ts
function choose(x: int64): int64 {
  const adjustment = x < 0 ? -2 : x == 0 ? 0 : 2;
  return x + adjustment;
}
function result(): int64 { return choose(5); }
```

The condition must be boolean; both value branches must have the same type.
The operator binds less tightly than `||` and associates to the right.
Both branches are checked statically, but only the chosen branch executes.
Void branches, mixed boolean/integer branches and implicit truthiness are
rejected. Conditional values work in declarations, assignments, returns,
arguments and loop clauses. Parser depth/size limits include nested choices.

The frontend emits the new version-1 KIR expression operation `select`, whose
three arguments are the condition, consequent and alternative. Validation and
lowering are separated into `kir/conditional_expression.go`. KIR supports all
nine concrete scalar result types, all now exposed by the C++ source frontend.
Ownership-bearing operand trees and generic values are
not supported by this operation. Existing readers without `select` support
reject this additive operation; no older-reader compatibility is claimed.

C++ uses its native conditional operator. Argument staging treats a selection
as one conditional-evaluation boundary, and foreign-effect sequencing does not
eagerly hoist its branches. The retained Go emitter uses an immediately invoked
function with an `if` statement; this is maintenance of the retained backend,
not reinstatement of Go as a product output target.

Frontend differential tests cover 203 new inputs, with separate native cases
for nesting, precedence, lazy call arguments and loop clauses. The KIR-level
stateful differential compares values, rolling call traces and call counts for
320 inputs plus entry against handwritten Go. These tests distinguish correct
selection from accidental eager evaluation even when returned values coincide.

The frontend regression passed in 54.754 seconds (3,859 differential inputs,
29 native fixtures, 106 rejections and 13 trap cases). The focused KIR regression
passed in 17.276 seconds, including the new stateful select matrix and existing
foreign-effect, function-value and min/max matrices. Koichiro ran before C++
compilation. ASan, UBSan and Valgrind passed; separate unrestricted LSan checks
also passed. See [verification results](koichiro-compiler-verification.md) for
counts, positive controls and test scope.

## Post-test loops

```ts
function result(): int64 {
  let count = 0;
  do {
    count++;
  } while (count < 3);
  return count;
}
```

The parser requires braces, a boolean or concrete numeric condition, and a statement terminator.
Lowering adds a compiler-private first-iteration flag and a short-circuit
`first || condition` guard to the existing KIR while operation. The flag is
cleared before entering the user's body. This preserves a single body and
condition expression, including nested control transfers, without copying the
body or rewriting individual continue statements. Compiler-private names cannot
be spelled as source identifiers.

Body bindings stay inside their lexical block; the trailing condition uses the
enclosing scope. The body runs even when the initial condition would be false
or would trap. After a normal body completion or continue, the condition is
evaluated. Break and return skip that evaluation. No new KIR operation or
runtime allocation is introduced.

Return-path analysis remains conservative after lowering: even a do-body
that always returns does not establish the enclosing value function's return
requirement. Add an explicit return after the loop in that case. This known
analysis limitation is separate from the loop's runtime semantics and is not
reported as complete return-flow analysis. Void functions can fall through as
before. Labeled jumps and brace-free bodies remain unsupported.

`do_loop_test.go` adds 203 handwritten-Go differential inputs covering zero and
positive iteration limits, signed extremes, nested do/for loops, continue,
break and early return. Native fixtures cover one execution under a false
condition, continue testing false, break/return skipping a trapping condition,
lexical shadowing, a do-loop inside while and void returns. Two deliberate-trap
cases check condition execution after normal completion and continue.

The complete frontend regression passed in 50.508 seconds: 4,062 differential
inputs at O0/O2 with UBSan, 36 native fixtures, 119 rejections and 15 trap cases.
Koichiro passed before compilation for all eight implementation translation units.
Frontend ASan/UBSan and Valgrind passed; see
[compiler verification](koichiro-compiler-verification.md) for the standalone LSan
result and the scope of the verification. The retained KIR backend was not
changed by this frontend-only lowering.

## Fixed-width integers and explicit conversion

The frontend exposes `int8`, `int16`, `int32`, `int64`, `uint8`, `uint16`,
`uint32` and `uint64` in function parameters/results and local declarations.
Integer operators follow the C++ [integral promotions and usual arithmetic
conversions](cpp-integer-conversion.md#integer-operators-promotions-and-literals):
operands narrower than `int`, including two of the same type, are computed
as `int`. Shifts permit an independently typed integer count. Signed
overflow has C++'s undefined behavior; a zero divisor, the minimum value
divided by -1 and an invalid shift count stop the program.

```ts
function increment(x: uint8): uint8 { return x + 1; }
function result(): int64 {
  const initial: uint8 = 255;
  const wrapped = increment(initial);
  return int64(wrapped); // 0
}
```

Use `value as int32` or `int32(value)` for an explicit numeric conversion.
Both spellings have the same type checks and result. The source value is
evaluated once. Integer narrowing retains the low destination-width bits, and
widening follows the source signedness. A floating-to-integer cast truncates
toward zero. A module constant whose truncated value is out of range fails
compilation. The same conversion on a runtime value stops the program when
the conversion would be undefined in C++.

```ts
type Byte = uint8
const wrapped = 258 as Byte // 2
const signed = 255 as int8  // -1
const rounded = 16_777_217 as float32 // 16_777_216
const total = (250 + 10) as Byte // 4
```

`as` groups at relational precedence and chains from left to right. Use
parentheses to show which value is converted when mixing it with other
operators. Numeric aliases and sufficiently constrained type parameters are
valid destinations. For a checked conversion to an integer use `tryInteger<T>`.
`bitCast<T>` remains the operation for reinterpreting an object's bits.
Conversions involving booleans, strings or object types are rejected. See
[the native verification record](verification/as-cast.md).

Literal type context comes from declarations, assignments, function parameters,
returns and typed operands. `let x: int8 = 128` is rejected, while
`int8(128)` explicitly requests narrowing and produces -128. Conversion arguments
are checked as int64, or uint64 for a nonnegative literal outside int64.
Thus `uint64(18446744073709551615)` is accepted, while magnitudes beyond uint64
are rejected. These constructors apply fixed-width value-conversion semantics,
not Go's compile-time rejection rules for narrowing an unrepresentable constant.

An integer literal without a type context follows the selected target's C++
literal rules. `const x = 7` infers `int32` when the target's `int` has 32 bits.
The base, suffix and magnitude determine the candidate type for larger
literals. An arithmetic expression uses the promoted operand types, so
`uint8(255) + uint8(1)` produces the `int32` value 256 on that target.

`fixed_width_test.go` tests all 64 source/destination conversion pairs and eight
typed arithmetic/update workloads using 229 inputs per case, including signed
extremes and boundaries around 8/16/32-bit widths. The resulting 16,488 scalar
results are compared with a [handwritten C++20 reference](../internal/cppfrontendtest/testdata/integer_operators/widths.cpp).
Native fixtures additionally cover typed parameters, contextual literal
arithmetic, conditional values, small-integer loops, wide shift counts and
uint64 maximum output. This is 64/64 conversion-pair coverage for this defined
matrix, not 100% coverage of the language or every integer value.

The full frontend package passed in 84.272 seconds, including the new 16,488
scalar-result comparisons and the prior 4,062 results, plus 44 native fixtures,
135 rejections and 15 trap cases. Koichiro ran before compilation for all nine
implementation translation units. Frontend ASan/UBSan and Valgrind passed;
the separate LSan result is recorded in
[compiler verification](koichiro-compiler-verification.md). No KIR backend change
was needed for the new integer types or conversions.

## Integer spelling and prefix updates

Integer literals accept decimal, hexadecimal (`0x`/`0X`), binary (`0b`/`0B`)
and explicit octal (`0o`/`0O`). Hexadecimal digits are case-insensitive. Single
underscores may separate digits, but may not follow a radix prefix, repeat or
terminate a literal. Prefix-free literals are always decimal, including leading
zeroes: `0010` is ten, not eight. Use `0o10` for eight. Invalid digits, suffixes,
exponents and magnitudes beyond uint64 are rejected.

The lexer normalizes all accepted spellings to canonical decimal text while
retaining source byte offsets. This prevents the existing KIR integer reader
from interpreting leading zeroes as octal. The type checker still applies the
destination range rules; a larger radix does not bypass signedness or width.
Negative spellings such as `-0x8000_0000_0000_0000` use the same signed-literal
checking as decimal minima. No new KIR expression or runtime operation is needed.

Prefix `++x` and `--x` are supported as statements, including `for` initializer
and update clauses. They share assignment lowering with postfix updates, so
const checks, lexical visibility, width wrapping and loop-control behavior are
identical. Updates still produce no value in this profile: `return ++x`,
`let y = x++` and updates of non-identifier targets remain rejected.

```ts
function result(): uint8 {
  let flags: uint8 = 0b1111_1111;
  ++flags; // wraps to zero
  for (let i: uint8 = 0; i < 0x03; ++i) {
    flags += 0o2;
  }
  return flags;
}
```

`literal_updates_test.go` checks 336 spelling-to-KIR cases across 21 boundary
values, comparing exact canonical uint64 text. These are normalization checks,
not 336 native executions. A separate 203-input handwritten-Go differential
covers prefix updates, narrow integer wrapping and loop clauses; native fixtures
cover radix arithmetic, signed/unsigned 64-bit extremes, leading decimal zeroes
and prefix initialization. Invalid spelling and update cases are rejected before
emitting an artifact.

The full frontend regression passed in 60.180 seconds, including the 336
normalization cases, 4,265 ordinary workload results and 16,488 fixed-width
matrix results, plus 50 native fixtures, 161 rejections and 15 trap cases.
Koichiro passed before compilation for all ten implementation translation units.
Frontend ASan/UBSan and Valgrind passed; the standalone LSan result is recorded
in [compiler verification](koichiro-compiler-verification.md).

## Declaration lists and for-clause action lists

```ts
function result(): int64 {
  let total = 0, visits = 0;
  for (let i = 0, increment = 1; i < 4; ++i, increment += i) {
    total += increment;
    ++visits;
  }
  return total + visits;
}
```

Each `let` or `const` declaration list shares one keyword, while each binding
may have its own type annotation. Every initializer is required and evaluated
left to right. The parser expands lists into declarations in the surrounding
block, not a new nested scope. Thus an earlier initialized binding is visible
to a later initializer, while later bindings still shadow outer names throughout
the block and cannot be read before initialization. Duplicate names and const
writes retain their existing checks.

For initializers may contain a declaration list, or an ordered list of
assignments, updates and direct calls. For updates permit the latter list only.
On normal completion or continue, all updates run left to right before the next
condition check; break and return skip the whole update list. Loop-local
declarations remain unavailable after the loop. Commas inside call arguments
are parsed as argument separators, not as for-clause separators.

This does not introduce the general comma-expression operator, destructuring,
parallel assignment, trailing commas or declarations without initializers.
Ordinary comma-separated assignment statements and comma-separated for
conditions remain rejected.

`declaration_lists_test.go` adds 203 handwritten-Go differential inputs covering
dependent initializers, sequential updates, nested shadowing, continue/break
and early returns. Native fixtures check mixed typed const bindings, update and
initializer call ordering, and skipping all updates after break. Three trap
fixtures verify execution of later initializers and later for-clause actions.

The complete frontend regression passed in 66.599 seconds: 4,468 ordinary
workload results and 16,488 fixed-width matrix results at O0/O2 with UBSan,
336 normalization cases, 56 native fixtures, 179 rejections and 18 trap cases.
Koichiro passed before compilation; frontend ASan/UBSan and Valgrind passed.
The separate LSan result is recorded in
[compiler verification](koichiro-compiler-verification.md). This parser expansion
uses existing KIR declarations and ordered statement lists; no backend change
was required.

## Scalar switch statements

```ts
function result(): int64 {
  let value = 0;
  switch (2) {
    case 1:
    case 2: {
      const increment = 7;
      value += increment;
      break;
    }
    default:
      value = 3;
  }
  return value;
}
```

Switch subjects and case expressions use the same concrete integer or boolean
type, with the existing contextual literal rules. The subject is evaluated
once. Case expressions are tested in source order until the first match; the
default is selected only when no case matches, regardless of its position.
Constant duplicates (including equivalent radix spellings) and multiple defaults
are rejected. Runtime case expressions and calls are supported.

Normal case completion implicitly enters the next case body without evaluating
its label again. Empty cases therefore group labels. Break leaves the nearest
switch or loop; continue still requires and targets an enclosing loop. In a for
loop it reaches the loop's existing update path. Return leaves the function.
The new exit analysis distinguishes these transfers and accepts a switch whose
default and all reachable case paths return, without demanding a trailing return.
Loop return analysis remains conservative as previously documented.

Case-local declarations must be inside explicit braces. Unbraced let/const
declarations are rejected rather than silently adopting KIR's separate case
scopes where TS would share one switch scope. General shared case bindings,
string switches, labeled jumps and explicit `fallthrough` statements are not
part of this profile. Add no break when fallthrough is intended.

Lowering uses the existing KIR switch/case representation and C++ switch emitter.
It does not introduce a synthetic loop that could capture continue. Source
tests compare 203 handwritten-Go inputs covering a switch inside for, nested
switches, fallthrough, a middle default and loop continuation. Native fixtures
check grouped labels, all-path returns, lazy labels, fallthrough skipping a
trapping label, boolean subjects and nested-loop break targets. Rejections and
deliberate traps cover invalid cases and execution of subject/label/body calls.

The complete frontend package passed in 114.530 seconds, including 4,671
ordinary workload results and 16,488 fixed-width matrix results at O0/O2 with
UBSan, 63 native fixtures, 194 rejections and 21 trap cases. Koichiro passed before
compilation for all eleven implementation translation units. Frontend ASan/UBSan
and Valgrind passed; separate LSan and focused switch results are recorded in
[compiler verification](koichiro-compiler-verification.md).

## Strict equality and logical assignment

The scalar frontend accepts `===` and `!==` with the same precedence as
`==` and `!=`. Strict equality requires matching operand types after contextual
integer-literal checks. Ordinary scalar `==` and `!=` apply C++ integral
promotions and usual arithmetic conversions for integer operands. Both forms
lower to typed KIR equality operations.

In a conditional expression with a known integer destination, an unsuffixed
decimal literal can take the destination type if it fits and both branches
can use that type directly. Mixed typed branches use the common C++ arithmetic
type before conversion to the destination.

```ts
function enabled(value: int64, allowed: boolean): boolean {
  let active = value !== 0;
  active &&= allowed;
  active ||= value === 42;
  return active;
}
```

Logical assignments accept mutable boolean local variables and parameters.
`a &&= b` evaluates `b` only when `a` is true; `a ||= b` evaluates it only when
`a` is false. Both operands must be boolean, even when the right operand would
be skipped at runtime. Const bindings, uninitialized bindings and unknown names
are rejected. Assignment expressions do not produce values: these operators
are statement actions, also usable in for initializers and update lists.

Lowering for plain scalar bindings reuses typed assignment and KIR short-circuit
expressions. Assigning the unchanged scalar value on a skipped branch is not
observable. Value paths and [instance setter properties](cpp-class-setters.md)
use their separate conditional-assignment lowering to preserve reached
read/store behavior. This does not establish volatile or atomic storage
semantics. Plain scalar logical assignment adds no runtime allocation.

Feature tests cover eight integer widths plus boolean equality, precedence,
block scope, for actions, invalid operands, and both skipped and executed
trapping right operands. Tests are isolated in
`internal/cppfrontendtest/logical_assignment_test.go`.

## Default parameters

```ts
function scale(value: int64, factor: int64 = 2,
               offset: int64 = factor + 1): int64 {
  return value * factor + offset;
}
function result(): int64 {
  return scale(10) + scale(10, 3) + scale(10, 3, 0);
}
```

Only trailing parameters may have defaults. Parameters retain explicit scalar
types; default expressions use the same contextual literal and type checks as
local initializers. A call may supply any prefix containing all required
parameters. Explicit arguments are evaluated before the missing defaults;
defaults are evaluated left to right on each invocation. Supplying an argument
does not evaluate its default. Earlier parameters are visible to later
defaults, but self-reference, later parameters and body-local bindings are not.
Default expressions are validated even when every call supplies all arguments.

`frontend/cpp/default_parameters.cpp` constructs private arity adapters that
initialize omitted parameters and call the full-arity implementation. The
checker validates calls against source signatures before selecting an adapter,
preserving lexical shadowing errors. This uses existing KIR function calls and
locals, without a new runtime memory-management mechanism. Void functions,
forward calls and recursive calls share the same lowering.

Functions using defaults are limited to 64 total parameters to bound adapter
expansion. Adapters may increase generated code and compile time; no performance
improvement is claimed. General optional parameters, explicit `undefined`,
rest/spread arguments and function values are not introduced by this feature.
The executable entry still requires an explicitly zero-parameter signature.

## Top-level arrow declarations

```ts
const twice = (value: int64): int64 => value * 2;
const offset = (value: int64, delta: int64 = 3): int64 => {
  return twice(value) + delta;
};
const result = (): int64 => offset(10);
```

Top-level `const name = (parameters): result => body;` introduces a static
function declaration. Parameters and results require explicit types; defaults
use the existing trailing-default rules. Expression bodies return their value.
Block bodies use ordinary statement and all-path-return checks. A `void`
expression body must be a direct call, whose result is evaluated and discarded;
void block bodies also support explicit bare returns. Both body forms require a
statement terminator; a newline or end-of-file boundary permits omitting the
semicolon.

These declarations use the same function namespace and KIR representation as
`function` declarations. All declarations are available before the executable
entry runs, including forward and mutually recursive calls. Duplicate names,
invalid operands, local shadowing and incompatible returns retain the existing
checks. No closure allocation or new lifetime mechanism is introduced.

This is not general JavaScript arrow-function initialization semantics. There
are no executable top-level initializers in this profile, local arrow expressions,
captures, `this`, async arrows or inferred signatures. Those forms are rejected.
Named top-level arrows can now be referenced as capture-free function values,
as described below. This declaration slice does not
constitute complete function-component or closure support.

Regression tests are grouped in
`internal/cppfrontendtest/arrow_declarations_test.go`, with native fixtures for
mutual recursion, narrow results, void calls, lazy branches and default calls.

## Scalar and fixed-array type aliases

```ts
type Count = Integer;
type Integer = int64;
type Ready = boolean;
const increment = (value: Count): Integer => value + 1;
const result = (): Count => increment(4);
```

Module-level `type Name = Target;` declarations may refer to any of the eight
integer types, `boolean`, fixed arrays, positional tuples, or another alias declared anywhere in the
module. Aliases are transparent: they resolve to the same underlying KIR type,
not a new nominal type. They work in signatures, local annotations and integer
conversion expressions, including default parameters and arrow declarations.
Boolean and array aliases do not introduce conversion or constructor syntax.

`frontend/cpp/type_aliases.cpp` collects and resolves aliases before parsing
function bodies. Resolution is iterative and caches completed chains; cycles,
duplicates and unknown targets are errors even for unused declarations.
Alias names share the type namespace and cannot also name parameters,
locals or functions in this profile. Builtin types and keywords cannot be
redeclared. Declaration extraction only occurs at module declaration boundaries,
not inside expressions or function bodies.

Local aliases and positional tuple aliases have their own checked scopes.
[Local aliases](cpp-local-type-aliases.md) · [Tuple aliases](cpp-tuple-aliases.md)

Formal generic alias declarations, unions and aliases of `void` remain
outside this profile. Feature tests are isolated in
`internal/cppfrontendtest/type_aliases_test.go` and
`internal/cppfrontendtest/array_aliases_test.go`.

## Fixed scalar arrays

```ts
function replaceFirst(values: int64[3]): int64[3] {
  values[0] = 42;
  return values;
}
function result(): int64 {
  let original: int64[3] = [1, 2, 3];
  const changed = replaceFirst(original);
  return original[0] + changed[0] + len(original);
}
```

Use `T[N]` for fixed-length array types. Existing prefix `[N]T` source can
still be read by the compiler. This slice accepts lengths 0..4096 and up to
eight dimensions of integer or boolean elements, including scalar aliases.
Lengths may use checked constant expressions. The limit guards frontend
storage. Empty literals require an annotation.
Unannotated nonempty literals require matching element types and do not perform
general bidirectional type inference. Annotated literals contextually check
every element and require the exact declared length. When an integral
constant expression fits the declared element type, it can initialize an
element even if that conversion would narrow a runtime value. For example,
`const bytes: uint8[1] = [uint8(250) + 4]` stores 254.

Arrays are values: declarations, whole-array assignments, function arguments
and results copy their elements. `const` arrays reject element writes in this
profile. A mutable parameter is an independent copy, even when passed a const
array. Reads accept array expressions; writes currently require a named mutable
array and an index path. Indices are integers, with statically invalid literal
indices rejected and runtime bounds checks supplied by KIR. `len(array)` is
resolved as a builtin only when no source function of that name is declared.
Array parameters/results compose with defaults and top-level arrows; executable
entry results remain scalar.

Conditional expressions also accept matching fixed-array branches and evaluate
only the selected branch. The KIR select validator now admits concrete arrays
while retaining shape/type matching and ownership restrictions.

`frontend/cpp/arrays.cpp` owns array shape and index checks. Lowering uses
existing KIR array-new/index/set/len operations and native `std::array` value
storage, without a new heap or manual-release mechanism. Large value copies,
stack budgets and optimization remain separate maintenance work.

Owned/reference elements,
default destructuring patterns, spread, dynamic resizing and general iterator
syntax remain unsupported. This is useful partial array support, not completion
of the full planned array capability.

### Integer element updates

Mutable integer array elements accept `+=`, `-=`, `*=`, `/=`, `%=`, `&=`,
`|=`, `^=`, `<<=` and `>>=`, plus prefix/postfix `++` and `--` statements.
These actions also work in for initializers and update lists. Index evaluation
occurs once through KIR's dedicated array-update operation, not a duplicated
read/write expansion. The index and right operand are staged before the checked
element access; arithmetic uses the same fixed-width wrapping and explicit trap
rules as scalar operations. Shift counts may have another integer width.

All eight integer element types are tested against handwritten Go. Boolean
elements, const arrays, incompatible operands, statically invalid bounds and
negative literal shift counts are rejected. Dynamic invalid bounds, zero
division and negative shift counts trap. Updates are actions and do not produce
values. This extends the existing partial array goal without changing the
checklist's complete/partial counts.

### Multidimensional values and writes

Boolean elements also accept `&&=` and `||=` through every supported dimension.
Nonliteral indices are captured once in source order, then the current element
is read and bounds-checked. Only a true `&&=` target or false `||=` target
evaluates and assigns the right operand. Literal indices remain visible to
static bounds checking. Const targets and non-boolean operands are rejected
even when the right operand would be skipped at runtime. These operations also
work in for update lists.

`frontend/cpp/array_logical_lower.cpp` lowers these actions to scoped index
temporaries and an ordinary conditional write. It introduces no runtime
allocation or reference lifetime mechanism. The generated conditional write
retains the normal checked-array-write path; this is not an atomic operation.

```ts
function update(grid: [2][2]int64): [2][2]int64 {
  grid[0] = [10, 20];
  grid[1][0] += 3;
  return grid;
}
```

Nested literals, inferred nested types, array-valued conditionals and by-value
calls preserve the complete shape. A write can replace a scalar leaf or a
matching subarray. Const protection applies through every dimension. Integer
compound updates and prefix/postfix actions accept full indexed paths, including
for update lists. Each index and the right operand are lowered once into the
existing KIR indexed-write operation; the backend supplies checked access and
fixed-width arithmetic. Reads retain KIR's nested-read evaluation rules.

The parser limits rank to eight. The shape guard limits the product of extents
to 4096, counting each zero extent as one storage unit to bound empty-array
object overhead. This is a conservative per-type guard, not a byte-exact stack
budget or a whole-program resource guarantee. Empty inner arrays require a
contextual type. Record leaves are supported under the combined storage guard;
owned/reference leaves remain unsupported.

### Reusable array shapes

```ts
type Grid = [2]Row;
type Row = [2]int64;
const replace = (grid: Grid, row: Row = [1, 2]): Grid => {
  grid[0] = row;
  return grid;
};
```

Aliases can name complete shapes or supply the element type of another array.
Forward references and transparent alias chains work in parameters, results,
default arguments, arrow declarations and local annotations. Literal checking
uses the resolved shape, including narrow-integer ranges. Aliases do not change
value-copy semantics or const protection, and `Grid(...)` is not a constructor.

Resolution caches canonical KIR types and applies the same rank/storage guard
after every array wrapper, including wrappers introduced through other aliases.
Cycles are rejected even through zero-length arrays. Record aliases compose with
array shapes. Aliases of nominal source value classes preserve class identity;
generic/local aliases and native ownership/reference aliases remain outside this
profile.

### Fixed-array equality

`==`, `!=`, `===` and `!==` compare fixed arrays by value, recursively through
all dimensions and through record fields. Operands must have the same resolved
shape and integer/boolean leaf types; transparent aliases do not create distinct types. Matching empty
arrays compare equal. Both operands are evaluated before comparison, including
every element expression used to construct them. Surrounding `&&` and `||`
retain their normal short-circuit rules.

This follows Go fixed-array value semantics, not JavaScript array reference
identity. There is no coercion between shapes or integer widths, and arrays do
not support ordering comparisons or arithmetic. Narrow literals on the right
can use the left operand's contextual array type, as with other typed operands;
general bidirectional inference remains outside this profile.

## Fixed-array for-of loops

```ts
function sum(values: [3]int64): int64 {
  let total = 0;
  for (const value of values) {
    total += value;
  }
  return total;
}
```

`for (const value of expression)` and `for (let value of expression)` accept
fixed scalar arrays, including aliases and nested arrays. The source expression
is evaluated exactly once into a value snapshot before iteration. Modifying the
original array in the body does not change that snapshot. Each iteration binds
an independent value (a subarray for nested input); modifying a `let` binding
does not write back. `const` bindings retain deep array const checks.

This is fixed-array value iteration, not JavaScript's live array iterator
semantics. The iterable expression is resolved in the enclosing scope; the
iteration binding is scoped to the body and may shadow an outer name. It cannot
be redeclared directly in that body. Nested blocks retain ordinary shadowing.
`break`, `continue`, early return and mixed nested loop forms reuse the existing
loop lowering. Empty arrays execute no iterations; non-array iterables are
rejected. General destructuring, `for-in`, slices/maps/strings and custom
iterators are not yet supported.

`frontend/cpp/range_lower.cpp` owns this lowering. A compiler-generated snapshot
and cursor feed the existing checked array access and for-loop implementation;
there is no new runtime iterator object or manual memory management. Large
snapshot copies remain an optimization and target-budget concern.

### Indexed fixed-array iteration

```ts
for (const [index, value] of values.entries()) {
  // index is int64; value has the array's element type.
}
```

The index/value-pattern binding form accepts `let` or `const` and an optional trailing
comma. The index is a zero-based `int64` copy, separate from the hidden loop
cursor. Reassigning a `let` index cannot change iteration order. Values retain
the ordinary for-of copy rules, including subarray copies and deep const checks.
The snapshot is evaluated before either binding is introduced; both names are
scoped to each body execution. Duplicate names and direct body redeclarations
are errors. Break/continue/return retain the existing behavior.

`.entries()` is currently a recognized fixed-array loop form, not a general
method call or first-class iterator. It requires zero arguments and exactly two
outer positions: an index identifier and a value binding or nested pattern.
Outer holes, extra positions, `keys()` and storing the iterator in a variable
are rejected. Conditional iterable expressions can be
parenthesized, for example `(flag ? left : right).entries()`. General array
destructuring is described separately below; it is not a general iterator pattern.

## Fixed-array destructuring

```ts
let [first, , third] = values;
[first, third] = [third, first];
const [small]: [1]int8 = [7];
```

Flat array patterns work in local `let`/`const` declarations and assignment
statements, including for initializers and update lists. The right operand is
evaluated once into an independent snapshot before any target receives a value.
Assignments to repeated names occur in source order, so the last write wins;
duplicate declaration names remain errors. Declared names retain ordinary block
scope, temporal-dead-zone checks and const protection.

Patterns may contain holes and a trailing comma, or bind only a prefix. Their
position count must not exceed the source's fixed length, including skipped
positions. Empty patterns still require and evaluate an array. An optional
declaration annotation applies to the complete source array and provides literal
element context. The array may contain subarrays, which are copied as values;
changing a mutable extracted row does not modify the source.

All source element expressions run even when their result is skipped.
Declaration and binding patterns introduce simple local/parameter names at
their leaves; reassignment also accepts the checked variable-rooted field/index
targets described above. Defaults remain unsupported. `.entries()` loop patterns keep their index/value outer
grammar. These limits distinguish completion of the bounded fixed-array
milestone from general language-wide destructuring support.

`frontend/cpp/destructure_lower.cpp` expands patterns into a snapshot and
ordinary declarations/assignments. Shape checking removes the internal pattern
marker before KIR emission. No iterator, heap-owning runtime wrapper or manual
release mechanism is introduced.

## Capture-free function values

```ts
function increment(value: int64): int64 { return value + 1; }
function apply(callback: (value: int64) => int64, value: int64): int64 {
  return callback(value);
}
function result(): int64 {
  const callback = increment;
  return apply(callback, 41);
}
```

Named functions and named top-level arrows are values with concrete, invariant
signatures. Locals may infer their types or use an explicit function-type
annotation. Functions may accept or return function values, including signatures
with fixed-array or void results and nested callback types. Callback parameters
can have named-function defaults. Function-type parameter labels do not introduce
value bindings. Calls through initialized local/parameter names lower to KIR
indirect calls; the backend stages the callee and arguments before invocation.

These are capture-free native function pointers, not heap-allocated closures or
type-erased callable objects. Reassignment requires an identical signature.
Function-value calls require the full declared parameter list: defaults on the
referenced function apply only to direct source calls. The exported executable
entry cannot be referenced as a callback.

Capturing local functions, static non-null refinement and foreign
callback contracts remain unsupported. Function equality/order/switch operations
are rejected, including equality between arrays containing functions.
The scalar result requirement on executable entry remains unchanged.

### Named function overloads

Module-level `function` declarations may share a name when their canonical
parameter types or arities differ. Direct calls use the same scalar
conversion ranking as source value methods. Exact matches outrank
promotions, and promotions outrank other implicit arithmetic conversions.
Trailing defaults determine which candidates accept the argument count.
The required result type does not break ties.

```ts
type Callback = (value: int64) => int64;
function pick(value: int64 = 3): int64 { return value + 1; }
function pick(value: boolean): int64 { return value ? 7 : -7; }
function apply(callback: Callback, value: int64): int64 {
  return callback(value);
}
function getCallback(): Callback { return pick; }
function result(): int64 {
  const numeric: Callback = pick;
  return pick() + pick(true) + numeric(4) + apply(pick, 5);
}
```

A concrete function type context selects an overloaded function reference.
That context can come from a local annotation, a callback parameter, a
function result, a typed array/record field, a conditional expression or
null coalescing. An untyped `const numeric = pick` is rejected rather than
selecting by declaration order. Selected references are ordinary native
function pointers; they can be returned or passed to a general callback.
They do not capture a stack environment. Their calls require full explicit
arity and do not carry declaration defaults.

Earlier arguments can narrow later contextual types, including empty arrays
and nullable callbacks. Integer literals retain their C++ literal type
during scalar overload selection. A contextless `null` cannot select
different callback types.
Lexical bindings take precedence over module groups, including temporal
dead-zone checks. The chosen direct call retains the ordinary evaluation
order, default adapters, recursion and automatic value cleanup.

Identical canonical parameter lists are duplicates even when results or
defaults differ. Module constants, top-level `const` arrows and imported
binding aliases cannot be mixed into a function overload group. Executable
entry and direct public overload names are rejected; use separately named
entry/export wrappers. Native overload discovery is handled separately
from source overload selection.

### Capture-free local arrows

```ts
type Callback = (value: int64) => int64;
function factory(): Callback {
  return (value: int64): int64 => value + 1;
}
function result(): int64 {
  const twice = (value: int64) => value * 2;
  const callbacks = [twice, factory()];
  return callbacks[0](20) + callbacks[1](1);
}
```

A local arrow can get omitted parameter types from the surrounding function
type, such as a typed local, a return annotation, or the signature of the
function receiving the callback. The callback signature supplies the expected
result whenever the arrow omits its return annotation. Explicit parameter
types must match the callback signature.
The one-parameter form `x => ...` and parenthesized forms such as `(x, i) => ...`
both work. Destructured parameters can receive a matching shape in the same way.

```ts
const next: (value: uint8) => uint8 = value => value + 1
const empty: (count: int64) => Array<string> = (count: int64) => []
const scores: Array<int64> = [20, 21]
const adjusted = scores.map((score, index) => score + index)
const total = adjusted.reduce((sum, score) => sum + score, 0)
```

Array algorithms supply element and optional `int64` index types. A reduction
also gets the accumulator type from its seed. Numeric literals use the usual
width and range rules. When several overloads still have different callback
signatures or a local has no contextual type, spell out the parameter types.
Rest parameters and arrows that declare defaults use explicit parameter types.
See the [parameter inference verification](verification/arrow-context.md).
The [callback result verification](verification/callback-result-context.md)
includes typed parameters in captured callables, default arguments and arrays.

With explicit parameters, an expression or block body can still infer its
return type using the ordinary checker. A call returning `void` in an
expression body infers `void`. In a block, an empty body, fallthrough with
no value returns, and a bare `return` all support a `void` result.

Capture-free arrows may be passed as arguments, returned, copied, reassigned
or stored in callable arrays. [Local defaults](cpp-local-defaults.md) and
scope-bound captures retain their existing call and storage rules. Block bodies
use the same checks as named functions. Value-returning blocks require a
value on every normal exit. Every `return` in an inferred block uses its own
expression type, and the results must agree. A bare `return` cannot be mixed
with value returns. Nested arrows infer their own results.

Without result context, integer literals use the target's C++ literal
rules. If other branches
return `uint8`, use `return 0 as uint8` or declare the arrow result as `uint8`.
An annotation can also supply the type of an empty collection, as in
`(): Array<int64> => []`. See the verification for [expression bodies](verification/arrow-results.md)
and [block bodies](verification/block-arrow-results.md).

```ts
const sum = (values: [2]int64) => {
  let total = 0;
  for (const value of values) {
    total += value;
  }
  return total;
};
```

The frontend lifts these functions to private module functions and emits plain
function references; returning them introduces neither a dangling stack capture
nor an allocated closure environment. Lexical dependencies are checked at the
creation site before lifting is accepted. For general first-class or returned arrows,
referencing an enclosing parameter or local is rejected, including a local
that shadows a module function or is still
in its temporal dead zone. Module functions and an arrow's own parameters remain
available. Block-local declarations are tracked with lexical shadowing and
temporal-dead-zone checks. Assigning an outer local or updating an outer array
is also a capture and is rejected, including in branches and loop bodies.
Self-reference through the local binding is a capture and is rejected.
First-class or returned capturing closures remain unsupported. Immediate and
scope-bound immutable captures have the separate restricted contracts below.

### Immediate immutable captures

```ts
const base = 40;
const result = (increment => base + increment)(2);
```

The call supplies the type of an omitted parameter from its corresponding
argument. An explicit parameter type still supplies context for its argument.
For example, `((items: Array<int64>, seed) => len(items) + seed)([], 42)`
uses the annotation to type the empty array and infers `seed` as `int64`.
An explicitly typed rest parameter accepts its usual arguments or spreads.
The checker retains the original evaluation order and checks the arrow body
against the inferred signature. See the
[immediate inference verification](verification/invoked-arrow-context.md).

A typed initializer, assignment, return or argument can also supply the result
type of an immediate call. This type checks literals and collections inside the
arrow, including every return in a block.

```ts
const bytes: Array<uint8> = (() => [])()
const score: uint8 = (flag => { if (flag) { return 42 } return 0 })(true)
const next: (value: uint8) => uint8 = (() => (value => value + 1))()
```

Explicit arrow result annotations take precedence. Typed values still require
matching types, and a value-returning block still needs a value on every normal
exit. Calls without an expected type infer the body independently. Optional
invocations retain their void result. See the
[immediate result verification](verification/invoked-arrow-result.md).

An immediately invoked local arrow may read initialized enclosing `const`
bindings. Supported captures include concrete integers, booleans, fixed arrays
and capture-free function values. Expression and block bodies, lexical
shadowing and nested immediate invocations share this rule. The compiler lifts
the arrow and prepends immutable value parameters for its captures, before the
explicit call arguments. No heap environment, reference count or borrowed stack
address is required; captured values are consumed within the immediate call.
Fixed-array captures currently use value copies; allocation-free does not mean
copy-free or establish a performance improvement. Borrow elision would require
separate alias/lifetime validation and measured regression coverage.

Capturing `let` bindings or ordinary mutable parameters is rejected. Copy a
parameter into a `const` explicitly when a snapshot is intended. Capture reads
before initialization, writes to captured bindings or array elements, and
returning a capturing arrow are rejected. This is a non-escaping subset,
not general closure lifetime management. It does not make callback parameters
accept capturing closures or implement shared mutable lexical cells.

### Scope-bound immutable callables

```ts
const base = 40;
const add = (value: int64): int64 => base + value;
let total = add(1) + add(2);
{
  const base = 999;
  total += add(3); // Still uses the original base.
}
```

A capturing arrow may be bound to a local `const` and invoked repeatedly by
that name, including parenthesized and optional discarded calls. Explicit
function annotations describe only the source parameters, not the hidden
capture parameters. Block bodies, void results, nested local declarations and
per-iteration const captures use the same rules.

Captured bindings must already be initialized `const` values. The compiler
freezes their resolved symbols at declaration, so nested lexical shadowing
cannot redirect a later call. Known bound targets use private direct calls;
each invocation supplies the immutable captured values as hidden
arguments. This introduces no heap environment or shared reference count.
Array captures remain value copies at each call and may incur copy cost.

This binding is not yet a general closure value. Further `const` aliases and
captures inside another local arrow preserve the original target and value
environment. Nested environments reuse parameters for the same saved variable
and are capped at 64 captured values per lifted function. Defaults retain
their lexical binding. No runtime function-pointer variable is needed for a
known bound target; ordinary captured function pointers still use indirect
calls. Putting a bound callable in an array, passing it to a general callback
parameter, returning it or reassigning it is rejected. Mutable captures and
capture writes are rejected. These restrictions
keep all references within the declaration's lexical lifetime; they do not
constitute support for escaping closure environments.

The synchronous [fixed-array algorithms](cpp-array-algorithms.md) are an
exception to the general callback restriction: they pass immutable environment
values explicitly and do not store or return the captured callable.

### Empty callbacks and guarded invocation

```ts
type Callback = (value: int64) => int64;
let callback: Callback = null;
if (callback === null) {
  callback = increment;
}
if (callback !== null) {
  callback(41);
}
```

Function values may hold `null`. A null literal requires a contextual concrete
function signature from a local annotation, assignment, parameter, result or
annotated array element. Defaults and conditional branches inherit that context.
Unannotated `let callback = null` and unannotated arrays containing null are
rejected rather than inventing a signature. General union types are not implied.

`==`, `===`, `!=` and `!==` compare a function value with a literal `null` on
either side. The callable operand is evaluated once. Function-to-function
equality, truthiness, ordering, scalar/null comparison and `null == null` remain
unsupported. `null` is a reserved value, not an identifier or type alias.

This profile does not statically distinguish nullable and non-nullable function
types or prove that a preceding guard remains valid. All indirect calls retain
the KIR runtime null guard: callee and arguments are evaluated once in source
order, then a null callee traps explicitly instead of causing an invalid native
call. Use an `if` or short-circuit guard to provide application-level fallback.
No heap allocation or additional ownership wrapper is introduced.

### Optional callback statements

```ts
onUpdate?.(value);
callbacks[index]?.(value);
chooseCallback(enabled)?.(value);
```

Optional invocation currently supports discarded results only. The callee is
evaluated once; if null, all explicit arguments and the invocation are skipped.
Otherwise arguments follow the normal call evaluation rules. Functions returning
values or void are accepted, but assigning, returning or composing the optional
call's result is rejected rather than inventing an `undefined`/union type.
Void arrow expression bodies may use optional invocation.

The complete concrete signature is still checked even on the null path. All
parameters are required, as with other calls through function values. Unknown
arguments, incorrect arity and incompatible types are errors. Failures while
computing the callee, including invalid array indices, are not suppressed.
This does not enable optional properties, optional indexing or general chaining.

KIR uses a void `optional-call` operation. C++ stages the callee before a null
guard and reuses ordinary indirect-call argument lowering inside the non-null
branch. The retained Go emitter provides equivalent guarded invocation.

### Callback fallbacks

```ts
let callback: Callback = configured ?? fallback;
callback ??= fallback;
callbacks[index] ??= fallback;
```

`??` evaluates its left callable once and evaluates its right operand only when
the left is null. Both operands must have the same concrete function signature.
Context supplies the signature for null literals; `null ?? namedFunction` can
infer it from the right operand. `null ?? null` needs an annotated context.
Coalescing is left-associative, below equality and above the conditional `?:`.
General scalar/record nullability and implicit truthiness are not supported.

`??=` supports mutable locals/parameters and fixed-array callable elements,
including nested indices. Array indices are staged once from left to right;
the fallback is evaluated only for an empty slot. Const targets, mismatched
signatures and invalid indices are rejected even if the fallback would be
skipped. Coalescing may still produce null and does not prove non-nullability.

KIR represents expression fallback with `function-coalesce`, containing two
matching concrete callable operands. Its emitters preserve a lazy right side
and single evaluation of the left, including within call arguments and when
factories have observable foreign effects. The operation introduces no heap
allocation and rejects ownership-bearing operand trees.

### Reusable function signatures

```ts
type Callback = (value: Count) => Count;
type Count = int64;
type Callbacks = [2]Callback;
type Factory = (flag: boolean) => Callback;
type Sink = (value: Count) => void;
```

Aliases are transparent: parameter labels do not affect signature identity.
They can be used in parameters, results, local annotations, callback tables and
other aliases. Forward references are resolved through an iterative dependency
graph, including branching parameter/result dependencies. Unknown targets and
all cycles are rejected, including recursion through function results or
zero-length arrays. Recursive function types are not supported.

The same fixed-array shape and function encoding limits apply after expansion.
Each alias type expression is bounded to 32 nesting levels and each explicit
function signature to 64 parameters; encoded function types are bounded to
65,536 bytes. Long nonrecursive alias chains do not consume the C++ call stack.

### Callable expressions, tables and selection

```ts
const callbacks: [2](value: int64) => int64 = [increment, twice];
const selected = flag ? increment : twice;
let result = callbacks[index](selected(10));
result += choose(flag)(10);
```

Calls and array indexing compose as postfix operations, including returned
callables, parenthesized callees and chained calls. Void calls work as statements
and top-level arrow expression bodies. Calls on an array-literal callee can be
parenthesized when used as a statement to distinguish them from assignment
patterns. Signature and argument checks are identical to calls through names;
the callee and each argument are evaluated once in source order before invocation.

Fixed arrays may contain capture-free functions of one matching signature,
including nested tables and zero-length arrays with explicit annotations. Indexed
writes, copies, destructuring and for-of/entries iteration reuse the value-array
rules. Const tables reject writes; mutable copies remain independent. Equality
of callable arrays is rejected rather than exposing native pointer identity.

Conditional expressions may select matching concrete function signatures. Only
the selected branch is evaluated, and the result can be called directly. KIR's
conditional validator admits these function values while retaining ownership
restrictions; no captured environment is stored or allocated.

`frontend/cpp/function_types.cpp` owns canonical signature encoding/decoding and
JSON string escaping. Source types have bounded nesting (32), explicit function-type
syntax permits at most 64 parameters, and each encoded signature is limited to 65,536
bytes. The size bound prevents nested signature escaping from causing unbounded
compiler allocations. These frontend limits are not application stack/WCET
guarantees. The existing KIR function-reference and indirect-call implementation
is reused without a new runtime memory-management mechanism.

## Migration work remaining

The independently collected [C++ source progress checklist](cpp-source-progress.md)
uses the same versioned 48-goal denominator as the retained C++ backend plan,
but never inherits backend-only support. Broad partial goals remain partial
when additional scalar syntax is added. Updating a capability requires its
scope, remaining work and executable test references to be reviewed together.

The same report now includes a separately versioned eight-item array/iteration
milestone checklist. Its baseline before for-of was four completed usable
milestones; it is not an alternate whole-language completion rate. This keeps
incremental work visible without granting fractional credit to broad partial
goals or changing the original 48-goal denominator.

The earlier source-usability slice added inferred `int64`/`boolean` locals,
`else if` and the canonical minimum-int64 literal. The eight native-result cases
and 205-input handwritten Go differential test passed, together with the prior
27 rejection cases and dynamic safety checks. Koichiro is now integrated into the
test package with a deliberate double-free positive control; see
[compiler static verification](koichiro-compiler-verification.md) for execution
instructions, exact results and the current acceptance policy.

1. Extend source differential tests and implement further scalar/value operations
   as complete vertical slices.
2. Move typed KIR construction, validation and scalar C++ emission into C++,
   retaining cross-implementation differential tests.
3. Migrate modules, structural values and function components by capability.
4. Connect koichiro contracts and block-level checking, with explicit reporting of
   verified coverage and trusted boundaries. Do not map checked manual blocks
   to koichiro diagnostic suppression.
5. Move an early compiler component into the new source language to test actual
   migration cost before the compiler grows substantially.

The existing backend checklist measures the retained backend, not C++ compiler
migration completion. Adding this frontend does not increase those percentages.

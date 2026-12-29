# Source-language capability overview

[C and C++ scalar names](native-type-names.md) are reserved alongside
the existing scalar names. Numeric types support both function-style
conversions and `as` conversions.

[String-view reference copies](cpp-native-view-references.md) materialize all
four native reference categories as owning strings and add precise mutable/const
view rvalue inputs without exporting view lifetimes.

[Ownerless C++ value/reference calls](cpp-native-free-values.md) extend exact
rvalue inputs and copied reference results to ordinary free/static APIs,
including independently live global strings.

[Native rvalue snapshots](cpp-native-snapshot-arguments.md) pass scalars,
nominal enums and bounded fixed arrays to exact C++ mutable/const rvalue
parameters while preserving caller values.

[Native strings and views](cpp-native-strings.md) connect class/free/static
string APIs to owning byte values, preserving binary contents and copy
semantics across native references and views.

[Native fixed-array values](cpp-native-value-arrays.md) connect `std::array`
inputs/results to fixed source arrays, including scalar/enum, nested and empty
shapes, without exporting native aliases.

[Native reference-result projections](cpp-native-reference-results.md) expose
scalar/enum snapshots from mutable/const lvalue or rvalue instance/free/static
results, and void
fluent updates without exporting native aliases. Receiver consumption remains
independent of result reference kind.

[Native scalar conversions](cpp-native-scalar-conversions.md) extend named
C++ member imports to all fixed-width integers, bool, float and double while
preserving exact target types and receiver ownership.

[Constructor/static-property composition](cpp-constructor-static.md) preserves
initialization checks across branches, switch cases and local loops.

[Static setter properties](cpp-class-static-setters.md) add checked
class-qualified writes and ordered compound updates without global storage.

[Namespace-local aliases](cpp-scoped-namespace-aliases.md) extend root aliases
with lexical targets, scoped alias chains and qualified ancestor views.

This overview groups features by their C++ equivalents. The frontend parses the
new TS-like source language, not C++ source text. Support means source can pass
through this independent C++ frontend and KIR to generated C++. Retained Go/Nim
or Kinmokusei bridge support and constructed-KIR experiments are not counted as
source availability. KIR validation and emission still run in Go.

## Low-level foundation and high-level automatic management

The low-level surface is intended to preserve C++ distinctions one-for-one where
they affect behavior: values, references, pointers, constness, copy/move, layout,
templates and native calls. This is a design target, not a statement that the
current source frontend already expresses all of C++. Low-level does not mean
only device programming, and does not by itself require manual allocation.

[Low-level implementation priorities](low-level-work-plan.md) cover native
identity, references, pointers/layouts, classes, unions/operators and target
operations. [Native class-template specializations](cpp-native-class-templates.md)
extend direct C++ interop with structured type/value arguments and existing
automatic ownership.

The [native correspondence policy](pomeranian-target-policy.md#native-correspondence)
defines what a one-to-one mapping preserves and records the numeric and
control-flow targets. Generated C++ can pass eligible private read-only
values by `const&` while keeping source value semantics and the public
signature. See the [audit of current differences](cpp-parity-audit.md#open-native-semantics-and-abi-gaps).

[Source namespaces](cpp-namespace-declarations.md) group named functions with
qualified calls, reopening and lexical member lookup. They lower to ordinary
typed KIR functions, retaining existing automatic ownership and the scalar
freestanding profile without a runtime namespace object.
[Nested namespaces](cpp-nested-namespaces.md) add dotted reopening, nearest
ancestor function lookup and relative child/sibling paths.
[Static namespace aliases](cpp-namespace-aliases.md) shorten source scopes and
imported namespace subtrees while preserving existing functions/types/constants.
[Namespace types and constants](cpp-namespace-data.md) now group actual type
aliases and compile-time values alongside functions, including dependent array
lengths and automatically managed owning-record type aliases.

Programmers choose the memory strategy. High-level APIs can manage resources
internally and use C++ scope cleanup. Both layers require Koichiro checks.
Explicit consuming calls can end a Box lifetime. General raw allocation and
deletion are still open. See the [language policy](pomeranian-target-policy.md#c-language-foundation)
and [memory policy](memory-management.md).

[Lazy owner value flow](cpp-lazy-owners.md) also connects Box observations and
checked calls to `?:`, `&&` and `||`, with branch-aware movement and automatic
cleanup. [Owner-valued selection](cpp-owner-selection.md) additionally moves
whole boxes/owning records or constructs only the selected destination.
[Temporary owner arguments](cpp-lazy-owner-temporaries.md) also compose with
copy-value lazy expressions, checked calls and direct Box reads.
[Direct bounded observations](cpp-bounded-observations.md) add wrapper-free
temporary presence/read checks with specified evaluation and cleanup scopes.
[Read-only Box field references](cpp-record-field-references.md) preserve a
lexical observation of stable owning records. The containing root is frozen
against exclusive uses until the reference scope ends, without user lifetimes
or runtime reference counting.

[Conditional reference selection](cpp-reference-selection.md) joins matching
views and null alternatives. Stored results freeze every possible owner until
the lexical scope ends; runtime branch selection adds no allocation or counter.

[Borrowed loops](cpp-borrow-loops.md) connect these values to while/for/do bodies,
guards and posts. [Loop joins](cpp-loop-joins.md) permit temporary incoming-owner transfers when
every backedge restores availability. Local owners/views end with each body
activation, and breaks/returns retain distinct continuation states.

[Borrowed switches](cpp-borrow-switch.md) support owner observations in subjects/labels,
case-local owners/views, mutable outer borrowing and cleanup before fallthrough.
Case-body transfers use [switch ownership joins](cpp-switch-joins.md) to check
availability at each continuation.
[Returning switch cases](cpp-terminal-switch.md) may transfer whole outer owners
without adding a moved state to the continuation or weakening live-view checks.

[Direct Box field replacement](cpp-owner-field-replacement.md) prepares an incoming
whole Box, then installs it and releases the old allocation automatically, while
retaining the containing record and rejecting partial field moves.

[Mutable owning-record metadata](cpp-owned-record-metadata.md) supports ordinary
field/path assignments and compound updates, independent snapshots and inferred
record borrowing without replacing or extracting Box owners.

[Mutable Box fields](cpp-mutable-owner-fields.md) update existing record storage
through inferred call-scoped borrows, including forwarded/recursive functions,
while preserving whole-record exclusivity and rejecting const/temporary roots.

[Whole owning record spreads](cpp-record-spread.md#whole-owning-record-operands)
transfer all field owners, release overwritten owners automatically and allow
ordered metadata snapshots without exposing partial field moves.

[Read-only owner projections](cpp-owner-projections.md) connect Box fields and
independent metadata snapshots to lazy expressions and checked borrowing calls.
General native-owner joins remain separate work.

The existing [48-goal progress report](cpp-source-progress.md) mixes both layers.
Its fully supported goal rate and first-use reach rate are not a C++ one-to-one
syntax coverage metric or an overall project completion percentage. Even 100%
first-use reach leaves each partial goal's restrictions in force. The table
below reports usable scopes and their limits rather than inventing a separate
low-level or high-level percentage without a defined denominator.

The [C++/Pomeranian correspondence catalog](cpp-pomeranian-correspondence.md) now
separates the selected low-level C++ constructs/APIs from managed high-level
interfaces. Its TS-like forms do not imply JavaScript, Node.js or npm
compatibility. Rows have unequal scope and are not averaged into a language
completion percentage.

[Scalar atomic operations](cpp-atomics.md) use C++20 `std::atomic_ref` for
load, store, exchange and strong or weak compare-exchange on mutable
fixed-width integer and boolean bindings. Integer bindings also support
arithmetic and bitwise fetch operations. Atomic operations and thread and
signal fences select checked memory orders. The native lock-free guarantee and
alignment requirement can be checked in source assertions.
Hosted `Atomic<T>` handles share a native atomic scalar between tasks and
provide checked wait and notification operations.
The freestanding profile accepts local scalar operations on always-lock-free
types and audits atomic ELF objects before publication.

[Generic method callback selection](cpp-method-overload-inference.md) connects
overloaded class and extension methods to synchronous array APIs. Candidates
deduce closed types and must match specialized operands exactly; ambiguous
groups reject. Owning receivers retain their checked original storage, while
copy-value receivers retain independent snapshots.

[Floating classification](cpp-floating-classification.md) connects four native
binary32/binary64 predicates to typed `isFinite`, `isNaN`, `isInfinite` and
`signBit` calls, without JavaScript coercion or a boxed numeric runtime.
[Floating signs and neighbors](cpp-floating-neighbors.md) add `copySign`,
`nextAfter`, `nextUp` and `nextDown` at the original floating width, including
signed zeros, subnormals, finite limits and infinities.
[Floating automatic owners](cpp-floating-owners.md) connect `float32` and
`float64` to Box, bounded boxes, lexical references and shared/weak handles,
preserving their stored IEEE bit patterns through automatic lifetime operations.
[Floating tasks and channels](cpp-floating-concurrency.md) also transport these
values through asynchronous results and synchronized FIFO messages, with a
closed worker profile and automatic state cleanup.
[Checked numeric workers](cpp-numeric-workers.md) compose floating math,
checked/saturating conversion and integer arithmetic with scalar result records
passed or returned through private helper calls.
[Copied task data](cpp-task-data.md) further supports fixed-array and structural-
record arguments/results, with independent argument and join-result snapshots.

[Checked division and unary integers](cpp-integer-safe.md) provide success/value
records for division, remainder, negation and magnitude, plus saturating unary
operations. Invalid operands return before unsafe machine arithmetic, including
in the nonallocating freestanding profile.
[Checked and saturating integer conversion](cpp-integer-conversion.md) covers
all eight-by-eight integer type pairs, including independently constrained
source/destination generics, without changing ordinary wrapping casts or
existing floating-to-integer conversion.
[Mixed integer operators](cpp-integer-conversion.md#integer-operators-promotions-and-literals)
apply the C++ integral promotions, usual arithmetic conversions, literal
types and undefined-behavior rules to fixed-width operands. The [comparison functions](cpp-integer-conversion.md#comparing-without-converting)
compare mathematical values across signedness and test representability.
[Integer midpoint, GCD and LCM](cpp-integer-number-theory.md) add nonoverflowing
integer midpoint and checked nonnegative divisor/multiple results, including
signed-minimum inputs without signed absolute-value overflow.
[Checked bit ceiling and integer alignment](cpp-integer-alignment.md) add
power-of-two size rounding and offset alignment with normal failure results
for invalid boundaries and unrepresentable upward rounding.

[Floating bit transport](cpp-floating-bits.md) adds same-width float/integer/byte
`bitCast` paths and floating layout queries. Native byte order remains distinct
from explicit LE/BE wire encoding; these operations do not enable raw pointers
or general foreign layouts.

[Runtime-sized byte conversion](cpp-dynamic-bytes.md) connects owning strings
to `Array<uint8>` in both directions, retaining full byte contents and independent
storage without a compile-time length.

[Byte conversion constants](cpp-byte-constants.md) now include string/array and
explicit LE/BE integer conversions. [C linkage imports](cpp-c-linkage.md) also
allow separately compiled C implementations alongside native C++ functions.
[Native output parameters](cpp-foreign-out-results.md) can produce ordinary
integer/array return values backed by compiler-managed initialized storage.
[Status-and-output bindings](cpp-foreign-out-status.md) additionally preserve
the exact native integer or C++ boolean status in an ordinary `{status; value}` record.
[Multiple scalar outputs](cpp-foreign-out-fields.md) use source records with an
explicit native pointer order independent of source field spelling.
[Mixed buffer/scalar outputs and C++ reference outputs](cpp-foreign-output-passing.md)
use the same record interface under explicit per-field passing modes.
[Explicit native argument placement](cpp-foreign-argument-order.md) also supports
output-first, interleaved and count-before-pointer APIs without source pointer syntax.
[Borrowed array-pointer results](cpp-foreign-pointer-result.md) copy C/C++ integer
storage into fixed-array values under explicit extent and lifetime contracts.
[Scalar and optional pointer results](cpp-foreign-optional-pointer.md) additionally
support single integers and explicit nullable scalar/array lookup results.
[Read-only pointer inputs](cpp-foreign-pointer-input.md) pass scalar, optional
scalar and uncounted fixed-array snapshots to C/C++ without source raw pointers.
Explicit optional-array inputs additionally preserve absent versus present-empty
arrays for both uncounted and pointer-plus-count native APIs.
[Mutable native parameters](cpp-foreign-inout.md) can return an updated scalar
or fixed-array copy while leaving the caller's original source value intact.
[Value methods](cpp-value-methods.md) allow explicit `this` declarations and
by-value member-call syntax over supported source values, including exact
receiver/argument-type overloads, checked arities/defaults, typed method bindings
and nested callbacks.
[Collection methods](cpp-collection-methods.md) expose the existing array and
byte-string algorithms through direct calls. [Checked collection value methods](cpp-checked-value-methods.md)
also provide Map access/snapshots and array reading/editing. Updates return
independent values; the original receiver remains unchanged.
[Text value methods](cpp-text-value-methods.md) add ASCII trimming, literal-byte
splitting with explicit suffix-preserving limits and fixed/owning string-array
joining. Their contracts match the standard text module.
[ASCII and literal text transforms](cpp-text-transforms.md) provide case
conversion, one-match prefix/suffix removal and owning first/last cut records.
[Collection properties and relative access](cpp-sequence-access.md) provide
read-only array/string `.length`, Map `.size`, checked `.at` and byte-string
`.read`, with ordinary missing-value records.
[Owning sequence snapshots](cpp-sequence-snapshots.md) provide array/string
`keys()`, `values()` and first-class `{index, value}` entries. Direct builtin
indexed loops elide the intermediate snapshot after checking method dispatch.
[Checked hexadecimal conversion](cpp-text-hex.md) adds byte-string
`encodeHex()` and `decodeHex()`, also exported from `std/text`, with owning
success/value records and no partial output on malformed input.
[Checked Base64 conversion](cpp-text-base64.md) provides canonical padded
standard encoding and unpadded URL encoding with strict alphabet, padding and
unused-tail-bit checks, through methods and `std/text` functions.
These extend existing partial capabilities; they do not imply complete C/C++
header discovery, class imports or general ownership interoperability.

| Area | Source availability | Important limits |
| --- | --- | --- |
| Boolean and integers | Boolean, signed/unsigned 8/16/32/64-bit values, explicit isize/usize/uintptr widths and ILP32/LP64/LLP64 c_int/c_uint/c_long/c_ulong aliases | Nominal C++ type identity and complete ABI modeling and pointer conversions pending |
| Floating point | [Typed finite/NaN/infinity/sign-bit classification](cpp-floating-classification.md), float32/float64 literals, typed/inferred locals, parameters/results, aliases, arithmetic and comparisons, [abs/floor/ceil/trunc/round and floating min/max](cpp-floating-math.md), explicit integer-to-float and float-width conversion, [checked floating-to-integer results](cpp-floating-integer.md), defaults, callbacks, basic fixed-array/record storage and scalar C/C++ exports; [native float/integer/byte bit casts](cpp-floating-bits.md) and floating layout queries | Module constant folding, broader floating math/formatting, floating switch subjects and target FP/freestanding contracts pending |
| Complex values | [complex64/complex128](cpp-complex-values.md) construction, real/imag, signs, four arithmetic operations, equality, functions/callbacks/generic value calls, conditionals and fixed-array/record storage/updates | Imaginary literals, width conversion, complex math/formatting, dynamic collections, native/public complex ABI and freestanding FP contracts pending |
| Expressions and operators | Fixed-integer arithmetic including checkedAdd/checkedSub/checkedMul with overflow results and saturatingAdd/saturatingSub/saturatingMul with clamped results, bitwise operations, shifts, comparisons, conversions; boolean short circuit; conditional selection; unsigned bit counts, rotations, bit/byte reversal and checked power-of-two operations; [`number`/`floating` generics](cpp-numeric-generics.md) with matching-type arithmetic and comparisons; [source value-class operators](cpp-class-operators.md) with exact fixed-value signatures; [named native member-operator imports](cpp-native-operators.md) | Native infix/ADL operators, general conversions/reference results, source resource-bearing operator signatures and general numeric types pending; bit builtins currently require C++ output |
| Local variables | Typed/inferred bindings, assignment, lexical scopes, read-only const snapshots, nested array/record destructuring declarations/reassignment with fixed-array/record rest and renamed fields; reassignment to checked variable-rooted field/index paths with left-to-right selectors | No package/global initialization or general constexpr engine; default patterns and general addressable targets pending |
| Module constants | Dependency-ordered integer/boolean/byte-string evaluation and [fixed-array/record constants](cpp-aggregate-constants.md), nested values, projections, comparisons and direct array transformations; [joint type/value resolution](cpp-module-resolution.md) and [named constant imports](cpp-module-constants.md) support imported-derived array extents and defaults | No callable constants, user-defined compile-time functions or native public constant variables; expansion limits apply |
| Control flow | if/else and scalar/string switch with declaration/action initializers, while/do, three-clause for, byte-string iteration and fixed-array iteration with nested array/record patterns and optional entries() index, break/continue including [loop labels](cpp-labeled-loops.md), return, runtime assert and fail-stop trap | No block/switch labels or general iterators; traps do not unwind or recover |
| Errors and cleanup | [Hosted int64 throw/try/catch](cpp-source-errors.md), checked private void propagation, recursive effects, nested handlers, scalar loop/switch exits and automatic local-owner unwinding; [scope-exit defer](cpp-deferred-calls.md) retains independent scalar/string/complex/fixed/dynamic-array/Map/record/value-class and capture-free callable snapshots through [checked value flow](cpp-automatic-value-flow.md), invoking nonthrowing direct void calls, including concrete instantiations and copy-bounded generic callers, on normal/handled exceptional exits | No general error types, propagating value/resource/generic/callback signatures, outer-owner exceptional joins, native exception bridge, task-worker errors, finally or freestanding error/defer bounds; no resource/reference/capability or escaping bound-callable captures, indirect or throwing deferred calls |
| Functions | Named functions with [exact argument-type/arity overloads and contextual function references](cpp-compiler-migration.md#named-function-overloads), recursion, defaults, [homogeneous/generic rest parameters and dynamic-array spread calls](cpp-rest-parameters.md), void/value and positional tuple results, arrows, typed nested parameter destructuring, [value methods with exact receiver/argument-type overloads](cpp-value-methods.md), [discarded and guarded builtin/generic calls](cpp-call-statements.md) in statements and void arrows | Tuple results are positional and capped at 64 fields; no named multi-results or C++ implicit conversion/ranking; rest parameters use direct named calls, including [non-generic overload groups](cpp-rest-overloads.md), with methods still unsupported; overloaded entries and native public interfaces need separately named wrappers; [local-arrow defaults with const captures](cpp-local-defaults.md) supported; per-field defaults pending |
| Callbacks and lambdas | Native function pointers, [public callback APIs](cpp-library-callbacks.md), local arrows, optional calls, immutable local captures and scope-bound `const` aliases; [bound value methods](cpp-value-methods.md) save independent receivers; [optional captured defaults](cpp-captured-optional-defaults.md) preserve immutable environments and saved receivers; nested bound-callable composition and defaults flatten immutable environments and compose with synchronous array algorithms | Escaping/shared/mutable closure environments pending; 64 captured value parameters per lifted function |
| Fixed arrays | Postfix `T[N]` and `T[N][M]` types, [array literal spreads](cpp-array-spread.md), nested arrays, bounds checks, reads/writes, [checked value access](cpp-checked-array-access.md), copies, fixed-array concat/repeat/slice and [flat/flatMap](cpp-array-flat.md), non-mutating toReversed/withElement and [toSorted/stable toSortedBy](cpp-array-sort.md), map/reduce/reduceRight/every/some/forEach, findIndex/findLastIndex/countIf with optional callback indices, value-based includes/indexOf/lastIndexOf with optional int64 relative search starts, parameters/results, iteration and nested array/record destructuring | Rank/storage limits; algorithms accept immutable const captures and [synchronous borrowed method environments](cpp-borrowed-array-callbacks.md); general escaping callbacks remain unsupported; fixed-array algorithms do not automatically accept dynamic arrays |
| Dynamic arrays | [Independently owned Array<T>](#dynamic-array-values), [nested owning arrays and callable elements](cpp-nested-owning-arrays.md), [mixed-array flat and constant depths](cpp-dynamic-flat.md), contextual literals including ordered spread segments, length, value copies, parameters/results, conditional values, scalar/string and [concrete aggregate elements](cpp-dynamic-collections.md#aggregate-element-values), append, checked reads/writes, runtime clipped insertion/deletion/replacement with `toSpliced`, [checked pop/shift/indexed extraction](cpp-dynamic-collections.md#checked-element-extraction), snapshot iteration, [reversal/slices/value search, default value sorting and twenty typed callback operations](cpp-dynamic-collections.md) | Shared views/alias semantics, general element types, raw indexing, recursive flattening and generic source closures, public dynamic ABI and bounded allocators pending; callback nullness must be proven or guarded by a non-null fallback |
| Struct-like values | [Record spreads](cpp-record-spread.md), [static bracket keys](cpp-record-keys.md), structural records, inline types, shorthand literals, nested fields, copies, mixed array/field updates, function fields, [by-value source methods, nominal value classes and checked explicit constructors](cpp-value-methods.md), integer/boolean-leaf value equality and [native public record APIs](cpp-library-records.md) | Required constructor fields currently need unconditional outermost whole-field initialization; methods have read-only receivers; [scoped cleanup](cpp-class-destructors.md) and [single inheritance](cpp-class-inheritance.md) require scalar fields. Shared identity, runtime-selected virtual calls and callback/reference equality remain open |
| Native enums | [Scoped C++ enum identities](cpp-native-enums.md), all eight fixed integer representations, named enumerator bindings, selected Clang enum/function/class-operation discovery, explicit underlying conversions, enum switches, shared native type aliases, comparisons, private fixed-array/record snapshots, [owning enum arrays/Map values](cpp-enum-containers.md) and [ordered enum algorithms](cpp-enum-ordering.md) | Source enum declarations, unscoped enums, arbitrary enum discovery, comparison overload contracts and public native-enum ABI remain pending |
| Type aliases | Forward-resolved scalar/array/function/record aliases and aliases of nominal value classes; [function/block-local aliases](cpp-local-type-aliases.md) with enclosing constrained type parameters and lexical shadowing | Formal generic aliases, local forward references and unrestricted module/type-parameter shadowing pending; class identity is checked by the source frontend, not a new KIR/native ABI type |
| Maps | [Independently owned Map<K,V>](#map-values), [direct value methods](cpp-checked-value-methods.md), empty/entry construction and direct snapshot for-of, length, membership, checked lookup, insert/update and deletion, predicate filtering and partitioning, independently owned key/value snapshots and [paired entry snapshots/reconstruction](#associated-entry-snapshots), [checked bulk construction and right-biased merging](#bulk-construction-and-merging); integer/boolean/string and [native enum keys](cpp-enum-map-keys.md), [recursive copyable values](cpp-nested-maps.md), functions/callbacks and private aggregate storage | Native Map iterators and ordered iteration, general keys, resource-bearing values, Map index syntax, public container ABI and bounded allocators pending |
| Strings and collections | Hosted owning byte strings with literals, [compile-time module strings](cpp-string-constants.md), fixed arrays/records and array algorithms, direct calls, string callbacks and nonescaping const captures, copies, base-2-through-36 integer formatting/checked parsing, checked field/element append, concatenation, equality and byte ordering, byte length/index/slice, snapshot byte iteration, first/last search, literal first/all replacement, prefix/suffix tests and fixed-byte-array conversions through native C++ [string](cpp-library-strings.md) and array APIs; owning dynamic scalar/string arrays and hash maps | Unicode character operations, C string ABI and escaping captures, bounded allocator integration and shared growable views pending |
| Templates and generics | Named generic functions with explicit or inferred arguments, integer/comparable constraints, supported fixed/dynamic-array parameter shapes, constraint-proven copyable value loops, [concrete generic function references](cpp-generic-function-values.md), [scoped symbolic references](cpp-symbolic-function-references.md), [callbacks with constrained symbolic slots](cpp-generic-callbacks.md), [generic collection folds and sorting](cpp-generic-collections.md), [context from earlier call arguments](cpp-argument-context.md), [declared type defaults](cpp-type-parameter-defaults.md) and [source-module publication/imports](cpp-module-generics.md); KIR emits C++ templates | No general nested generic types/operations, unspecialized generic function values, native public/member generics or polymorphic recursion; unconstrained/resource-bearing loop backedges remain rejected |
| Pointers and ownership | Nullable function values, automatically owned builtin strings/dynamic arrays/Maps, and [move-only Box values and structural owner records](cpp-owned-values.md) with inferred direct-call borrowing/consumption, field read-borrows, whole-value transfers, returns and scoped cleanup; scalar Box updates infer exclusive mutable borrows; optional read-only Ref values support presence, checked reads and identity while lexical tracking prevents owner invalidation | Nested owning aggregates, owner arrays, partial field moves/writes, general resource payloads, mutable/projected/escaping references, owner loops/switches/callbacks and native/public reference ABI remain unsupported |
| Modules and C/C++ imports | Checked relative named imports between source files; [named import cpp](cpp-binding-catalog.md) with explicit catalogs, aliases, scalar/fixed-array values and trusted call-scoped const references; [Koichiro-required leaf borrow imports](cpp-verified-imports.md); [C linkage](cpp-c-linkage.md) scalar/buffer imports; C++ library exports | Selected scalar free functions and [move-only class operations](cpp-class-discovery.md) can be discovered through [Clang](cpp-header-discovery.md); general header/type/template discovery, general/class/owner verified contracts, dependency-rich headers and cross-target verification remain pending |
| Shared and weak ownership | [Immutable SharedBox<T>/WeakBox<T>](cpp-shared-boxes.md), automatic shared copies/cleanup, checked weak snapshots, identity and contextual null; scalar payloads prevent cycles structurally | No general graph payloads, shared mutation, owner aggregates/captures/generics, owner backedge joins, public owner ABI or freestanding allocation |
| Interfaces | [Structural value interfaces](cpp-interfaces.md) with [record intersections and interface extension](cpp-record-composition.md), typed methods/data, actual method dispatch, independent copies, function parameters/results, fixed arrays, nested fields and native C++ record/callback APIs | Exact shapes only; no class adaptation, implicit receiver, escaping captures, nominal/virtual inheritance or generics, type assertions, C ABI records or public record-bearing callback signatures |
| Standard library | Built-in [`std/numeric`](cpp-ordered-numeric.md) with ordered-generic `clamp` and inclusive `inRange` over eight integer types, float32/float64, byte strings and scoped native enums; [`std/text`](cpp-standard-text.md) with owning-byte and ASCII utilities; [`std/console`](cpp-console.md) with typed standard-stream input and output | Unicode semantics/case mapping, general formatting, terminal control and external package search paths pending |
| Exported ABI | Scalar executable entry and selected export c library functions, separate C-compatible header and native C++ namespace API for scalars, strings, callbacks, records and fixed arrays | Linux x86-64 [C shared packages](library-packages.md#a-shared-library-for-a-c11-project) supported. Aggregate/pointer/resource layouts, export aliases and cross-target execution pending |
| Concurrency | [Hosted Task<T>](cpp-tasks.md), [buffered Channel<T>](cpp-channels.md) and [Atomic<T>](cpp-atomics.md#shared-atomic-storage). Tasks accept copied data or synchronized handles. Channels provide FIFO send/receive/close and drain. Shared atomics provide scalar updates, wait and notification. | Closed worker graphs, copied-data results and private native composition. General shared mutation, native worker calls, arbitrary payloads, public handle ABI, unbuffered channels/select, thread pools and real-time budgets remain open. |
| Low-level targets | sizeOf/alignOf/offsetOf with staticAssert target checks; [integer/float/byte-array bitCast](cpp-floating-bits.md) and explicit LE/BE encoding/decoding | [Bounded freestanding profile](cpp-source-driver.md) available for its existing value subset; floating bit/layout operations do not enable freestanding FP; foreign/packed layouts, MMIO, total memory/work bounds and verified manual blocks pending |

TS-like `&&=`, `||=` and callback `??=` updates are lowered to checked conditional
C++ operations; they are not C++ syntax support. Likewise, source `const` is
deeply read-only in this profile, not JavaScript's binding-only const.

## Source modules

Source files can import named exported functions and typed constants from relative paths. Imports are
resolved from the importing file, checked against that file's exports, and then
linked into one checked KIR program before C++ generation:

The entry source must be provided as a file; stdin-only compilation has no
module base path and rejects source-module imports.

```ts
// math.kirsrc
export function twice(value: uint32): uint32 {
  return value * 2
}
```

```ts
// main.kirsrc
import { twice as scaleByTwo } from "./math.kirsrc"

function result(): uint32 {
  return scaleByTwo(21)
}
```

Transitive imports and diamond dependencies are supported; the same canonical
file is loaded once, while private functions remain scoped to their source
module. Import aliases are local to the importing file. Missing or private
exports, duplicate bindings, declaration conflicts and dependency cycles are
rejected before KIR is emitted. Diagnostics identify module paths relative to
the module root.

By default the entry file's directory is the module root. `--module-root` can
select a project subdirectory; canonicalized imports, including symlinks, must
remain inside that root. Each source file is limited to 1 MiB and a graph to
4 MiB, 32 import levels and 4096 declarations. There is no separate limit
on the number of modules. Repeated imports of the same canonical file
in the same package scope count once toward the byte budget. The first supported
boundary includes named function exports, function-valued exports and
[compile-time constants](cpp-module-constants.md) and
[concrete type aliases](cpp-imported-module-types.md). Dependency classes/methods and external
package imports remain unsupported. These source imports are separate from
`import cpp`, which uses explicit native binding declarations.

[Named re-exports](cpp-module-reexports.md) let an API module forward selected
functions, constants and concrete aliases with `export { Name as PublicName } from "./module"`.
Forwarding preserves the defining declaration and does not introduce a local
binding or native public wrapper.

[Local export clauses](cpp-local-module-exports.md), such as
`export { local as PublicName }`, publish existing module functions, constants or concrete type aliases
without changing their declaration or creating native wrappers. They also
publish imported values and may appear before the corresponding declaration.

`export type Name = Type` publishes a concrete structural alias. Both ordinary
named imports and `import type { Name } from "./module"` can use it in type
positions. Type-only imports require actual type exports; aliases introduce no
runtime binding or native public identity. See [imported types](cpp-imported-module-types.md)
for supported shapes and the remaining nominal/resource boundaries.

[Wildcard and type-only export clauses](cpp-star-module-exports.md) support
`export * from "./module"`, `export type * from "./module"` and
`export type { Alias }`. Explicit publications resolve star-name conflicts;
same-origin diamond exports are deduplicated.

[Default publication and imports](cpp-default-module-exports.md) support named
and anonymous functions, typed anonymous arrows and existing immutable
declarations. `import Apply, { Named } from "./module"` combines default and
named selections. Concrete default type aliases use typed export lists and
`import type`. Stars omit default.

[Namespace imports](cpp-namespace-imports.md) use `import * as API from
"./module"` for qualified public functions, constants and concrete types.
`import type * as Types from "./types"` exposes types only. Default members are
available as `API.default`; a default and namespace import may share one clause.
These are compile-time qualifiers, with no runtime namespace object.
[Namespace exports](cpp-namespace-exports.md) support `export * as Name`, nested
qualified paths, named/default forwarding and type-only namespace views.
First-class namespace values, computed access and lexical shadowing of namespace
roots remain unsupported.

[Source generic publication](cpp-module-generics.md) supports ordinary named
generic functions through direct/local/default exports, named and namespace
imports, and re-export chains. Type parameters, constraints and defining-file
defaults are preserved. Root generic declarations are source-only exports;
native C++/C clients use explicit concrete wrappers.

[Source overload groups](cpp-module-overloads.md) likewise preserve ordinary
exact-type/arity overloads across named/default/namespace imports and re-exports.
Typed callback references select a concrete candidate. Ambiguous calls and
generic/native/member groups reject. [Non-generic rest candidates](cpp-rest-overloads.md)
use fixed-slot and spread-position checks; native interfaces use concrete wrappers.

### Positional tuple results

Source functions can return heterogeneous positional tuples with TypeScript-style
tuple type syntax. Tuple literals are checked against their declared position
types; destructuring evaluates the returned expression once, and literal index
access is lowered to a typed field projection:

```ts
function lookup(id: int64): [string, boolean] {
  return ["user", id > 0]
}

function result(): int64 {
  const [name, found] = lookup(7)
  return len(name) + (found ? 1 : 0)
}
```

The checked KIR uses its structural-record value representation with stable
positional fields, so both generated C++ and KIR validation retain the element
types and order without introducing a backend-only tuple convention. Up to 64
positions are accepted. [Tuple spread and rest](cpp-tuple-spread.md) combine
copyable tuples and fixed arrays using contextual element types. Named
multi-results and runtime variable indexing remain unsupported; reads require
a constant position. [Tuple element writes](cpp-tuple-writes.md) use the same
position proof for mutable bindings and nested value paths.

[Transparent tuple aliases](cpp-tuple-aliases.md) compose with imported and
re-exported source types, arrays, records, callbacks and local generic aliases.
Trailing commas are accepted, `[T,]` expresses a singleton tuple, and `[]`
expresses an empty tuple.

### Built-in standard modules

`std/numeric`, `std/text` and `std/console` export regular source functions, checked and lowered
through the same pipeline as local functions:

```ts
import { clamp, inRange } from "std/numeric"

function result(): int64 {
  const bounded = clamp(27, 20, -5) // 20; reversed endpoints are normalized
  return inRange(bounded, -5, 20) ? bounded : 0
}
```

`clamp(value, lower, upper)` returns the value bounded by the normalized
endpoints. `inRange(value, lower, upper)` tests the normalized interval
inclusively. Both accept one exact ordered type: eight integer types,
`float32`/`float64`, byte strings or scoped native enums, with an `int64` type default.
[`ordered` generics](cpp-ordered-numeric.md) also document NaN propagation,
signed-zero preservation and constraint forwarding. Unknown `std/...` modules are
rejected rather than treated as filesystem paths. [`std/text`](cpp-standard-text.md)
provides `isEmpty`, `isBlankAscii`, `trimAsciiStart`, `trimAsciiEnd`, `trimAscii`,
`stripPrefix`, `stripSuffix`, `cut`, `cutLast`, `split`, `splitN`, `join`,
`toLowerAscii` and `toUpperAscii`.
Its strings are byte sequences: empty separators split bytes, ASCII trim removes
only bytes 9–13/32, and split limits use explicit signed-int64 rules rather than
JavaScript coercion. Joining is string-only, and case conversion changes ASCII
letters without locale rules. Explicit UTF-8 functions validate and convert
scalar values, and provide checked scalar lookup, slicing, search, splitting
and literal replacement.
Unicode case mapping and general-purpose formatting remain future work.
[UTF-8 APIs](cpp-text-utf8.md)

`std/console` writes strings, booleans and numbers to the hosted standard streams.
An output call can mix these types and prints a space between arguments. Use named imports
for `print` and `println` or a namespace import for `console.log`,
`console.warn` and `console.error`. Read stdin as bytes or byte-limited lines
with `readByte` and `readLine`. Bulk binary reads and writes use
`Array<uint8>`. Use `readAllBytes` or `readAllText` to read a complete input
with a byte limit. See [console input and output](cpp-console.md).

## Dynamic array values

```ts
type Values = Array<int64>
function sample(): int64 {
  let values: Values = [10, 20]
  const snapshot = values
  values = append(values, 30)
  const read = arrayRead(values, 1)
  const changed = arrayWrite(values, 0, 99)
  if (changed.ok) { values = changed.value }
  return arrayRead(snapshot, 0).value + read.value // 30
}
```

`Array<T>` currently supports fixed-width integers, `boolean`, float32/float64,
owning byte strings and concrete structural record/fixed-array payloads with
those recursive leaves. An explicit/contextual type allows `[]`; forward
aliases, direct parameters/results, synchronous function values and private
fixed-array/record storage compose. [Compact type boundaries](cpp-type-delimiters.md)
such as `Array<int64>=[]`, arrow results `Array<int64>=>...` and explicit calls
`Identity<Array<int64>>(items)` do not require a separating space. An uncontextualized `[1,2]`
remains the existing fixed-array literal, not an inferred dynamic array.

Every copy owns independent storage. `append(values, value, ...)` returns a new
array and supports 1..64 added elements. `arrayRead(values, index)` returns
`{ok: boolean, value: T}`; an invalid index yields `ok=false` and the default
element (zero, false, empty string or recursively defaulted aggregate). `arrayWrite(values, index, replacement)`
returns `{ok: boolean, value: Array<T>}`; an invalid index returns an unchanged,
independently owned copy with `ok=false`. Negative signed indices and oversized
signed/unsigned indices are checked before access; they do not trigger a bounds
trap. All operands, including a failed write's replacement, evaluate once in
source order. There is no reference/proxy result, including for boolean arrays.
Raw `values[index]` syntax is rejected for these arrays until an explicit error
policy is connected; it remains available for fixed arrays.

`len` borrows its operand for an O(1) size query. Checked reads also avoid copying
the backing array when later operand evaluation is known read-only; an unknown
call retains a snapshot. Whole-value `values = append(values, ...)` reuses the
owned buffer when the remaining operands neither read the old binding nor run
unknown code. This preserves independent copies such as `snapshot` above and
normal vector growth rather than copying every prefix. Other copy elimination,
parameter borrowing and general consuming expressions remain future work.

The implementation uses C++ `std::vector` and RAII with explicit hosted memory
metadata, without user allocation/release or shared reference counting. The
freestanding profile rejects allocating types even in unused functions and
zero-length fixed arrays. Ordinary scalar C/C++ exports can use dynamic arrays
privately, but public dynamic signatures are rejected: vector storage is not
silently exposed across a native or C ABI boundary.

Read-only `.length`, `toReversed`, clipped relative `slice`, `indexOf`,
`lastIndexOf` and `includes` compose with these owned values. Transformations
return independent copies; searches use ordinary typed equality, including
NaN not matching itself. Optional positions are `int64`, and extreme positions
produce clipped ranges or ordinary missing results. See the
[collection contract](cpp-dynamic-collections.md) for defaults, source-order
staging, generic wrappers and verification scope.

Concrete dynamic arrays also support snapshot `for ... of` and indexed
`.entries()` loops, independent mutable loop bindings and normal loop jumps.
`concat` combines 2..64 same-element arrays into independent storage, including
contextual literals and generic wrappers. The snapshot prevents original-array
mutation from changing the active traversal. Generic element-value loops require
an integer or `comparable` constraint; all 12 dynamic element families, including
owning byte strings, qualify. Unconstrained/resource-bearing loop backedges remain
rejected; this is not shared-view or native-iterator support.

Dynamic scalar/string arrays also support typed `map`, `flatMap`, `reduce`/`reduceRight`,
`filter`, `every`/`some`, `findIndex`/`findLastIndex`, `find`/`findLast`,
`findOr`/`findLastOr`, `countIf`, `forEach`, comparator `toSorted` and cached-key
`toSortedBy`. Immutable
nonescaping captures and optional `int64` callback indices compose. Input
snapshots, eager reduce seeds/value-search fallbacks and short-circuit traversal
are preserved. Filtering retains all matches in input order. Value search
returns an independent checked `{ok,value}` copy or an explicitly supplied
fallback, so missing is not confused with a valid zero/false/empty string.
Potentially null callbacks require an explicit proven non-null fallback;
unproven callbacks are rejected before code generation rather than trapped at
runtime. See [dynamic collections](cpp-dynamic-collections.md#typed-callback-algorithms)
for exact signatures, empty-input behavior and remaining limits.

Callback sorting is stable and non-mutating. Signed-integer comparators use bounded
index-run merging, not a C++ standard sort with user-supplied ordering. Key
callbacks run exactly once per element in original order and accept integer,
boolean or string keys, with optional original indices. Float elements require
an explicit comparison/key policy; floating keys remain unsupported. One-argument
`toSorted` uses native total ordering of an independent copy for the concrete
integer, boolean and string families; it neither coerces numbers to strings
nor silently chooses a floating NaN order. Array-valued conditionals also
support these scalar/string families, including private `Array<T>` wrappers,
with exactly one evaluated value branch and independent result storage.

`flatMap` concatenates fixed or dynamic callback-result arrays in input order,
possibly changing to another supported scalar/string element family. The
callback runs once for each input element, even if its chunk is empty; each
chunk is copied into independently owned output and released before the next
callback. This avoids an intermediate nested container and does not enable
general nested dynamic arrays or dynamic `flat`.

Shared views, Go slice backing-array aliases, general dynamic range construction,
general element shapes, public container transport, module constants and bounded
allocators are not supported yet. Checked index failure is recoverable; allocation
failure recovery is not: these generated functions remain `noexcept`, so a C++
allocation exception terminates. No allocation-exhaustion crash test is run.
This is the first usable owned-array part of the slice/view plan, not full slice
semantics. Handwritten Go comparisons therefore explicitly copy slice storage.

Dynamic arrays also accept concrete structural record and fixed-array elements
whose recursive leaves are ordinary scalar/string values. Copies own all nested
payloads; typed transformations and checked extraction compose. Aggregate
search uses recursive value equality, while ordering requires an explicit
comparator/key. Nested dynamic containers, owner/reference/callable payloads,
nominal classes and generic aggregate payloads remain unsupported. See
[aggregate array elements](cpp-dynamic-collections.md#aggregate-element-values).

The separate move-only [Box array APIs](cpp-owned-arrays.md) support concrete
numeric/boolean and [owned byte-string](cpp-string-owners.md) payloads. Their
handle transfers and checked callback contracts do not enable arbitrary nested
owner/reference aggregates in the independent-copy array model above.

## Map values

The current concrete Map surface has nineteen basic operations. This inventory is
not a completion rate for the broader Map goal or the C++ standard library.

| Operation | Result |
| --- | --- |
| `new Map<K,V>()` | Empty independently owned Map. |
| `len(table)` | `int64` entry count. |
| `mapHas(table, key)` | `boolean` presence. |
| `mapGet(table, key)` | Checked `{ok: boolean, value: V}` copy. |
| `mapGetOr(table, key, fallback)` | A copy of the present value or the supplied typed fallback, with arguments evaluated once in order. |
| `mapSet(table, key, value)` | Independently owned inserted/replaced Map. |
| `mapInsertIfAbsent(table, key, value)` | `{ok, value}` with an owning Map and a flag for insertion. |
| `mapReplace(table, key, value)` | `{ok, value}` with an owning Map and a flag for replacement. |
| `mapExchange(table, key, value)` | `{ok, previous, value}` with the owning updated Map, prior value and presence flag. |
| `mapDelete(table, key)` | Independently owned Map without that entry. |
| `mapTake(table, key)` | Checked `{ok, value, rest}` with the removed value and an independent Map without the key. A miss returns the zero value and leaves `rest` equivalent to the receiver. |
| `mapClear(table)` | An empty Map of the same type. The receiver is evaluated once without copying its entries. |
| `mapPick(table, keys)` | Independently owned Map containing the entries named by a fixed or owning key array. |
| `mapFilter(table, predicate)` | Independently owned Map with entries that pass a typed boolean predicate. |
| `mapPartition(table, predicate)` | Independent `accepted` and `rejected` Maps from a single predicate pass. |
| `mapOmit(table, keys)` | Independently owned Map excluding the entries named by a fixed or owning key array. |
| `mapKeys(table)` | Independently owned `Array<K>` snapshot. |
| `mapValues(table)` | Independently owned `Array<V>` snapshot. |
| `mapFromArrays(keys, values)` | Checked `{ok: boolean, value: Map<K,V>}` bulk construction from typed arrays. |
| `mapMerge(left, right)` | Independent same-typed Map; right-hand entries replace equal keys. |
| `mapEntries(table)` | Independent unordered `Array<{key: K, value: V}>`, preserving associations. |
| `mapFromEntries(entries)` | Independent Map from typed key/value records; last duplicate key wins. |
| `mapPairs(table)` | Independent unordered `Array<[K,V]>`, preserving key/value associations. |
| `mapFromPairs(pairs)` | Independent Map from two-element tuples. Last duplicate key wins. |

```ts
type Counts = Map<string, int64>
function sample(): int64 {
  let counts: Counts = new Map<string, int64>()
  counts = mapSet(counts, "visits", 10)
  const snapshot = counts
  counts = mapSet(counts, "visits", 20)
  const read = mapGet(counts, "visits")
  counts = mapDelete(counts, "visits")
  return mapGet(snapshot, "visits").value + read.value // 30
}
```

`Map<K,V>` is an independently owned hash table. Keys currently support
fixed-width integers, `boolean` and owning byte strings; values additionally
support float32/float64. Forward aliases, direct parameters/results, synchronous
callbacks and private record/fixed-array storage compose. The constructor is
`new Map<K,V>()` for empty storage, or `new Map<K,V>(entries)` for typed entry
initialization. `mapSet`, `mapFromArrays` and `mapFromEntries` remain available.
A constructor's type arguments may use aliases. [Compact type boundaries](cpp-type-delimiters.md)
such as `const table:Map<string,int64>=new Map<string,int64>();` do not require
a separating space. The permitted key/value shapes are unchanged.

### Associated entry snapshots

The constructor also accepts one matching `Array<{key: K, value: V}>`:

```ts
function visits(): int64 {
  let table = new Map<string, int64>([
    {key: "visits", value: 10},
    {key: "errors", value: 1},
    {key: "visits", value: 20}
  ])
  let total = 0
  for (const {key, value} of table) {
    total += value
    table = mapDelete(table, key)
  }
  return total // 21; table is now empty
}
```

Explicit constructor types provide context for empty/nonempty entry literals,
including narrow integer literals and reversed field declaration order. Existing
typed arrays must match exactly: no implicit key/value conversion or conversion
of fixed-array variables is introduced. Zero arguments construct an empty Map;
one entry-array argument constructs independent storage with last-duplicate-key
replacement. Other arities and non-entry shapes are rejected. The constructor
lowers to the existing `map-from-entries` KIR operation, so it is not a thirteenth
Map operation in the inventory above.

Direct Map `for-of` yields independent `{key,value}` records, just as explicit
`mapEntries(table)` does. The input expression runs once before the loop, even
when empty. The complete entry snapshot is made before any body executes;
replacing, inserting into or deleting from the original Map cannot affect the
active traversal. Record patterns, mutable `let` value bindings, nested loops,
labels and early return retain their ordinary checked scope/cleanup rules.
Order remains unspecified, not insertion order.

Direct `for (const [key,value] of table)` takes an owning pair snapshot.
`mapPairs(table)` and `table.pairs()` expose the same data as
`Array<[K,V]>`, suitable for storage, callbacks and reconstruction with
`mapFromPairs`. Nested value patterns and holes use ordinary tuple
destructuring rules. [Pair snapshots](cpp-map-pairs.md)

`table.entries()` yields named records for named or record-pattern loops.
To obtain ordinal indices for those records, use
`for (const [i,{key,value}] of mapEntries(table).entries())`.

```ts
function entriesExample(): Map<string, int64> {
  const entries: Array<{key: string, value: int64}> = [
    {key: "visits", value: 10},
    {key: "errors", value: 1},
    {key: "visits", value: 20}
  ]
  const table = mapFromEntries(entries)
  const snapshot = mapEntries(table)
  return mapFromEntries(snapshot) // visits: 20, errors: 1
}
```

`mapEntries` copies each key together with its associated value into an ordinary
`Array<{key: K, value: V}>`. Snapshot order is unspecified. `mapFromEntries`
accepts a concrete dynamic array of records containing exactly `key` and
`value`, in either source declaration order. The existing Map key/value type
rules apply; fixed-array literals require an explicit `Array` context. No
builtin type arguments are accepted. Empty input constructs an empty Map;
duplicates are processed in array order, with the last value winning. The
unary input is evaluated once even when empty. Changing either input or output
afterward cannot affect the other, including owned strings.

These snapshots compose with array callbacks and `for (const {key, value} of
snapshot)`; deleting from the original Map while traversing a snapshot is safe.
Unlike separate `mapKeys`/`mapValues` results, entries retain associations.
They are copies, not native Map iterators, views, insertion-order guarantees or
new public ABI types. Snapshot copying is O(n) plus payload-copy cost;
construction uses a single output table and expected O(n) insertion work, not a
worst-case real-time bound. Both are hosted allocating operations with automatic
cleanup; they do not recover from allocation failure.

### Bulk construction and merging

```ts
function counts(): Map<string, int64> {
  const keys: Array<string> = ["visits", "errors", "visits"]
  const values: Array<int64> = [10, 1, 20]
  const built = mapFromArrays(keys, values)
  if (!built.ok) { return new Map<string, int64>() }
  let updates = new Map<string, int64>()
  updates = mapSet(updates, "errors", 2)
  return mapMerge(built.value, updates) // visits: 20, errors: 2
}
```

`mapFromArrays` accepts two concrete `Array<K>` / `Array<V>` values. Their
element types determine the same key/value profile as `Map<K,V>`; no explicit
type arguments or implicit conversion of fixed arrays are accepted. Equal
lengths succeed, including two empty arrays. Unequal lengths return
`{ok:false,value:emptyMap}`: neither truncation nor a partial table is returned.
Duplicate keys are visited in array order, with the last value winning. The
result owns its keys and values independently of both arrays.

`mapMerge` accepts two Maps of exactly the same concrete type. Both inputs
remain unchanged, including when they are the same value. Entries present in
the right Map replace equal keys in the left Map; all other entries remain.
The output remains unordered. Each operation evaluates both operands once,
left to right, even for an empty input or length mismatch. These operations
compose with ordinary functions, callbacks, modules and discarded calls.

Construction inserts into one output table in a single pass, avoiding the need
to express repeated `mapSet` calls. Eligible self-assigning `mapSet` loops
already reuse table storage; this is not a claim that all previous population
loops copied a growing Map. Structurally read-only later operands permit
borrowing the key array; an effectful later
operand instead requires its pre-effect value snapshot. The value array is
borrowed for construction. Merge normally copies the left Map once and borrows
the right Map; it never copies the whole growing output per insertion.
`table = mapMerge(table, other)` can reuse the left storage when `other` cannot
observe the old `table` or invoke unknown code. Self-merge does not use that
shortcut. Hashing has expected linear bulk cost, not a worst-case bound;
strings and output tables can allocate. Storage is released automatically.

These are hosted APIs, not bounded/freestanding allocation, recoverable
allocation failure, ordered-map or native iterator support. The checked result
reports only a length mismatch, not memory exhaustion. Separate `mapKeys` and
`mapValues` snapshots are not an index-paired input to `mapFromArrays`; build
associated value arrays by looking up each key if reconstructing a table.

`len(map)` reports the entry count. `mapHas(map,key)` returns a boolean;
`mapGet(map,key)` returns `{ok: boolean, value: V}`. Absence yields `ok=false`
and zero, false or an empty string; lookup never inserts. String keys compare
all bytes, including embedded NUL. `mapSet(map,key,value)` returns a Map with
that entry inserted or replaced. `mapDelete(map,key)` returns a Map without
the entry; an absent key is an ordinary no-op. Both leave their input unchanged.
Assignment and argument passing have deep value-copy semantics, unlike Go map
assignment. No references or iterators into the table escape.

Operands evaluate once in source order. Length and pure-key lookups/contains
borrow storage instead of copying it. Unknown later calls retain an owning
snapshot. Whole-value `map = mapSet(map,...)` and `map = mapDelete(map,...)`
reuse the owned table only when later operands cannot observe the old binding
or run unknown code. A stored snapshot remains independent; expressions such
as `map = mapSet(map, len(map), mapGet(map, oldKey).value)` retain the necessary
copy. This optimization does not change source semantics.

Storage is C++ `std::unordered_map` with RAII, explicit hosted-memory metadata
and no user allocation/release. Hash lookup/update has average constant-time
complexity, not a worst-case real-time guarantee. Freestanding output rejects
these types even in unused/nested signatures. Scalar C/C++ exports may use Maps
privately; public Map signatures, including nested containers and callbacks,
are rejected until an explicit ABI contract is supported.

Native iterator/reference APIs, deterministic/insertion ordering,
floating/aggregate keys, resource-bearing values, member/index syntax,
shared views, module constants,
public container transport and bounded allocators remain pending. Allocation
failure is not recoverable yet: generated functions remain `noexcept`, so a
C++ allocation exception terminates. No exhaustion/crash test is executed.
This is a usable partial Map implementation, not full Go map semantics.

[Owning Map values](cpp-map-values.md) extend the existing scalar value
profile to copyable records, arrays and capture-free functions, with
independent lookup/update/snapshot results and generic value proofs.
[Recursive Map storage](cpp-nested-maps.md) also supports Map-bearing owning
arrays, nested Maps and generic records, preserving the same copy rules.

## Key and value snapshots

`mapKeys(table)` returns `Array<K>` and `mapValues(table)` returns `Array<V>`.
Each evaluates the input once and copies an independently owned snapshot,
including owning strings and raw floating values. Empty maps return empty
arrays. Values may repeat; only keys are unique. Later replacement/deletion in
the Map does not change an earlier array, and array updates do not modify the
Map. Both operations compose with existing array transformations, callbacks,
scoped iteration and checked reads/writes.

```ts
function drain():int64 {
  let counts = new Map<string,int64>();
  counts = mapSet(counts, "first", 7);
  counts = mapSet(counts, "second", 11);
  let total = 0;
  for (const key of toSorted(mapKeys(counts))) {
    total += mapGet(counts, key).value;
    counts = mapDelete(counts, key);
  }
  return total;
}
```

Snapshot order is **unspecified**, not insertion order. The two functions do
not provide index-paired key/value arrays; use keys plus `mapGet`, as above,
when the association matters. Sort explicitly when order affects program
behavior. Default `toSorted` handles supported key types and integer/boolean/
string/native enum values; floating values require an explicit comparator or sort key.
No references, iterators or native boolean proxies escape.

Each extraction takes O(n) element copies and output storage, with additional
per-string copy costs. It borrows the input for the duration of the extraction
and releases the owning result automatically. It does not add shared views,
lazy iterators, ordered maps, public container ABI or bounded/recoverable
allocation. No builtin type arguments or extra operands are accepted; normal
declared functions retain lookup precedence over builtin names.

Supported Map calls may also appear as discarded statements, expression-bodied
void arrows and guarded calls. Discarding `mapSet` or `mapDelete` does not mutate
the original Map: assign the returned value when the change is needed. Effects
and automatic cleanup still occur, and existing owner/borrow checks apply.

## Floating-point values

```ts
type Real = float64
function average(a: Real, b: Real): Real {
  const sum = a + b
  return sum / 2.0
}
function scaled(value: int64): float32 {
  let out: float32 = float32(value)
  out *= .25
  return out
}
```

`float32` and `float64` lower to IEEE binary32 `float` and binary64 `double`.
The generated implementation checks the representation and rejects
`-ffast-math`/`-ffinite-math-only`. The supported host profile assumes the default
round-to-nearest environment, masked FP exceptions and gradual underflow;
foreign code must not change the rounding mode, enable exception traps or
flush subnormal values to zero. Freestanding output rejects floating values
until target FP contracts are available.

Decimal literals accept decimal points, exponents and digit separators between
digits (`.5`, `1.`, `1_000.2_5e-2`). An uncontextualized floating literal defaults
to float64; a numeric literal in a float32 parameter or binding is checked at
that width. Signed zero is preserved. Literal overflow and nonzero literal
underflow to zero are diagnostics; representable subnormals are accepted.
Explicit NaN/Infinity names and hexadecimal floating literals are not source
features. KIR carries checked decimal text; C++ emission uses an exact rounded
hexadecimal value, rather than relying on a second decimal conversion.

`+`, `-`, `*`, `/`, unary `+`/`-`, comparisons and local compound updates work.
Each arithmetic operation materializes a result at its declared width, preventing
implicit fused multiply/add contraction across source operations. This initial
implementation uses a volatile result boundary; optimizing that boundary while
preserving rounding is separate work. No execution-speed benchmark is claimed.
Division by zero, arithmetic overflow and invalid arithmetic produce normal
IEEE infinity/NaN results under the supported environment, not integer-style
traps. NaN payload/sign propagation is not specified. NaN is unequal to every
value including itself; ordered comparisons with NaN are false. This also
applies to a variable compared with itself.

There is no implicit mixing of typed integer/float values or float32/float64
variables. Use `float32(value)` or `float64(value)` explicitly. Integer-to-float
conversion can lose precision; float64-to-float32 conversion rounds with
specified IEEE nearest overflow to infinity, including the boundary above
the maximum finite float32 value. [Checked float-to-integer conversion](cpp-floating-integer.md)
uses `tryInteger<T>(value)` with an ordinary `{ok:boolean,value:T}` result;
direct floating-to-integer casts remain rejected rather than exposing C++
out-of-range conversion behavior.

Basic fixed-array/record reads, copies and arithmetic element/field updates,
typed synchronous callbacks and ordinary conditional selection compose with
floating values. [Typed numeric utilities](cpp-floating-math.md) add
abs/floor/ceil/trunc/round and variadic floating min/max with explicit NaN,
signed-zero and ordered-evaluation behavior. Aggregate equality, integer
bit/count/checked arithmetic builtins and module-constant evaluation are not
extended by these floating APIs. Scalar executable printing uses 9 significant digits for float32
and 17 for float64; formatting itself is not a source-library API.

[Optional statement terminators](cpp-compiler-migration.md#optional-statement-terminators)
allow semicolon omission at newline, closing-brace and EOF boundaries, including
type aliases, module constants, record type members and named C++ imports.
Multiline expressions retain their continuation; for/conditional header
separators remain explicit.

Fixed-array repetition counts, slice endpoints and flatten depth accept
[named constants and pure constant expressions](cpp-constant-bounds.md).
Fixed-array type extents and `stringToBytes` lengths use the same evaluator,
including arithmetic, string/aggregate projections and forward module constants.
Runtime-dependent shapes and compile-time user-function execution remain unsupported.

[`toSpliced`](cpp-array-copy.md#fixed-shape-insertion-removal-and-range-replacement)
adds fixed-shape insertion, deletion and range replacement with constant bounds,
ordered value snapshots and preserved element types. It also supports module
constants and bounded freestanding values; it does not introduce dynamic arrays.

[Checked predicate searches](cpp-array-algorithms.md#checked-value-searches-and-explicit-fallbacks)
return an independent element through `find`/`findLast` (`{ok, value}`) or
`findOr`/`findLastOr` (explicit, eagerly evaluated fallback), including owning
strings, mixed aggregates and function-pointer elements.

Native mutable `std::span` APIs have [copy-in/copy-out adapters](cpp-foreign-inout.md)
for dynamic and fixed extents. Source callers pass and receive ordinary fixed
arrays, including boolean and nested owning-string arrays; no span or mutable
borrow escapes into source code. Native noescape/nonthrowing behavior remains
an explicit trusted contract.

All seven mutable-parameter adapters also support explicit `-status` result
modes. They return `{status, value}` with the exact native integer or C++ boolean code and
the final initialized snapshot, including partial writes on error codes.
C pointer/buffer and C++ reference/span boundaries keep their own exact type
constraints; no implicit success convention or native record ABI is introduced.

C++ mutable/output adapters also accept exact native `bool` through pointer,
reference, fixed-array and span parameters. Source `boolean` values and arrays
retain their ordinary value semantics; original inputs stay unchanged and
unwritten outputs start at `false`. Mixed integer/boolean field outputs and
boolean statuses compose without integer coercion or a packed representation.
A `false` status does not suppress native writes. C linkage remains limited to
fixed-width integer mutable/output storage and integer statuses; these adapters
do not introduce source raw pointers, general C `_Bool` binding or automatic
header discovery.

Explicit reference fields in [mixed native outputs](cpp-foreign-output-passing.md)
also accept exact `std::string&`. The compiler supplies independent empty owning
strings, returns all updates as ordinary source values and releases storage
automatically. Multiple strings, boolean/integer status, scalars and fixed
buffers can share an output record. This is neither character-pointer transfer
nor a byte-capacity guarantee; strings remain hosted values and cannot use
C linkage or default pointer/buffer output passing.

[Checked arithmetic and integer-parsing results](cpp-result-constants.md) also
fold into typed constant records. Their flags and values compose with named
array extents and freestanding configuration without runtime initialization.

The fixed plan has 48 goals: 2 complete, 46 partially connected, none pending.
The complete rate is 4.2%; including partial goals gives 100.0%. Every goal has
a first usable scope, not a complete implementation. These are plan
checklist rates, not percentages of the C++ standard, supported C++ libraries,
arbitrary programs, implementation effort or the compiler's C++ rewrite.
See the [evidence-linked catalog](cpp-source-progress.md),
[detailed source semantics](cpp-compiler-migration.md) and
[executed verification results](koichiro-compiler-verification.md).

[Switch ownership joins](cpp-switch-joins.md) allow consume/reinitialize case bodies,
including conditional breaks and fallthrough with checked continuation states.

[Restoring loop joins](cpp-loop-joins.md) connect incoming-owner transfers to
while/for/do bodies with checked normal/continue backedges and break exits.

[Shared/weak control lifetimes](cpp-shared-controls.md) support reassigned aliases,
weak expiration and automatic cleanup in loops and switches.

[Native C++ owners in control flow](cpp-native-controls.md) support imported
constructors/methods, move/restoration, automatic destruction and private value
wrappers in loops and switches.

[Stable owner argument sequencing](cpp-owner-arguments.md) composes existing
Box/record/native/bounded owner variables with independent stateful value
arguments while preserving borrow/consume modes and alias checks.

[Ordered Box field arguments](cpp-field-arguments.md) allow readonly/mutable
field borrows with independent stateful values, retaining whole-record
exclusivity and rejecting partial transfers.

[Checked bounded snapshots](cpp-bounded-snapshots.md) let stable owner and Box
field calls consume copied observations of bounded temporaries, releasing slots
before later operands and callees.

[Concrete owners in closed generic calls](cpp-generic-owners.md) combine fixed
resource types with copied type arguments and ordered values, preserving
field borrows, transfers and copy isolation.

[Owner-taking bounded factories](cpp-owner-factories.md) extend checked snapshot
receivers to stable resource arguments and closed generic instantiations, while
retaining alias restrictions and capacity-dependent allocation behavior.

[Native-backed factories](cpp-native-factories.md) use stable C++ objects to
produce Box, owning-record or checked bounded results through lazy selections
and mixed calls, preserving inferred borrows, mutation and consumption.

[Native C++ owner selection](cpp-native-selection.md) transfers whole C++
objects through conditional results, selected constructors/factories, closed
generic calls and replacement, with inferred consumption and branch joins.

[Native temporary call arguments](cpp-native-arguments.md) retain constructed
or selected native objects through checked readonly/mutable/consuming calls,
including nested factories, lazy values and bounded snapshots.

[Temporary owner call arguments](cpp-owner-temporaries.md) extend checked
Box/record/bounded/native calls to independent constructors, selected owners
and nested factories. Scalar Box snapshots end temporary lifetimes before
later operands, while owner arguments remain alive through invocation.

[Temporary record field borrows](cpp-temporary-fields.md) retain entire
independent records through checked readonly/mutable calls, including selections,
closed generic values and native/bounded factories. Partial transfers and
escaping field references remain excluded.

[Temporary record field extraction](cpp-field-extraction.md) moves a scalar
Box into a binding, return, consuming call, selection or replacement while
automatically releasing the temporary record's remaining fields. Named-record
partial moves and escaping field references remain excluded.

[Tuple spread and rest](cpp-tuple-spread.md) support contextually typed
concatenation, once-only segment evaluation, copyable positional rest
bindings and assignments, and empty tuple aliases.

[Tuple sequence operations](cpp-tuple-sequences.md) add length for all tuples,
uniform `.toArray()` conversion and direct `for...of` snapshots. Converted
arrays retain the existing checked indexing and collection APIs.

[Tuple value transforms](cpp-tuple-transforms.md) add `slice`, `concat`,
`toReversed` and `withElement` with static heterogeneous result types and
independent value snapshots.

[Tuple constants and constant positions](cpp-tuple-constants.md) support
compile-time tuple operations, pure-expression read/write positions and
tuple-derived fixed-array extents within the shared constant budgets.

[Floating module constants](cpp-floating-constants.md) add binary32/binary64
evaluation, exact bit transport and composition with fixed aggregates and tuples.

[Move-only Box arrays](cpp-owned-arrays.md) connect automatic vector/element
ownership to inferred borrowing, checked access, transforms and source modules.

Native [receiver qualifiers](cpp-native-receivers.md) preserve `&`/`&&` member
signatures, inferred consuming calls and header-discovered overload selection.

[Native owner-valued results](cpp-native-owner-results.md) connect C++ factories,
static methods and instance value results to automatic inline owners.

[Native object reference arguments](cpp-native-object-arguments.md) preserve
class identity and infer readonly/mutable borrowing through native calls.
[Compiler architecture](compiler-architecture.md) records the phase, adapter,
contract and runtime responsibilities used to maintain these capabilities.

[Consuming native class arguments](cpp-native-consuming-arguments.md) connect
by-value and rvalue-reference native signatures to inferred source consumption.

## Public nested native classes

[Public nested classes and class aliases](cpp-native-nested-classes.md) can be
selected through existing header discovery. Constructors, members, static
factories and nested scoped enum aliases retain canonical C++ identity and
ancestor access. This expands ordinary native interop without adding a runtime
alias representation or source inheritance/class-template discovery.

## Explicit native member templates

[Native member template bindings](cpp-native-member-templates.md) select concrete
specializations through existing import catalogs. Named imports keep the same
source spelling, inferred ownership and automatic cleanup. This connects native
instantiation and exact member signatures without introducing runtime generic
wrappers or claiming automatic template-header discovery.

## Deferred constructor effects

[Deferred constructor calls](cpp-constructor-defer.md) compose lexical cleanup
with first field initialization, braced switch fallthrough, local loops and
fresh-owner scalar snapshots. Existing definite initialization and capture
profiles remain in force.

## Switch effects in initialization leaves

[Constructor switch effects](cpp-constructor-switch-effects.md) retain optional
defaults, local mutation, loop jumps and deferred cleanup inside initialization
helpers while preserving the existing definite-field-initialization rules.

## Handled errors in constructor initialization

[Constructor try/catch effects](cpp-constructor-catch.md) support local recovery,
mutable catch codes, nested rethrows, loop jumps and lexical cleanup before
required field assignments. Existing exceptional-owner and capture limits stay
in force.

## Field initialization through recovery

[Constructor try/catch field joins](cpp-constructor-try-fields.md) initialize
matching fresh field sets on successful protected and handler paths, retain
incoming writes across errors and keep partial protected values out of handler
scope. Throwing-only protected arms can recover through complete handlers.
Successful conditional arms opposite mandatory throws may initialize fresh
fields before subsequent protected work, retaining branch scopes and cleanup.
Error-only guards may also initialize fresh fields before throwing. Those
values unwind without becoming handler inputs; updates to incoming initialized
fields survive recovery. See the
[abandoned-initialization example](../examples/constructor-abandoned/main.kirsrc).

Native [string argument categories](cpp-native-strings.md#native-rvalue-and-view-reference-arguments)
include mutable/const rvalue strings and const-reference string views. All use
independent owning snapshots and retain source value semantics. See the
[argument verification](verification/native-string-arguments.md).

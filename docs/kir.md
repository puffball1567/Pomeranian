# Kinmokusei intermediate representation (KIR)

KIR is the versioned, backend-neutral boundary between checked source semantics
and generated Go or C++. Its Go package is `github.com/puffball1567/pomeranian/kir`; the directory name
is intentionally the short, product-neutral `kir` so backend code does not
depend on a future command or repository name.

The first implemented path is:

```text
checked fixed-width Go source
  -> freestanding semantic inventory
  -> KIR version 2
     -> Go source
     -> C++20 source -> freestanding object
```

Both emitters consume a validated `kir.Module`. They do not read the Go AST.
Encoding is deterministic and SHA-256-bound in `profile.json`; malformed
versions, duplicate functions, unresolved variables/calls, incompatible types,
undeclared intrinsics, invalid control flow, and missing entry functions fail
before code generation.

## Record layout encoding

KIR v2 readers accept inline `record:` JSON layouts. Large nested layouts
can use the prefix `record:!` followed by sorted fields. Each field is
`name:byteCount:type`, where the length counts the UTF-8 bytes of the type
alone. The following field starts immediately after those bytes. This
avoids escaping the same string again at every nesting level.

The optional module array `recordTypes` stores complete record layouts.
The optional `types` array also shares large compound types such as arrays
and maps of records. A whole type position can use `record:#0` or `type:#0`
to select the first entry of its table. This includes function results,
parameters, statement and expression types, and expression type arguments.
Indices use canonical unsigned decimal notation. Definitions contain
complete types. The decoder resolves references before semantic validation,
and the encoder assigns indices in traversal order without modifying the
module.

Use a matching frontend and driver when emitting these layouts. Older
readers that only accept inline JSON cannot decode the extension.
See [nested record measurements](verification/record-storage-and-conversions.md).

The source frontend's serialized KIR can be at most 64 MiB by default.
Use `-max-kir-mib` or the project setting `maxKirMiB` to select a limit from
1 through 256 MiB. A value of zero selects the default. The compiler stops
the frontend and reports the configured limit if the output exceeds it.
This budget measures serialized output. Type validation and the C++ build
have separate costs.

## C++ local aliases

A scalar, native struct or fixed array `declare` can carry `cppAlias` with value
`lvalue`, `rvalue` or `pointer`. Its initializer must select live storage
of the exact type. `readOnly` describes the referenced object or pointee.
Pointer declarations have a fixed address. The frontend checks the literal
zero index before lowering each access to the underlying lvalue, which the
C++ emitter renders as a dereference.

A private scalar, native struct or fixed array parameter may carry `cppAlias` of
`lvalue`, `const-lvalue`, `rvalue`, `const-rvalue`, `pointer` or `const-pointer`.
Its type names the underlying object. The ownership field remains `value`
because no owner changes hands.

A storage binding in a declaration or call supplies a variable of known
mutability, optionally followed by `native-struct-read`, `array-index` and
`native-struct-array-read` steps. Each array step requires an integer index
and a nonempty dimension. The validator checks literal indices. Runtime
indices are evaluated and checked once, from the root outwards. A dynamic
call operand binds the selected lvalue before evaluating the next operand.
This preserves its address if a later argument changes the index.

For a direct call, the `rvalue` and `const-rvalue` modes encode the
category conversion of a storage argument. The frontend requires an
explicit `move` in source and the emitter applies the cast at the call.
The named parameter is an lvalue inside the function.

These two modes and `const-lvalue` also accept exact temporary values
from `constant`, `binary`, `unary`, `convert`, `call`, `array-new` and `native-struct-new`.
Ordered calls materialize these values before evaluating later operands.
A local `lvalue` declaration with `readOnly` or an `rvalue` declaration
may also bind an exact temporary of one of these kinds. For a local
binding, the lifetime lasts through the enclosing block. A scalar
materializes at the declared width. Plain structs and fixed array
values bind directly.

A chain of `native-struct-read`, `native-struct-array-read` and
`native-struct-array-ref` projections can start at a temporary native
struct for local references and direct reference arguments. The last
operation selects inline array storage. For a direct call it accepts
`const-c-array-ref`, `c-array-rvalue` and `const-c-array-rvalue`. A scalar
or struct subobject accepts `const-lvalue`, `rvalue` and `const-rvalue`.

The emitter initializes the complete struct before checking any subscripts.
A local binding retains the struct through the enclosing block. For a call,
each operand has separate storage inside the call expression. Even a
constant field path retains its receiver. A reference selects the subobject
before the next operand runs, preserving the address and array shape.
The receiver and each index are evaluated once. A projection through
`std::array::operator[]` cannot extend a temporary. Pointers require
existing storage throughout.

The emitter takes the address of the selected object for pointer parameters and
dereferences the parameter inside the callee. Read-only parameters cannot
be written or passed to mutable aliases. Value parameters retain their
snapshots across a nested call that updates storage. Returning a borrowed
plain struct or fixed array by value constructs an independent result.

Fixed arrays require a scalar or native struct leaf. A chain of
`array-index` steps may select a whole row of nested `std::array` storage.
A native struct stores inline C arrays. A fully indexed element uses
`native-struct-array-read`. A whole field or a row uses
`native-struct-array-ref` with the member name, a storage receiver and
zero or more integer indices. The result type is the exact nonempty
array shape remaining after these indices.

C array declarations carry `c-array-ref`, `c-array-rvalue` or
`c-array-pointer` and use `readOnly` for const storage. Parameters also
admit the three corresponding `const-` modes. An rvalue array reference
preserves the array extent. Binding an existing row requires `move`.
An inline row of a temporary native struct binds directly.
An array literal cannot supply this storage. The validator tracks representation through
each binding and subscript. Only matching alias operands can take an
inline array as storage. No implicit copy, decay or reinterpretation as
`std::array` is allowed. A checked `array-len` on an indexed row evaluates
the indices without materializing a row value.

For hosted C++ output, a fixed array alias parameter can trigger an
`@invalidates()` contract on the definition. The emitter restricts this
to operations on plain fixed storage and direct calls to functions
meeting the same criteria. Indirect calls, recursive cycles, managed
storage and unrecognized operations exclude the function. The array
access helpers declare the same property. Koichiro checks the bodies
against the generated contracts.

Both forms require the C++ backend and file-wide Koichiro reference checks.
See [references and pointers](cpp-local-aliases.md).

## Frontend connection and delivery boundary

Kinmokusei is the intended source-language consumer. The established input
adapter reads checked Go. A separate initial integration module now connects
actual Kinmokusei source through its existing parser/type checker directly to
KIR without intermediate Go emission. Its accepted shapes differ from the
checked-Go adapter and it is not integrated into the frontend's normal CLI.
See [kinmokusei-frontend-bridge.md](kinmokusei-frontend-bridge.md) for the explicit
development launcher, internal-API dependency and executable evidence.
The bridge now also connects all thirteen integer identifier update forms
(eleven compound assignments and increment/decrement) across the eight builtin
fixed-width integer types; this is separate from the older checked-Go support.
Local fixed-width/boolean `const` bindings now distinguish exact typed constant
folding from once-evaluated runtime snapshots. See the bridge's separate evidence
and boundaries; default machine-width constants remain outside that connection.
Nonconstant untyped shift expressions also receive fixed-width context from
their consumer or a typed peer, while preserving independent shift-count types.
Cases that actually require default machine-width `int` remain unconnected.
The direct bridge connects scalar while, three-clause for, fixed-width integer
range and value switch, including unlabeled break/continue. Loop-carried
ownership, labeled jumps, collection/iterator range and strict iteration/WCET
bounds remain separate work; the checked-Go adapter's for/switch AST is not connected.

Using Kinmokusei source requires a frontend connection that maps its checked
types, resolved bindings, functions, control flow and language-specific features
into `kir.Module`. The initial bridge reuses existing parsing/type-checking;
the bridge must not reconstruct semantics from source spellings or emit target
text without KIR validation. Source features outside KIR's current model need
new representations/lowering rules, or explicit diagnostics. C++-only features
also need their documented Go fallback or backend restriction.

End-to-end acceptance must start from actual Kinmokusei source and run each
claimed target, with independent observable-result and native-safety checks.
Neither a Go-to-KIR fixture nor a directly constructed KIR module satisfies
that connection gate; the new `.km` fixture establishes only its tested slice.
Report frontend connection, KIR/backend shape support,
and legacy Go-to-Nim syntax progress separately. The bridge is required for a
usable Kinmokusei toolchain, not an optional finishing step.

## Retained C output route and build-time requirement

Output priority is **C++ ≳ Go > Nim-backed C > optional Nim-backed JS**.
C++ and Go share the highest-priority implementation work; C++ wins close
tradeoffs because Go already has a usable frontend pipeline. The existing
Kinmokusei-to-Go pipeline may remain in service until KIR-to-Go has sufficient
compatibility. Replacing it is not a prerequisite for delivering C++ support.
Shared semantics must continue to be implemented and tested on both KIR targets.

The Nim-backed C route is required, using the existing translator as below.
`KIR -> Go -> Nim -> JS` is only an optional by-product, not a release gate:
native ownership, ABI and runtime support must not be assumed to work under
Nim's JS backend. Lower-priority paths must not complicate the core targets.

The intended C route is **KIR -> Go source -> existing Go-to-Nim translator
-> Nim -> C**, alongside the direct **KIR -> C++** route. Retain the existing
Go-to-Nim implementation and its memory-policy checks; a new direct KIR-to-Nim
backend is not required. The stages exist separately, but this end-to-end KIR
C route is a design target, not yet an integrated or equivalence-tested backend.
Generated Go must remain within the translator's supported shapes; neither
individual backend support nor KIR Go emission alone proves that composition.
The existing narrower Direct-C backend is a separate route, not this Nim route.

Only the selected output route should run. C++ builds must not invoke Go-to-Nim
or Nim. Intermediate Go is source input to the translator; it does not require
compiling a Go executable. Additional lowering, checking, and native compilation
still have costs: measure stage times and end-to-end cold builds separately
from incremental builds before making latency claims. No competitive-build-time
claim is currently established. Avoid redundant parsing/checking where reuse is
sound, without bypassing semantic validation.

Direct-C++ now selects checked Go-to-KIR preparation without calling the Nim
source emitter or launching Nim. Shared parsing, type checking, source/ownership
audits, target work checks, and ABI validation remain; the route must additionally
pass KIR validation before returning artifacts. `CompileDir`, Nim-backed builds,
and the legacy Direct-C path retain the existing Nim preparation by default.
This is not yet a general backend-independent frontend or the composed C route.

Direct-C++ profile reports record `sourcePreparation: "checked-go-to-kir"`
and omit `nimTarget`; `nativeBackend: "direct-cpp"` identifies native emission.
Tests compare eleven existing fixtures' KIR/IR/ABI artifacts and common report
fields across both preparation routes. A separate benchmark measures fresh
preparation with warm filesystem caches, not full native build time; see
[verification-results.md](verification-results.md#k2f-direct-c-source-preparation).

Task-created temporary artifacts must be cleaned after verification, including
failure paths. Persistent caches must be an explicit user choice with bounded
storage and a clear cleanup policy, not a prerequisite for usable builds. Report
cache state with timing results; benchmark performance without persistent caches
as well as any explicitly enabled reuse. This is a design requirement for the
composed route, not a claim that all existing toolchain caches are already managed.

## Execution-efficiency design requirement

C++-class execution efficiency is a design constraint, not merely a future
optimization task. Generated C++ must retain a credible path to performance
close to equivalent handwritten C++ using the same algorithm and comparable
memory layout/allocation policy. This is a target to verify, not a claim that
the current implementation has already achieved measured parity.

[Zero-cost abstraction](api-performance.md) is a design goal for high-level
APIs implemented over low-level operations. The review compares the generated
implementation with handwritten C++ of the same semantics and checks for
avoidable work in the optimized artifact. Record measured costs and remeasure
after changes before declaring an optimization effective.

Ownership inference and safety analysis should be resolved at compile time
where provable. Ordinary values must not acquire mandatory heap boxing,
reference counting, or dynamic ownership-graph analysis when a high-level API manages
its resources internally. Each new representation must justify allocation,
copying, indirection, dispatch, reference-counting, and cleanup costs required
by its semantics. Proven borrowing and transfers should preserve native
reference/move/value representations. Preserve safety and the observable
results of each supported native operation.

When a simpler native representation is valid but the implementation does not
yet use it, record the limitation and measure its impact rather than presenting
it as inherent language overhead. A representation that structurally prevents
C++-class efficiency must be revisited at design review; emitting C++ text is
not sufficient. Comparative release-mode runtime/memory/latency measurements,
compiler-time scaling, and sanitizer verification remain distinct evidence.
See [memory-management.md](memory-management.md#performance-boundary-of-automatic-management).

## C native struct types

A native struct type may name a struct declared by an imported C header:

```text
native-struct:NAME:c=HEX:[{"name":"tag","type":"u8"},...]
```

`HEX` is the lowercase hexadecimal form of the canonical JSON object
`{"header":H,"symbol":S,"bitWidths":[...]}`. `header` is the generated
adapter header that includes the C header, and `symbol` is the C++ spelling
of the C type at global scope. `bitWidths` is omitted when no member is a
bit-field; otherwise it has one entry per member, zero for an ordinary member,
and at least one nonzero entry. A nonzero width requires an integer or `bool`
member and cannot exceed the member's bit width. The `c=` segment cannot be
combined with `align=`. Members appear in C declaration order and use the
ordinary native struct member rules. The header binding is part of the type
identity.

The descriptor carries no offsets. The C++ emitter uses `::S` from the header
instead of emitting a definition, so the target compiler supplies the
layout. Such a type may cross a `c-function` adapter by value. The validator
rejects offset queries, references and array operations on bit-field members,
and compound updates of a bit-field unless the receiver is a named path and
the operand is a constant or a named path. A C ABI export cannot use a C
native struct. The form is additive within version 2: a reader that does not
know the `c=` segment rejects the type as malformed rather than ignoring it.

## Version 2 executable model

Version 2 carries the [Koichiro checker field names](koichiro-migration.md)
and rejects unknown fields. Regenerate version 1 artifacts from source.

KIR version 2 represents:

- `bool` and signed/unsigned 8/16/32/64-bit scalar types;
- recursive fixed-length value arrays with those nine scalar leaf types;
- hosted move-only `owned:T` storage for each of those scalar payloads;
- functions, parameters, one value result or `void`, stable symbols, and optional C ABI export;
- compiler-inferred parameter contracts for value, read-only borrow, mutable
  borrow, and ownership consumption;
- constants, variables, conversions, unary/binary expressions, direct calls,
  and compiler-known intrinsic calls;
- local declarations, assignments, lexical `block` statements, nested `if`/`else`,
  value returns on every reachable path for value-result functions, and bare
  returns/fallthrough for void functions;
- scalar `while` with a boolean `condition` and lexical `body`, including nesting
  and early return, plus unlabeled `break`/`continue` to the nearest loop;
  a returning continuation remains required for value-result functions;
- scalar value `switch` with ordered case expressions, case-local scopes,
  default, explicit fallthrough and nearest-target break/continue;
- portable `any` type parameters and explicit generic call type arguments.

`void` represents result absence, not a value type. Void functions may be empty,
fall through, or use a bare `return`; value-result functions still require
returning paths. The entry must return a scalar. Void is rejected in parameters,
locals, operands and generic type arguments. A void call is accepted as a
`discard` statement: Go emits a direct call and C++ emits `(void)(call)`.
Scalar-result calls may also be discarded without losing effects or arithmetic
failures. Owner consumption inside a void call remains subject to ownership
checks; automatic cleanup occurs on both bare return and fallthrough.

The direct frontend bridge also normalizes capture-free const arrows into
ordinary functions; captures and first-class function values remain rejected.
`EmitExecutable` optionally adds a hosted scalar-result entry driver with
private callable names, without mutating the input KIR or changing ordinary
Go/C++ emission. See [function-component groundwork](function-components.md)
for executable source examples and the remaining component contract.

Structural records now connect named value props through transparent, including generic,
aliases. KIR records preserve field names/types and initializer order separately;
both emitters provide native value storage, nested reads/stores, copies and
function results. No managed field allocation is introduced. Nominal classes,
captured callbacks and foreign record ABI layouts remain separate contracts.
See [value records](value-records.md) for the schema and source/backend boundaries.
Identifier-rooted mixed field/index paths now use dedicated `value-set` and
`value-update` operations. Selector/RHS evaluation, checked addresses and mixed
temporary reads are shared across both backends without adding managed storage;
see [value paths](value-paths.md).

### Fixed-length scalar arrays

`array:N:T` records a canonical decimal length and scalar or nested-array element type; the
portable profile accepts lengths 0 through 2,147,483,647. This type limit is
not a guarantee that the array fits target memory or stack budgets.
`array-new` requires exactly N typed elements recursively. A declaration without an
initializer is zero-initialized. Go emits `[N]T`; C++ emits `std::array<T, N>`.
Assignment, parameters, results and equality preserve value semantics, without
adding a heap-backed owner, reference count or user release operation.

`array-index` carries an array and integer index and returns an element value.
`array-set` carries a binding name/type, an index path and an element `value`.
Single-level paths retain `index`; multi-level paths use `indices` with at
least two expressions, outermost first. Both fields cannot appear together.
The value can replace a scalar leaf or an entire subarray. Constants
outside the array are rejected; dynamic negative or oversized indices panic in
Go and trap before access in C++. Writes stage index evaluation and the RHS
before the bounds-checked store. Multi-level reads and writes evaluate every
index once before checking any dimension, matching Go call ordering even when
an outer index is invalid. Reads keep an lvalue reference or a temporary
alive through the read without returning an escaping reference. Braced C++
construction and staged stateful argument trees preserve observable call order.

`array-len` returns i64 and **evaluates its operand**. The direct frontend folds
constant array `len`/`cap` before this operation; operands containing function
calls retain evaluation. Array value range snapshots the source once and copies
each element into a fresh iteration binding. Blank/unused bindings use the
frontend's checked binding metadata and preserve required source-call effects.
Reassigning an iteration value or mutating the original array does not alter
the snapshot. Named range indices need machine-width integer support.

`array-update` carries the same binding, type and index as `array-set`, plus a
binary `operator` and RHS `value`. It accepts `+`, `-`, `*`, `/`, `%`, `&`, `|`,
`^`, `&^`, `<<` and `>>` on the eight fixed-width integer element types.
Source `++`/`--` become add/subtract by one. Go emits native compound assignment;
C++ evaluates index and RHS once, obtains a checked element reference, then
applies the binary operator at the element type. Operations on `int32_t`,
`uint32_t`, `int64_t` and `uint64_t` elements are the native C++ operators,
including C++'s undefined behavior for signed overflow; narrower elements are
computed after promotion and converted back, which gives the C++ result of
`E1 = E1 op E2`. Shift counts retain their independent type, so a large uint64
count is not narrowed to a small element type. Constant counts that are negative
or not less than the promoted width are rejected by the source frontend; other
such counts, which are undefined in C++, stop the program. The RHS executes before
the checked element access, even on an invalid index; failing-update event
traces compare this order with handwritten Go. The operation is additive to
version 1; readers must reject unknown operations and must not ignore updates.
See the [Go assignment rules](https://go.dev/ref/spec#Assignment_statements).

Contiguous nested reads keep intermediate subarrays by reference inside the
generated expression; the final result remains a value. Nested writes access
the original binding without copying intermediate rows. No reference escapes.

Owned/other non-scalar leaves, general addressable write
bases and C ABI array layouts remain unconnected. The checked-Go adapter does
not lower arrays to KIR yet. Source declarations require initializers in the
current frontend; zero declarations are therefore KIR-only evidence. Array
copies and snapshot stack use have not been benchmarked or WCET-bounded.

### Scalar switch and integer range

KIR `switch` carries its concrete scalar subject in `value` and an ordered
`cases` array. Each case has `values` or `default`, a lexical `body`, and an
optional `fallthrough` flag. The subject is evaluated once; runtime case values
are tested left-to-right, stopping at the first match. Default is chosen only
after all ordinary cases fail, regardless of its source position. Fallthrough
enters the next body without testing that case's values.

Go uses a native value switch. C++ stages the subject and normally selects
an integer case index before a native switch. For consuming labels the emitter
keeps ordered comparisons next to their bodies where possible, with a local
flag to skip a comparison on fallthrough. A middle default connected by
fallthrough shares an indexed suffix. A native switch preserves break and
continue without a synthetic loop or goto. Dispatch uses scalar locals. Optimization or
performance parity with a handwritten native switch has not been benchmarked.

The shared exit analysis distinguishes normal continuation, return, break and
continue. A switch-local break does not satisfy a required function return.
The [C++ ownership analysis](cpp-switch-joins.md) tracks moves in the subject
and each label. For a case with multiple values, direct entry joins every
possible matching prefix. A default or a no-match continuation sees the final
miss state. Fallthrough joins that predecessor's body exit with direct entry.
Case-local bindings expire before control enters the next body. Supported
subjects include concrete integers, booleans, hosted strings and imported
scoped enums. Type switches remain outside this operation.

The direct frontend also lowers fixed-width integer range to scoped scalar
KIR while: snapshot the bound once, keep an independent counter, and copy each
iteration value into its own body-local binding. Reassigning a mutable binding
or the original bound does not change iteration. Continue advances only the
target loop; break/return skip its post. The final counter increment reaches
the bound rather than exceeding it, including maximal fixed-width bounds.
Negative/zero signed bounds execute no body. Non-array collection/channel/iterator range,
captured iteration values, named/generic and machine-width bounds remain pending.

Implementation responsibilities and feature files are listed in
[implementation-layout.md](implementation-layout.md).

The direct checked-frontend adapter also normalizes scalar three-clause `for`
to existing `block`/`while` statements. It sequences the post on fallthrough
and on continue edges belonging to that loop, not on nested-loop jumps or
break/return exits. There is no new KIR schema operation or runtime loop flag.
Source scopes and conservative scalar ownership/return rules are retained.
See [frontend bridge](kinmokusei-frontend-bridge.md) for accepted clauses and
the 2,457-input independent-Go comparison; this is not general owned-loop or
checked-Go for support.

The C++ emitter uses the native operators `+`, `-`, `*`, `<<` and `>>` for
integer types of at least `int` width; signed overflow is not checked and has
C++'s undefined behavior. Narrower operands are computed in unsigned working
storage or after promotion and converted to the KIR type. Inputs to `/`, `%`,
`<<` and `>>` that are undefined in C++ stop the program: a zero divisor, the
minimum `int32_t` or `int64_t` divided by -1, and a shift count that is negative
or not less than the promoted width, unless the divisor or count is a constant
known to be valid. Shifts on generic parameter types keep their helper
functions. See
[integer operators](cpp-integer-conversion.md#undefined-operations). A C ABI entry is emitted with `extern "C"`; a boolean
entry retains the manifest's byte representation.

The `while` operation is an additive version-1 shape: older consumers must reject
unknown operations, not ignore a loop. It has no scalar/name/value/then/else
fields. An empty body is valid; the condition is required. Validation does not
prove termination even for constant conditions. Scalar-only loop expressions and
bindings conservatively avoid ownership backedges until a proper loop invariant
analysis exists. Existing memory-policy and ownership traversal still inspect
nested bodies. Do not treat this as strict embedded work-bound verification.
`break` and `continue` carry no payload, label, type or nested body. Continue
requires an enclosing while; break requires a while or switch in the current
function. The block validator propagates
non-fallthrough through blocks/conditionals, including mixed jump/return branches;
the while absorbs its body's termination. Unreachable following statements and
jumps outside their valid targets fail before either emitter runs. Both emitters use native
jump statements with no added runtime ownership analysis.

The checked Go adapter normalizes source `else if` chains to nested false-path
conditionals, preserving condition evaluation only when earlier conditions
fail. Identifier `:=` and `=` initializers are enclosed with their conditional
in a KIR `block`. Explicit source blocks use the same operation. Checked Go
variable identity becomes deterministic binding keys, preserving shadowing and
outer-variable reads in initializers without leaking bindings after the block.
Both emitters use native braces, not allocated scope objects. KIR's `body` field
belongs to `block`/`while`; switch scopes live in `cases`. Local keys cannot
redeclare an enclosing key (the source
adapter disambiguates spellings before KIR validation). Expression-statement
initializers remain unsupported.
This does not claim complete Go control flow.

Simultaneous identifier assignment, including mixed new/existing `:=`, stages
typed scalar RHS values before left-to-right target writes. Repeated `=` targets
retain last-write semantics. Function-wide temporary keys are stable across
source offsets and cannot collide with checked Go identifiers. These are native
scalar locals, not heap-allocated assignment frames. No runtime-performance or
maximum-stack guarantee follows from this representation alone.
Typed scalar `_` assignments become KIR `discard`: Go emits `_ = expression`,
C++ emits `(void)(expression)`. Calls and arithmetic failures are still evaluated;
ownership validation still checks effects inside scalar-returning expressions.
Local multi-name and grouped `var` declarations reuse the typed staging rules.
Specifications are processed in source order; later specifications can use
earlier bindings. Zero declarations retain native zero initialization, while
blank declarations bind nothing and still evaluate any explicit initializer.
Raw owner/generic discard, multi-result calls and addressable
targets require separate implementation. General machine-width/default-int
expressions remain outside the fixed-width source profile.

Integer-variable compound updates (`+=`, `-=`, `*=`, `/=`, `%=`, `&=`, `|=`,
`^=`, `&^=`, `<<=`, `>>=`) and `++`/`--` normalize to typed binary expressions
and assignments, including when used as an if initializer. This applies to
bare identifiers of signed/unsigned 8/16/32/64-bit variables and accepted named integer types, not
index/field/dereference targets, floats or strings. Addressable targets need an
exactly-once lvalue evaluation model before this rule may be extended to them.
KIR also accepts integer bit clear (`&^`); C++ uses width-preserving AND and
complement. Native arithmetic uses an unsigned working type that cannot promote
small unsigned integers to signed `int`, then truncates to the destination width.
This fixes the previously exposed 16-bit multiplication promotion overflow;
signed-fill shifts likewise avoid shifting a promoted negative complement.

## Portable templates and C++ built-ins

Templates belong to KIR rather than to the C++ backend. A KIR function with an
`any` type parameter becomes a Go generic function in the Go emitter and a
native function template in the C++ emitter. The current executable gate
compiles and runs the same generic identity function through both targets.

The direct source bridge also connects checked generic functions by concrete
specialization before KIR emission. Explicit and supported inferred calls,
source type-set/comparable constraints, arrays/props and higher-order helpers
become ordinary functions on both outputs. This does not expose an open generic
library API; see [source generic functions](generic-functions.md) for bounds
and runnable examples. The native constructed-KIR template path is unchanged.

C++-specific operations use a compiler-owned intrinsic catalog. Each serialized
intrinsic declaration records the selected Go and C++ lowering, so a fallback
cannot change silently. The first intrinsic is `kir.cpp.move`:

| Target | Lowering |
| --- | --- |
| Go | checked identity fallback |
| C++ | native `std::move` |

An intrinsic use is rejected unless its declaration exactly matches the
compiler catalog. Future operations can add a Go implementation, a C ABI
adapter, or an explicit unavailable state without adding raw C++ syntax to the
portable language.

## External C++ library experience

The working source notation is `import cpp`, parallel to the frontend's existing
`import go`. For example, the following proposed form follows its alias/from
convention; it is a design example, not currently accepted source:

```typescript
import cpp counter from "counter";

function result(): int32 {
    const c = counter.create_counter(42);
    return counter.read_counter(c);
}
```

`cpp` identifies the import domain, not an Unsafe declaration. The earlier
explanatory `"cpp:counter"` path-prefix form is not the planned notation. Exact
package/header resolution and binding configuration remain separate work.

The primary C++ target must aim to make external C++ libraries usable like
Kinmokusei libraries: ordinary imports and calls, with compiler-provided type
mapping, binding generation and automatic resource management where the foreign
contract is known. Native C++ interoperability is a language-design goal, not
merely an escape hatch for handwritten FFI wrappers. Users must not routinely
write C ABI wrappers or Unsafe blocks for each imported library or call.

The default integration practice is to annotate the C++ library's safety
contracts, check them with koichiro, and consume the checked contracts from ordinary
Kinmokusei imports. Ownership, borrowing and deleter annotations belong to the
library/binding integration and are reused by callers, rather than repeated at
each call. The compiler uses those contracts for type mapping and automatic
resource management; inference may supplement them where sound. An annotation
alone is not verification: checks must cover the relevant implementation and
report any trusted or unverified boundary.

An unresolved safety condition may still need an explicit Unsafe boundary.
Whether foreign imports require any source-level Unsafe marker, and its exact
syntax/granularity, remains an open language-design decision. Do not commit to
mandatory Unsafe at every import or call; the intended default experience is
ordinary library use. A safe-looking import must not hide an unchecked
assumption about the foreign implementation.

This goal does not restrict C++ output to C ABI libraries. Go output retains the
separate rule: external C++ requires an available C ABI surface; automatic C ABI
conversion of arbitrary external C++ is not promised. Portable lowering of
Kinmokusei's own features is a separate concern from importing external C++.
This section records the intended experience, not completed general C++ import
support. Concrete interoperability coverage remains in the support matrix.

### Import connection milestones

The inspected frontend import AST currently distinguishes Go imports with a
`Go` boolean; it has no explicit C++ import kind. The direct frontend bridge
connects checked relative named Kinmokusei imports into a closed Go/C++ program,
but rejects Go/package/foreign imports. Explicit module `export` remains
frontend and bridge work; see [module linkage](module-exports.md).
Record foreign imports as missing integration, not parser
or runtime support provided by merely choosing the syntax.

1. Extend the checked-frontend contract with an explicit import domain and
   resolved foreign symbol/type identity. Preserve existing Go and Kinmokusei
   imports; do not interpret an alias named `cpp` as a foreign-language marker
   in the backend or recover import semantics by scanning source text.
2. Resolve the annotated library and capture callable/type contracts, including
   ownership, borrowing, nullability and deleter associations where relevant.
   `@owns(ret)` alone does not identify which destructor/deleter to call.
3. Connect koichiro evidence to the actual library revision, annotations, headers,
   target and effective compile options. Require parse success and coverage of
   the relevant declarations/bodies, and retain trusted-boundary information.
   A zero exit code, absent findings, or an unbound `verified` flag is not enough.
   The evidence exchange format requires coordination with koichiro; it is not an
   existing public API or permission to trust input-provided proof claims.
4. Lower resolved foreign operations into explicit KIR declarations/calls with
   their contracts, keeping C++ native linkage distinct from the optional C ABI
   surface used by Go output. Preserve source locations for useful diagnostics.
5. Start executable integration with scalar functions, then creation/borrow/
   automatic destruction of foreign owners. This is an implementation order,
   not a permanent restriction to C-style functions: classes, methods, overloads
   and templates remain part of the native-C++ interoperability goal.

Every connected slice needs actual Kinmokusei-source tests, an independent
handwritten Go oracle for the comparable logic, generated native execution and
the existing memory-tool gates for resource operations. Negative tests must
cover missing or violated contracts, mismatched/stale evidence, skipped bodies,
parse failures, unknown deleters and unavailable Go C ABI surfaces. Include
valid library calls as positive controls; rejecting every import is not support.
Keep currently unsupported cases explicit until that slice is connected.

### K5a: Trusted scalar foreign-C++ declarations

KIR now accepts an optional `Function.foreignCPP` declaration with `header`,
qualified `symbol`, `effects: "pure"` (or K5b's `"stateful"`), `noThrow: true`, `safety: "trusted"` and
a nonempty `trustReason`. These are integration metadata, not source-level
Unsafe syntax or a koichiro certificate. The function has no KIR body, no type
parameters and no C export; it cannot be the entry. Arguments are fixed-width
scalar values (eight integer types and bool) or recursive fixed-array values;
the result is a scalar, a fixed-array value or `void`.
A regular KIR
`call` targets its local symbol and uses the existing signature checks.

C++ emission includes each declared header once and generates a private wrapper.
An exactly typed `noexcept` function pointer selects the native overload and
checks the declared result/parameter types against the actual header. Mismatches
fail native compilation rather than being hidden behind a new declaration or
implicit conversion. Relative header names and qualified identifiers are
validated; arbitrary source snippets and header-path traversal are rejected.
Array signatures use native `std::array`, including every dimension and leaf
type. References, alternate shapes and throwing overloads do not satisfy a
declared value contract. This is C++ interoperation, not a C ABI array layout
or automatic Go-backend adapter.

This first path explicitly requires hosted metadata: scalar signatures do not
prove that an external library is heap-free or suitable for strict targets.
K5a initially admitted only pure calls; K5b adds ordered stateful scalar calls
as described below. Purity and body safety are assumptions of the explicit trust
boundary, **not** established by the function-pointer type check. `verified`
is rejected as a safety value while koichiro evidence is unconnected. The encoding
summary exposes `trustedCPPCount`; generated wrappers also identify this trust.
The KIR digest binds declaration metadata, not the contents of external headers,
libraries or their build options. Dependency/evidence binding remains pending.

Go emission rejects these declarations with a C ABI integration diagnostic;
there is no fabricated Go fallback. Neither checked-Go nor Kinmokusei source
imports are connected, and `import cpp` is still planned syntax. Foreign owners,
methods, class lifetimes, general template arguments, exception translation,
automatic annotations and koichiro integration remain later increments. Existing
modules without foreign declarations retain their serialized/emitted shape.
See [verification-results.md](verification-results.md#k5a-trusted-scalar-foreign-c-calls)
for the separately compiled library, handwritten Go oracle and rejection gates.

### K5b: Ordered stateful foreign calls

Foreign scalar declarations now also accept `effects: "stateful"`, including
operations that read mutable external state without writing it. `pure` must not
be used merely to mean "does not allocate" or "does not write". Both modes still
require hosted metadata, `noThrow: true` and an explicit trusted reason; neither
is a koichiro body-verification claim.

A compile-time call-graph fixed point propagates possible stateful foreign calls
through local functions, including recursive groups. If an expression has
multiple eagerly evaluated operands/arguments and any argument tree may call
such a function, C++ emission evaluates scalar argument trees left-to-right,
once each, into native local values inside an immediately invoked lambda.
The final operation consumes those values. This prevents C++ argument order
from changing Go-observable call order. Pure-only expressions keep their prior
output; there is no runtime call-graph tracker, reference counter or heap-backed
argument frame. Runtime speed and compiler-scaling still require measurement.

Native `&&`/`||` retain their lazy RHS and left-to-right sequencing. Condition
evaluation stays at the `if`/`while` site, including every loop iteration; calls
are not hoisted out of loops or across short-circuit boundaries. Nested calls,
arithmetic, comparisons, shifts, scalar declarations/assignment, return and
discard reuse the same expression lowering.

When ordered sibling evaluation would involve ownership-bearing or generic
values/types anywhere in an argument tree, validation rejects the expression.
This includes owners hidden under scalar reads and generic type arguments.
Pure siblings remain compatible with existing ownership rules. This is a
temporary lifetime-preservation boundary, not permission to add owner copies or
change destruction timing through scalar temporaries. Foreign owners, general
effectful ownership sequencing, exceptions and concurrency remain unconnected.

`TestForeignEffectsDifferential` compares 1,280 inputs plus an entry probe with
independent handwritten Go, checking the result, final external state, rolling
32-bit tag trace and exact call count. The library is compiled separately. Structural
tests cover recursive effect propagation in both declaration orders, direct/
hidden owner and generic rejection, and pure-owner positive controls. See
[verification-results.md](verification-results.md#k5b-ordered-stateful-foreign-c-calls).
This does not connect `import cpp`, Go C ABI lowering, or koichiro evidence.

## Automatic C++ ownership

Unsafe is permitted where necessary, including user-authored external C++
bindings, with planned koichiro static checks. It must remain localized and expose
safe interfaces where their contracts can be enforced; not every foreign
operation can be hidden inside the runtime. Avoid spreading Unsafe blocks,
manual release or lifetime bookkeeping into routine Kinmokusei programming.
See the
[minimal Unsafe policy](memory-management.md#minimal-unsafe-and-koichiro-integration-policy)
for the contract, evidence requirements and distinction between planned and
implemented checker support.

Ownership is a compiler contract, not a manual-memory feature in Kinmokusei
source. Omitted KIR parameter modes are normalized before serialization:

| KIR contract | C++20 parameter | Go lowering |
| --- | --- | --- |
| `value` | `T` | ordinary value parameter |
| `borrow` | `const T&` | ordinary value/reference descriptor |
| `borrow-mut` | `T&` | ordinary mutable descriptor/pointer value |
| `consume` | callee-owned `T`, with a moved caller value | ordinary value parameter after KIR use checking |

Fixed-width scalars remain values. A generic or concrete owned parameter is a
read-only borrow by default and is promoted to consume only when the KIR data
flow proves a transfer, including transfer forwarded through another function.
Scalar owners that update their payload instead infer `borrow-mut`; a transfer
takes precedence over mutation. Concrete owner records currently permit only
read-only borrowing or whole-value consumption.
Inference reaches a monotone fixed point across recursive call graphs; it does
not depend on function declaration order. Rebinding a concrete owner consumes
the incoming owner, while rebinding a generic parameter retains value semantics
unless a transfer is present.
This implements the useful part of Pomeranian's abandoned `lent` parameter
analysis without depending on Nim's unsupported proc-parameter form.

The validator rejects consuming a borrowed value, using an owner after it was
consumed, passing a temporary to a mutable borrow, and conflicting
borrow-mut/consume aliases throughout an expression, including nested sibling
calls. This avoids relying on C++ operand or argument evaluation order. A front
end can sequence otherwise valid operations in separate statements. If either
continuing side of a branch may consume an owner, later use is conservatively
rejected. Paths that return are excluded from the continuation's ownership
join. Current KIR results are
values, so a C++ borrow cannot escape through a reference result. Full lexical
lifetime inference is intentionally not required for this bounded model.

`owned-write(owner, value)` has a `void` result, requires an addressable scalar
owner variable and a matching payload, and updates its existing allocation.
Its RHS read borrows end before replacement; nested exclusive use of the same
owner is rejected. Source const-owner declarations lower to the optional
`readOnly: true` KIR statement field, valid only on `declare`. Such bindings
cannot be reassigned, written through or passed as mutable borrows, including
through forwarding functions. They can still transfer ownership. Both KIR
validation and emission enforce this metadata. General mutable projections
and escaping reference results remain unavailable. `owned-write` currently
requires the C++ emitter; the retained Go emitter rejects it.

`ScalarRefType(T)` (`ref:T` in serialized KIR) describes an optional read-only
observation of an existing scalar owner. `ref-new` requires a Box variable;
`ref-nil` has no operands. `ref-has` tests presence, `ref-equal` compares identity
of matching reference types, and `ref-read` returns a canonical
`{ok: bool, value: T}` value record. Null reads produce false and zero/false;
there is no null-dereference trap. All nine Box payload types are supported.

Reference declarations require `readOnly: true` and a null, variable-reference
or `ref-new` initializer. Origin tracking forbids replacement, mutation and
consumption of an owner with live lexical observations, including through
copies and forwarding calls. Nested scopes release their observations on exit;
temporary call observations do not create longer-lived bindings. Parameters
copy a tiny read-only descriptor, not its allocation. The runtime representation
is a private `const T*`; lifetime checks are static and add no reference count.

Reference results, aggregate/container/callback storage, generic specializations,
rebinding and conditional/backedge lifetime joins remain invalid. Native/C ABI
and public library reference signatures are also invalid. References currently
require the hosted C++ profile; retained Go output rejects them. This is a
bounded lexical model, not general escaping/reference lifetime inference.

Generated C++ uses native RAII destruction and move-only compatibility. It
does not emit `free`, a release key, or source-visible ownership bookkeeping.
The move-only resource fixture verifies exactly-once automatic destruction and
passes Valgrind, ASan, and UBSan. Standalone LSan is built but reports the test
runner's `ptrace` limitation, so it remains an explicit skip rather than pass
evidence.

## K2a: Concrete hosted owners

`OwnedScalarType(T)` describes compiler-owned, move-only storage with a scalar
payload. `owned-new` creates it, `owned-read` returns a payload value through
a read-only borrow, and `owned-write` updates it through a mutable borrow.
The same rules apply to all nine scalar types and arbitrary
validated functions and values; fixture names and expected results are not
inputs to ownership analysis or emission.

Modules using this type must explicitly select `memory: "hosted"` in build
metadata. An omitted policy forbids these allocations, including in unused
functions. This is not a source-level allocator choice and does not box ordinary
scalar values. C++ uses a private `std::unique_ptr<T>`, deleted copy operations,
`noexcept` moves, and RAII cleanup; allocation failure traps. Go uses `*T` after
the same static transfer checks, with GC rather than C++ destruction timing.
Neither backend exposes a manual-memory API.

Initialization, reassignment, calls, and returns transfer owners automatically.
Read-only parameters borrow, updating scalar-owner parameters borrow mutably,
and transferring parameters consume. A borrowed owner
cannot be stored or returned as a new owner. The validator also rejects
uninitialized owners, use after transfer, owner self-replacement, C ABI owner
parameters/results, and unsupported nested or generic owner specialization.
`value` owner parameters remain rejected: an owner cannot be implicitly copied.
`borrow-mut` is supported for concrete scalar owners, not owner records;
updates cannot rebind a borrowed parameter or extract its storage.

The differential gate feeds 788 runtime inputs (boundaries and deterministic
pseudorandom values, both branches, nine types) to independent handwritten Go,
KIR-generated Go, and KIR-generated C++. It exercises repeated reads, returns,
forwarded transfers, replacement, branch-local cleanup, and reinitialization.
Native allocation counters and independent memory tools verify cleanup. These
are input cases, not 788 distinct language features or proof of all programs.

## Continuation plan

- **K2:** Extend concrete types with value structs, bounded bytes/strings,
  owned native handles, fixed arrays, then bounded vectors. Record layout,
  copy/move/destruction and allocator requirements explicitly.
- **K3:** Connect checked Kinmokusei source use analysis: reads, mutations,
  rebinding, storage, returns, captures, and last safe use. Preserve observable
  aliasing and use conservative value/borrow or shared representations when a
  unique transfer cannot be proven; do not demand routine ownership annotations.
- **K4:** Supply aggregate RAII wrappers with private pointers and `noexcept`
  cleanup, automatically selected hosted allocators and bounded strict storage.
- **K5:** Bind foreign ownership, borrowing, deleters, exceptions, and thread
  affinity through checked metadata. Ambiguous contracts fail closed. Go output
  uses only an available C ABI surface or a defined portable fallback.
- **K6:** Integrate fixed arena capacity, object/byte/alignment bounds,
  post-initialization allocation freeze, ownership/destructor depth, bounded
  work, and stack evidence into canonical build configuration. No hidden general
  heap, OS, exception, or runtime dependency is allowed on strict targets.
- **K7:** Add escape/capture checks before accepting reference results, stored
  borrows, closures, async, or cross-thread ownership; a full user-facing lexical
  lifetime language is not a prerequisite.

Every increment requires handwritten-Go differential evidence, misuse rejection,
deterministic KIR encoding, and Valgrind/ASan/LSan/UBSan results with explicit
environment skips. Freestanding additions also require symbol and state audits.
Preserve the existing Go-to-Nim and Direct-C paths throughout this work.

## Current boundary

The accepted shapes, source connections, and test boundaries are tracked in
[kir-support-matrix.md](kir-support-matrix.md). These are narrower than feature
names such as "functions", "templates", or "memory management" suggest.

KIR version 1 remains a scalar vertical slice with generic ownership contracts
and hosted scalar owners. The checked Go-to-KIR adapter still accepts only the
freestanding scalar profile; concrete owners are currently available through
the KIR API, not arbitrary Go pointers or a complete Kinmokusei front end.
Non-scalar loops, type/non-scalar switches, aggregate definitions, general foreign resources,
exceptions, concurrency, native C++ types, arbitrary C++ imports,
specialization, and monomorphization are not yet represented. The existing
source-to-Nim emitter remains independent while KIR coverage grows. The
direct frontend bridge also has its own distinct shape/evidence list.
These developments do not increase the measured Go syntax denominator or
Kinmokusei compatibility-contract count merely by adding another source route.

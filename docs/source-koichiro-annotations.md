# Koichiro annotations in Pomeranian

Write each Koichiro annotation in a standalone line comment immediately before
the declaration, statement or block it applies to. The annotation must be
the first text after `//`, and several annotations can appear on consecutive
lines. Inline and block comments are ordinary comments. An unknown
annotation or an annotation without a valid target is a source error.
To migrate from bare annotations, put each on its own `// @...` line.
See the [comment verification](verification/kenbi-comments.md) for tested
attachment, formatting and rejection cases.
The [annotation inventory](koichiro-annotation-progress.md) tracks the full
Koichiro registry and the available Pomeranian forms.

Use `// @koichiro` on a named function or lexical block to require fresh
verification of its generated C++ translation unit. Use
`// @borrows(parameter)` to select the existing borrow contract for a task,
channel, or shared/weak handle parameter. The compiler checks the name and
type and emits a Koichiro borrow annotation using the generated parameter name.
For [Box parameters](cpp-owned-values.md#choosing-the-release-point) the
backend infers this annotation from read-only or mutable KIR borrows.
Callers do not write `@borrows` for a Box. The `@frees` and `@moves` contracts
consume the owner and do not receive an inferred borrow.

```ts
function increment(value: int64): int64 {
  return value + 1;
}

// @borrows(job)
function read(job: Task<int64>): int64 {
  const received = taskJoin(job);
  return received.ok ? received.value : 0;
}

// @koichiro
function result(): int64 {
  // @koichiro
  {
    const job = startTask(increment, 41);
    return read(job);
  }
}
```

Ownership, bounds and initialization checks cover the whole translation
unit, including code around an annotated block. Annotated functions and
blocks retain their ordinary types, scoping and cleanup rules.

Native commands fulfill the obligation in their pre-compilation gate.
`emit` checks a generated implementation before returning C++, headers or
KIR, including source without annotations. Select the checker with `-koichiro`,
the project's tool setting or `KIR_KOICHIRO`. The KIR marker `sourceKoichiro`
records the explicit source verification request.
See the [Koichiro migration guide](koichiro-migration.md#update-project-files-source-and-scripts)
for marker changes when upgrading existing source files.

For native imports, see [Koichiro-annotated native imports](cpp-verified-imports.md)
and the guides for [pointer/count bounds](cpp-verified-imports.md#declaring-the-bound-in-pomeranian)
and [exclusive native pointers](cpp-verified-imports.md#declaring-an-exclusive-native-pointer).
See the [workflow verification record](verification/workflow-and-cpp-reference.md)
for wrapper annotations, runtime comparisons and memory checks.

## Review notes

Place `// @llm` followed by review text above a named source function.
Write one single-line note per function.

```ts
// @llm Check the temporary Box's value after reading it.
function adjust(value: uint64): uint64 {
  const owned = box(value)
  return boxRead(owned) + 2
}
```

The note travels through KIR to a comment on the generated C++ definition.
Koichiro returns an `LLM_REVIEW` advisory, which the CLI displays on stderr.
The CLI runs the deterministic checker locally. The review note is for a
reviewer to read. Ownership, bounds and initialization checks remain required.
The driver matches the advisory's code, severity, text and location to the
generated annotation.

Use `// @unsafe(free(storage))` above a checked `import cpp` to identify
a manual release for review. The emitted C++ preserves the marker, and the
compiler requires Koichiro to check the release with the marker disabled.
See [reviewing a native release](cpp-verified-imports.md#reviewing-a-native-release).

See the [review-note verification](verification/kenbi-review-note.md).

## Transferring Box ownership into a function

Use `// @moves(parameter)` on a private nongeneric function with a fixed
parameter list to take ownership of a `Box<T>` parameter. Write one
comment for each parameter the function consumes.

```ts
// @moves(owner)
function consume(owner: Box<int64>, increment: int64 = 2): int64 {
  return boxRead(owner) + increment
}

function result(): int64 {
  const owner = box(40)
  return consume(owner)
}
```

The annotated function owns the value even if it only reads the payload.
The caller can no longer use that binding after the call. Forwarding through
another function or a default-argument adapter carries the same ownership
rule. C++ passes the owner by value with a move, and the owning destructor
releases the resource when its lifetime ends.

Koichiro checks the generated translation unit and must report a verified
`@moves` on the specific generated parameter. See the
[ownership-transfer verification](verification/kenbi-moves.md).

## Releasing consumed Box parameters

Use `// @frees(owner)` on a private nongeneric function with fixed parameters.
At the call, ownership of the named hosted Box parameter passes to the
callee. The body may read the Box or update its payload. The compiler rejects
transferring or rebinding the Box before cleanup. Each parameter can have one
consumption contract.

```ts
// @frees(owner)
function finish(owner: Box<int64>): int64 {
  return boxRead(owner)
}
```

The generated C++ releases the Box payload when the function returns or
unwinds a source error. Koichiro verifies the generated `@frees` release function.
See the [parameter release verification](verification/kenbi-frees.md).

## Transferring a new Box into an array

Place `// @adopts` above a call to `Array<Box<T>>.push(box(value))` or above
a single local declaration initialized by that call.

```ts
function result(): int64 {
  let values: Array<Box<int64>> = []
  // @adopts
  const inserted = values.push(box(42))
  return inserted ? values.read(0).value : 0
}
```

The array owns the payload after insertion. Pomeranian generates the allocation,
the failure-path cleanup and the hand-off to the array's RAII owner. Source
code uses the existing `push` return value and manages no raw pointer.
The annotation applies to freshly constructed Boxes. Ordinary `push` also
accepts an existing Box and transfers it using the regular move rules.

The build requires Koichiro to see the generated `@adopts(payload)` definition and
verify the incoming ownership flow. It also requires Koichiro to detect a second
release in a static control. See the [Box adoption verification](verification/kenbi-adopts.md).

## Checking a Box hand-off through a native output pointer

Place `// @escapes` above a single local declaration initialized with
`box(...)`.

```ts
function result(): int64 {
  // @escapes
  const owner = box(42)
  return boxRead(owner)
}
```

The generated C++ hands the new payload from its allocation helper to a
compiler-owned output slot. A receiving helper takes ownership and constructs
the normal RAII Box. The source lifetime and move rules apply after
initialization.

The build verifies the sender and receiver. It requires Koichiro to reject
an undeclared store and an unclaimed payload in separate static controls.
See the [Box hand-off verification](verification/kenbi-escapes.md).

## Checking an arena-backed numeric array literal

Place `// @arena` above one local declaration initialized by a numeric
`Array<T>` literal. The element type can be a fixed-width integer or
floating-point type. `// @arena_alloc` selects a concrete allocation wrapper
whose result is tied to the arena lifetime. Use it alone or with `@arena`.

```ts
function result(): int64 {
  // @arena
  // @arena_alloc
  const values: Array<int64> = [20, 22]
  return values.read(0).value + values.read(1).value
}
```

The compiler reserves the buffer for the literal's full length. During
construction each slot is borrowed from that buffer. The filled buffer
moves into an ordinary owning Array before the construction arena closes.
The build checks release and slot lifetimes. See the [array arena verification](verification/kenbi-arena.md).

## Checking cleanup after a rejected Box insertion

Place `// @goto_finally` above `Array<Box<T>>.insert(index, box(value))`
or above a single local declaration initialized by that call.

```ts
function result(): int64 {
  let values: Array<Box<int64>> = [box(20)]
  // @goto_finally
  const inserted = values.insert(1, box(22))
  return inserted ? values.read(0).value + values.read(1).value : 0
}
```

The receiver, index and fresh payload are evaluated in that order. Successful
insertion transfers ownership to the array. An invalid position or a full
array routes through a generated C++ cleanup label, releases the fresh
payload and returns `false`.

The build requires a verified Koichiro flow for each generated cleanup function.
It also requires Koichiro to report `FINALLY_BYPASSED` on a checker-only copy that
returns without releasing the payload. See the [Box insertion verification](verification/kenbi-goto-finally.md).

## Checking a backward jump

Place `// @goto_backward` above a plain top-level `while` in a function body.
The condition is tested before the first iteration and after each completed
iteration. The generated C++ uses a backward jump and ends the scope of
iteration locals before reaching that jump.

```ts
function count(limit: int64): int64 {
  let total = 0
  // @goto_backward
  while (total < limit) {
    total++
  }
  return total
}
```

Koichiro models one marked back edge per function. The marked loop must have a
path that completes the iteration. Use ordinary `while` for a loop that needs
`break` or `continue` targeting that loop. An early function return still
ends iteration locals. The build checks the emitted loop and requires Koichiro to
reject the same backward jump in a checker-only copy with the marker removed.
See the [back-edge verification](verification/kenbi-goto-backward.md).

## Checking compiler-owned terminal paths

Place `// @goto_noreturn` above a standalone `assert(...)` or `trap()`.
The annotation covers the failed assertion or explicit trap. An assertion
still evaluates its condition once and continues when it is true.

```ts
function checked(value: int64): int64 {
  // @goto_noreturn
  assert(value >= 0)
  return value
}
```

The generated jump stays in the same lexical scope and lands at the compiler's
trap primitive. The build validates that target before allowing Koichiro's
terminal-path interpretation. Source code can mark these two existing
operations directly. See the [terminal path verification](verification/kenbi-goto-noreturn.md).

## Checking the active member of a scalar array read

Place `// @variant` above one local declaration initialized by
`Array<T>.read(index)`, where `T` is a fixed-width integer, boolean or
floating-point type. The usual `.ok` and `.value` fields remain available.
An out-of-range index yields `.ok == false` and the type's default value.

```ts
function result(): int64 {
  const values: Array<int64> = [42]
  // @variant
  const answer = values.read(0)
  return answer.ok ? answer.value : 0
}
```

The generated C++ stores the candidate in a local tagged union. It reads the
value member only on the verified present-tag path. This annotation enables
file-wide tagged-union checks automatically. See the [tagged array read verification](verification/kenbi-variant.md).

## Returning Box ownership to the caller

Place a bare `// @owns` above a private nongeneric function returning a
`Box<T>`. The caller receives ownership. A function that passes a Box
through can combine `@moves(parameter)` on its input with `@owns` on its
result.

```ts
// @owns
function makeOwner(value: int64): Box<int64> {
  return box(value)
}

// @owns
// @moves(owner)
function forward(owner: Box<int64>): Box<int64> {
  return owner
}
```

The generated C++ uses a named owning value for a temporary returned
expression so Koichiro can track it through the return. Koichiro must verify
the result contract on the implementation before the C++ compiler runs.
The Box still releases its storage automatically when its owner leaves
scope. See the [owned-result verification](verification/kenbi-owns.md).

## Copying a Box

Place `// @copy` above a single local `let` or `const` declaration
whose initializer produces a `Box<T>`. The source expression is evaluated
once. The copy owns separate storage, so the original remains available
and changing either payload leaves the other alone.

```ts
function result(): int64 {
  let original: Box<int64> = box(40)
  // @copy
  let duplicate = original
  boxWrite(duplicate, 42)
  return boxRead(original) == 40 ? boxRead(duplicate) : 0
}
```

The generated C++ copies the payload into a new allocation and immediately
hands it to the new Box. Koichiro verifies the allocation and the owning
wrapper before compilation. See the
[Box copy verification](verification/kenbi-copy.md).

## Marking a local Box move

`// @move` marks a transfer from a named `Box<T>` variable. Attach it
to a single local declaration or to a simple assignment to a different
Box binding of the same type.

```ts
function result(): int64 {
  const source = box(42)
  // @move
  const saved = source
  let destination = box(0)
  // @move
  destination = saved
  return boxRead(destination)
}
```

The compiler uses the ordinary Box move operation and requires Koichiro to
check the generated C++. The previous destination owner is released
on reassignment. A moved-from binding can be reused after it receives
a new Box through an allowed reassignment. See the
[explicit move verification](verification/kenbi-move.md).

## Checking a Box allocation

Put `// @mem` immediately above a single named `let` or `const` declaration
initialized by `box(...)` in the hosted memory profile.

```ts
function result(): int64 {
  // @mem
  const owner: Box<int64> = box(42)
  return boxRead(owner)
}
```

The compiler supplies the allocation resource name, its generated owner and
its matching C++ deallocator. It requires Koichiro to verify the generated
allocation and its handoff to the Box. The Box releases its payload when
replaced or destroyed. See the [Box allocation verification](verification/kenbi-mem.md).

## Checking a Box allocator family

Place `// @allocator` above a single named `let` or `const` declaration
initialized by `box(...)` in the hosted memory profile.

```ts
function result(): int64 {
  // @allocator
  const owner = box(42)
  return boxRead(owner)
}
```

The compiler lowers marked initializers through its named C++ allocation
family and `Box` continues to release the payload automatically with
`delete`. The gate checks the reported family and requires Koichiro to distinguish
`delete` from `free` on a checker-only copy of the emitted code. Use a
single allocation annotation on each declaration. `@mem` remains available
on other declarations in the same function. See the
[allocator verification](verification/kenbi-allocator.md).

## Requesting RAII checks for Box

Use `// @raii(Box)` above a named function or a braced block to request
ownership checking of the generated C++ Box type. A module-level
`Box<T>` type alias can be used as the argument. The generated unit must
use at least one Box. The check covers all generated Boxes in that unit.

```ts
type CounterOwner = Box<int64>

// @raii(CounterOwner)
function result(): int64 {
  const owner: CounterOwner = box(42)
  return boxRead(owner)
}
```

The compiler emits the annotation against the compiler-owned C++ type.
It requires Koichiro to report a verified flow for that type's constructor
and to detect both a missing destructor release and use after moving an
owner in isolated static controls. Scope exit still releases the Box
automatically. See the [Box RAII verification](verification/kenbi-raii.md).

## Grouping ownership contracts by function name

Use `// @contract` immediately above a private nongeneric function with fixed
parameters. The name in the annotation must name that function. `moves:` accepts
one or more Box parameter names separated by whitespace. `owns` requires a
Box result. A comma separates the two clauses.

```ts
// @contract forward { moves: owner, owns }
function forward(owner: Box<int64>): Box<int64> {
  return owner
}
```

These clauses use the same move and result rules as `@moves` and `@owns`.
Use one ownership annotation form per function. The compiler resolves the
source names to generated C++ symbols and requires a verified Koichiro report
for every named clause before native compilation. See the
[named ownership verification](verification/kenbi-ownership-overlay.md).

### Restricting a named contract to a build

Put `// @contracts_for` above the function alongside its named `@contract`.
Give the package an identifier, a quoted version and at least one required
preprocessor definition. Separate requirements with whitespace. `NAME`
requires the definition to be present and `NAME=TOKEN` requires its value to
match. The value uses letters, digits or underscores. A package name
identifies one declaration per generated C++ unit.

```ts
// @contracts_for box_api { version: "1.2.0", requires: BOX_ABI=7 BOX_READY }
// @contract forward { moves: owner, owns }
function forward(owner: Box<int64>): Box<int64> {
  return owner
}
```

Supply definitions using `-D BOX_ABI=7 -D BOX_READY` or a project file's
`cppDefines` list. Koichiro and the C++ compiler receive the same definitions.
The compiler rejects a missing or contradictory definition before native
compilation. Koichiro records the package version as declared metadata and
checks the compile-line definitions. See the
[build applicability verification](verification/kenbi-contract-package.md).

## Declaring callback targets

Use `// @calls(first, second)` immediately above a local callback declaration.
Every initializer and reassignment must name a function from the list with
the same callback signature. Branches can select among the declared functions.

```ts
type Transform = (value: int64) => int64

function plusOne(value: int64): int64 { return value + 1 }
function plusTwo(value: int64): int64 { return value + 2 }

function apply(value: int64, useSecond: boolean): int64 {
  // @calls(plusOne, plusTwo)
  let callback: Transform = plusOne
  if (useSecond) {
    callback = plusTwo
  }
  return callback(value)
}
```

The compiler resolves the target names and attaches them to the native
callback declaration and to the pointer snapshot used when calling that
binding. It enables Koichiro's lock analysis and requires Koichiro to detect an
excluded target on a checker-only copy of each generated declaration.
See the [callback target verification](verification/kenbi-calls.md).

## Function contracts

| Annotation | What the compiler checks |
| --- | --- |
| `@must_use` | A call's result is consumed by an expression, stored or returned. A call used as a statement is rejected, including a call that uses default arguments. |
| `@nothrow` | No Pomeranian error escapes the function, including errors from its callees. Errors handled inside the function are allowed. |
| `@invariant(value >= -2)` | Koichiro can establish a constant lower bound at every direct call. |
| `@invariant(start <= end)` | Koichiro can establish an order between two arguments at every direct call. |
| `@invariant(size == length)` | Koichiro checks that the two arguments match at every direct call. |

```ts
// @must_use
// @invariant(value >= 2)
function scale(value: int64): int64 {
  return value * 2;
}

// @nothrow
function result(): int64 {
  return scale(21);
}
```

Use these contracts on standalone named functions. Parameter invariants apply
to private, nongeneric functions with fixed parameters. They
accept by-value `int8`, `int16`, `int32`, `int64`, `uint8`, `uint16` and
`uint32` parameters. A parameter can have one constant lower bound and one
upper relation to another parameter of the same type.

Use decimal integers for constant lower bounds. A strict bound `value > N`
becomes `value >= N + 1`. The resulting bound must fit the parameter's type.
For `int64` parameters, that bound ranges from `-2147483648` through
`2147483647`. Parameter relations accept `<`, `<=`, `>`, `>=`, `==` and
`===`. A literal, a recognized guard or a caller invariant can establish
the contract.

```ts
// @invariant(start >= -2)
// @invariant(start < end)
function width(start: int64, end: int64): int64 {
  return end - start;
}

function result(): int64 {
  return width(-2, 40);
}
```

Pass fitting literals or bindings with a proven bound. Read an updated
binding or a field into a fresh local and guard it before the call. Deferred
calls and callbacks that erase a parameter contract are rejected.

An equality occupies the relation slot for both parameters. Both keep
their entry values. Use an integer equality between literals or bindings
in an `if` or `while` guard to establish the contract. An early return on
inequality can establish it on the continuing path.

```ts
// @invariant(size === length)
function paired(size: uint16, length: uint16): uint16 {
  return length;
}

function checked(size: uint16, length: uint16): uint16 {
  if (size !== length) {
    return 0;
  }
  return paired(size, length);
}
```

See the [equality verification](verification/kenbi-equality.md) for tested
guards and strict bounds.

`@must_use` produces a Koichiro annotation and C++ `[[nodiscard]]`,
including in C++ headers and the C++ view of a C ABI header. Saving a result
satisfies this contract. The current function-value types carry the signature,
so the compiler rejects taking a function value that would lose a result or
parameter contract. `@nothrow` checks the compiler's source-error
analysis and carries through as C++ `noexcept`. Foreign exceptions have
their own binding contracts.

The checked `import cpp` profile supports `@counted_by(input: count)`,
`@unique(input)`, `@returns_into(input)`, `@nonnull(input)` and
`@nullable` in source comments. Named arguments refer to parameters of the
native C++ definition. The bare `@nullable` marks the returned pointer.
Pair `@list Node { link: next }` with `@drains(head)` on a verified import to
check a native adapter's private linked list and its release loop.
`@lock_class` and `@lock_order` check the acquisition order of two local
POSIX mutexes. `@guarded_by` ties an adapter's scalar field to its sibling
mutex. Use these comments on a verified `import cpp`.
The `@acquires`, `@requires_lock` and `@releases` comments can also verify the
hand-off of a mutex between an adapter and its native helpers.
`@longjmps` and `@longjmps_to` together verify a helper's non-local jump
to the adapter's local `setjmp` landing.
`@realloc(owner: result)` identifies a byte-buffer resize in a verified
`import cpp`. The driver checks both ownership paths with the native
marker disabled in the verification copy.
`@distinct(helper: first, second)` names two read-only pointer parameters
of a private native helper. The checked adapter must call it with addresses
of different local scalar objects.
`@refcounted NativeBuffer { count: refs, retain: retain_buffer, release: release_buffer }`
declares a native struct's share discipline on a checked `import cpp`.
The optional `destroy` field names a separate release-at-zero helper.
Callers use ordinary array and scalar values while Koichiro checks the adapter's
native pointer shares, including retains of borrowed parameters.
See the [verified import guide](cpp-verified-imports.md).
See the [function contract verification](verification/kenbi-function-contracts.md)
and [parameter relation verification](verification/kenbi-parameter-relations.md)
for the tested inputs and native execution results.

## Contracts with default arguments

Supplied arguments keep their contracts when trailing arguments are
omitted. Koichiro also checks the generated call that supplies the defaults.
A default can be a fitting literal or a copy of an earlier parameter.
When an omitted parameter copies a supplied one, the compiler applies its
contract to the supplied value.

```ts
// @invariant(length >= 3)
// @invariant(copy >= 7)
// @invariant(length == copy)
function paired(length: uint16, copy: uint16 = length): uint16 {
  return copy;
}

function result(): uint16 {
  return paired(7);
}
```

In this example an omitted `copy` requires `length >= 7`. A default
expression with side effects is evaluated once in parameter order.
If an invariant constrains a computed default, the checker must be able
to prove the value satisfies the invariant. See the
[default argument verification](verification/kenbi-default-contracts.md)
for the tested forms.

## Updating a parameter with a lower bound

Put `// @maintains` on the line before a simple assignment to an integer parameter with a
constant lower-bound invariant. Koichiro checks the assignment against the
declared lower bound. Use an integer literal or a binding with no
reassignments in the function. When assigning from a binding, a condition
such as `candidate >= -2` can establish the bound before the assignment.

```ts
// @invariant(value >= -2)
function adjust(value: int64, candidate: int64): int64 {
  // @maintains
  value = 18;
  if (candidate >= -2) {
    // @maintains
    value = candidate;
  }
  return value;
}
```

For a computed value, first store it in a separate binding and check that
binding before assigning it. See the [lower-bound assignment verification](verification/kenbi-maintains.md)
for the tested source forms and diagnostics.

## Updating a parameter in a relation

`@maintains` can update the lower operand of a relation between two
parameters. The upper operand keeps its entry value, including when it is
also the lower operand of another relation. Use a binding with no
reassignments as the source. For `start <= end`, assigning `end` itself is
valid. A strict relation requires the source to be strictly below the upper
operand. If the parameter also has a constant lower bound, the assignment
must preserve both constraints.
An inclusive relation between unsigned parameters also accepts zero as
the assigned value.

```ts
// @invariant(start < end)
// @invariant(start >= -2)
function chooseStart(start: int64, end: int64, candidate: int64): int64 {
  if (candidate >= -2 && candidate < end) {
    // @maintains
    start = candidate;
  }
  return start;
}
```

When using an updated parameter to meet another contract, read it into a
fresh local and check that local before the call. This applies to
constant lower bounds and parameter relations. It prevents a guard on an
earlier value from supplying facts about the updated value. See the
[relation assignment verification](verification/kenbi-order-maintains.md)
and [fixed-width verification](verification/kenbi-fixed-width.md).

## Array reference contracts

Use `// @preserves(items)` to declare that a function leaves the storage
managed by an Array parameter in place. Koichiro checks the promise against
the C++ body, including calls that receive a mutable reference. Changing
the scalar payload of an existing Box can preserve storage. Vector growth
or replacing a Box can invalidate references.

```ts
// @preserves(items)
function updateFirst(items: Array<Box<int64>>, value: int64): boolean {
  return items.write(0, value)
}

// @invalidates(items)
function appendItem(items: Array<Box<int64>>, value: int64): boolean {
  return items.push(box(value))
}
```

`@invalidates` declares that the function can invalidate references into
the array. It applies to a parameter passed by mutable borrow. A
`@preserves` parameter can be borrowed or a copy-value Array and must retain
its ownership throughout the call. For a copy-value Array the contract
applies to the parameter's own storage. Both contracts apply to private,
nongeneric named functions with fixed parameters.

List several parameters in one comment, such as `// @preserves(left, right)`.
Generated functions that fill trailing defaults retain the contracts for
supplied parameters. Either annotation makes the reference-validity check
mandatory for the entire generated C++ translation unit. See the
[reference contract verification](verification/kenbi-reference-contracts.md).

## Analysis markers

Add one or more of these annotations before a named function or lexical
block. Each requires the corresponding check across the generated C++
translation unit, including through source imports.

| Annotation | Project check name | Analysis |
| --- | --- | --- |
| `@spatial` | `bounds` | Bounds on supported indexes and sizes |
| `@initcheck` | `initialisation` | Definite initialization |
| `@threadsafe` | `locks` | Lock discipline for APIs the checker models |
| `@typecheck` | `taggedUnions` | Tagged-union member accesses with declared discriminants |
| `@refcheck` | `references` | Invalidation of supported references, pointers and iterators |

```ts
// @threadsafe
function twice(value: int64): int64 {
  return value * 2;
}

function result(): int64 {
  // @typecheck
  {
    return twice(21);
  }
}
```

Bounds and initialization are always required by the native gate. Their
markers record explicit requirements in the KIR and emit the corresponding
file-wide directives. Select checks for a whole project with
`"koichiroChecks": ["locks", "taggedUnions"]` in its JSON, or add checks with
`-koichiro-checks locks,taggedUnions`. Requirements from source, project and
CLI accumulate and survive KIR transport. The gate requires the matching
positive controls, file-wide scope and a clean result. For `@refcheck`, select
a Koichiro build with the reference-validity axis. The current verified
revision at `3f45850` includes it.

The lock check models specific lock operations. The tested checker detects
an unreleased POSIX mutex and the same probe using `std::mutex::lock()`
does not produce that finding. The tagged-union check uses Koichiro
`@variant` contracts, which are written in C++ adapters. Configured
`--safety` requires source-effect models that Koichiro does not yet provide for
the generated C++ path. See [configured safety boundaries](koichiro-configured-safety.md).

See the [analysis axis verification](verification/kenbi-analysis-axes.md) for
the checker revisions, controls, and native reference results.

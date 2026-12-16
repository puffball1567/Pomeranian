# Structural value interfaces

Pomeranian supports named structural interfaces with typed methods and data fields:

```ts
interface Operation {
  run(value: int64): int64
  tag: int64
}

function increment(value: int64): int64 { return value + 1 }
function twice(value: int64): int64 { return value * 2 }

function choose(flag: boolean): Operation {
  if (flag) { return { run: increment, tag: 1 } }
  return { run: twice, tag: 2 }
}

function apply(operation: Operation, value: int64): int64 {
  return operation.run(value) + operation.tag
}

function result(): int64 {
  return apply(choose(true), 5) + apply(choose(false), 5)
}
```

`apply` checks the complete interface shape once and invokes the method stored
in the received value. It does not resolve every call to one implementation.
Method parameter names do not participate in type identity; parameter and result
types do. A method declaration is equivalent to a function-valued field:

```ts
interface Operation {
  run: (value: int64) => int64
  tag: int64
}
```

## Composing contracts

[Record intersections and interface extension](cpp-record-composition.md) reuse
concrete structural members:

```ts
interface Callable { run(value: int64): int64; }
interface Tagged { tag: int64; }
interface Operation extends Callable, Tagged {}
type Equivalent = Callable & Tagged;
```

Named and namespace-qualified structural bases, forward declarations and diamond
graphs use ordinary alias resolution. Matching canonical fields are stored once;
incompatible field or method types reject. The result is still an exact complete
value shape, without an implicit derived-to-base conversion or C++ virtual ABI.

## Representation and value semantics

Interfaces lower to canonical KIR records and ordinary checked function values.
No frontend interface name, RTTI descriptor, vtable allocation, `std::function`,
reference count or hidden object owner is required. Generated C++ uses a value
record with a capture-free function-pointer field. The target compiler can inline
or devirtualize calls when possible; this is not a performance guarantee.

For copyable fields, assigning an interface copies its fields. Replacing a
method or data field in a mutable copy does not change the original. Source
`const` retains the existing
deep-readonly policy. Interfaces can be passed and returned, selected through
conditionals, stored in nested records and fixed arrays, and invoked through
computed value paths. Ordinary function-value restrictions still apply: methods
do not implicitly capture `this`, and capturing closures cannot escape into an
interface. Implementations currently use named functions or capture-free arrows,
not object-literal method shorthand or automatic adaptation of class methods.
The verified interface profile uses copyable data fields and callbacks. Data
fields retain their underlying record ownership rules: an owning string still
has its ordinary copy cost, and a move-only Box is not made copyable by an
interface declaration. No additional owner-bearing payload support is claimed
by these interface tests.

Void methods, aggregate parameters/results and higher-order method signatures
use the same supported function-value types. Interface declarations and aliases
may reference later declarations. Method fields inherit the language's nullable
function-value semantics; `interface` does not add a non-null refinement. Use
the existing null checks, optional calls or coalescing when storing null.

## Checking and boundaries

The current profile requires an exact structural field set. It rejects missing
or extra fields and mismatched method/data types; it does not silently project a
larger object to a smaller interface. Interface names are transparent, not
nominal, and declarations cannot merge. Up to 64 interfaces per file, 64 members
per interface and 64 parameters per method are accepted, subject to existing
type nesting, encoding and module size limits.

Relative module imports can transport interface-bearing function arguments and
results. Each module may declare its own matching structural interface; importing
the interface name itself remains unsupported. Private interface dispatch can
sit behind exported scalar C++ and C APIs. Native C++ library output can also
export interface records through the existing public record/callback adapters:
clients receive readable fields, can call returned methods and can supply
compatible `noexcept` function pointers. This is a matched-toolchain C++ value
API, not a stable cross-toolchain ABI or C++ virtual base class. C linkage still
rejects interface records. Public method signatures containing records also
remain rejected because they would need a stateful callback ABI adapter.

C++ virtual interface inheritance, class `implements`, implicit receiver/state adaptation,
generic interfaces/methods, overloads, readonly/optional member modifiers,
default parameters in method signatures, runtime type assertions and type sets
remain unsupported. Unsupported forms are rejected before C++ compilation.
This is a first usable structural-dispatch profile, not complete TypeScript,
Go-interface or C++ virtual-class semantics.

## Verification

The tests in `internal/cppfrontendtest/interfaces*_test.go` cover two actual
implementations through one checked parameter, method replacement and value-copy
isolation, fixed arrays, nested fields, void and higher-order signatures, source
modules, private dispatch and public interface values through native library
APIs, invalid declarations and
resource limits. The behavioral oracle is independently handwritten Go with
real interface dispatch. Native programs are checked with Koichiro before target
compilation and run in the existing Clang/GCC sanitizer and Valgrind matrix.
Compiler memory tests include accepted and normally rejected source inputs.
Executed results and any runtime exclusions are recorded separately in
`koichiro-compiler-verification.md`.

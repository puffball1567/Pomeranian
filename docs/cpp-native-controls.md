# Native C++ owners in control flow

Catalog-described move-only C++ objects can be constructed, read, mutated,
transferred and replaced in while/for/do loops and integer/string/boolean
switches. Existing native binding contracts and ownership validation apply to
the entire control flow.

```ts
import cpp { Create, Read } from "counter"
function result(): int64 {
  let counter = Create(2)
  for (let i = 0; i < 4; i++) {
    const previous = counter
    counter = Create(Read(previous) + 10)
    if (i % 2 == 0) { continue }
  }
  return Read(counter)
}
```

The [source example](../examples/native-controls.kirsrc),
[binding catalog](../examples/native-controls.bindings.json) and
[C++ class](../examples/native-controls.hpp) return 42. The class stores its
scalar inline without a payload allocation. The native-owner profile still
requires hosted metadata; this example does not establish a freestanding import
profile merely because its particular class does not allocate.

## Ownership and scope

Native values use the existing inline `kir_native_owner<T>` representation and
C++ construction, move and destruction. Copy construction/assignment are
forbidden. Constructors, moves, assignment, destruction and bound methods must
meet the existing nonthrowing traits/signatures. Exact pointer-to-member casts
retain constness, argument widths and overload selection.

Readonly/mutable helper parameters are inferred from their uses. A function
that consumes or rebinds an incoming owner takes ownership, even when the loop
might run zero times. Callers cannot use that binding afterward. A consuming
loop condition requires restoration before every subsequent evaluation.

Loop bodies may temporarily consume an incoming owner when every normal/
continue backedge restores initial availability. Consuming returns leave the
function. Consuming breaks contribute their actual state to the continuation;
a later use requires restoration. Switch fallthrough joins direct dispatch with
the preceding case's state. Labels may transfer a native owner to a consuming
function. An earlier match skips the transfer. See the [native counter
comparison](verification/switch-dispatch.md) for checks of the live and released
object counts. Nested loops and switches retain their own jump targets.

Each native local ends with its lexical scope. Case locals are destroyed before
fallthrough enters the next body; body locals are destroyed on continue or
break. Returning a selected owner transfers it while unselected owned
parameters are destroyed. Callbacks without captures may construct and manage
their own native locals. No user delete/free or lifetime annotation is added.

## Contracts and boundaries

Native constructors/methods retain explicit **trusted**, nonthrowing,
nonescaping binding contracts. Native trait/signature assertions and runtime
memory checks supplement that boundary; admitting native values into controls
does not make arbitrary foreign contracts verified by Koichiro. The checked source
continues to use named constructor/method bindings rather than general native
`new`, member lookup or automatic header import.

Existing native-owner variables can now compose with independent stateful value
arguments in direct nongeneric calls through [stable owner argument
sequencing](cpp-owner-arguments.md). Staging retains owners by reference and
preserves inferred borrow/consume modes. Construct owners in named locals first;
temporary/field/generic/indirect owner arguments retain their separate limits.
Whole-expression alias checks still reject mutating or consuming an owner while
a sibling operand borrows that same owner.

Native values remain private behind scalar/value C++ and C ABI wrappers.
Aggregate/container storage, captured native owners, generic native control
values, public native-owner ABI, arbitrary native reference/owner-valued method
results, inheritance/upcasts, copyable/nonmovable classes
and a freestanding native allocation profile remain unsupported. Try/catch
retains its separate exceptional outer-owner restrictions.

The [common control-value validator](../kir/control_values.go) now recognizes
validated native object descriptors. It does not weaken generic copyability or
other ownership rules. Existing loop/switch flow and native C++ emission supply
execution without runtime join tables, reference counts or new memory flags.
See the [verification report](verification/native-controls.md) for finite Go
comparisons, construction/release counts and memory-tool results.

## Example build

```sh
(
  set -e
  printf '// @koichiro\n'
  go run -buildvcs=false ./tools/pomec -frontend <path-to-frontend> -cpp-bindings examples/native-controls.bindings.json -emit cpp -executable examples/native-controls.kirsrc
  printf '\n// @koichiro\n'
) > program.cpp &&
koichiro --format=json program.cpp -- -std=c++20 -Iexamples &&
clang++ -std=c++20 -O2 -Iexamples program.cpp -o program &&
./program
```

Run the checker successfully before compilation. The verification suite also
checks the generated example with sanitizers and full Valgrind; its report
states the exact enabled checker axes rather than assuming all axes are on.

# Closed generic methods on owning receivers

An owning class can use a generic value parameter while updating its concrete
resource. Arguments complete before the final receiver borrow:

```ts
class Counter {
  owner: Box<int64>
  Read(): int64 { return boxRead(this.owner); }
  Update<T>(next: int64, value: T): T {
    boxWrite(this.owner, next);
    return value;
  }
}
function result(): int64 {
  let counter = new Counter(box(int64(41)));
  const before = counter.Update<int64>(counter.Read() + 1, counter.Read());
  return before + counter.Read() - 41;
}
```

This returns `42`: the two argument observations finish while the value is 41,
then the method writes 42 and returns the independent earlier snapshot.
Type arguments can be explicit, inferred or supplied by an existing default.
No new ownership annotation or source syntax is required.

## Instantiation and storage

The type arguments must be closed, recursively copyable types. Existing scalar,
string, fixed/dynamic array, record, Map and supported callable shapes qualify;
ordinary template constraints remain enforced. Symbolic type parameters are not
treated as closed simply because they have a numeric or comparable constraint.

The receiver and any concrete resource arguments must retain their exact
declared type. A generic value slot cannot specialize into an owner, borrowed
reference, shared/task/channel handle or a container/callable hiding one.
This extends mixed calls with a fixed resource layout; it does not implement
symbolic resource layout specialization.

Each copied argument has private local storage through the invocation. A
generic parameter may read-borrow or consume that snapshot according to its
existing KIR mode. An exclusive generic reference is excluded from this value
snapshot profile. Concrete fresh Box/array/record/bounded/native arguments keep
their independently inferred borrow, mutable-borrow or consume modes. Only
consuming concrete owner parameters move those locals.
[Named concrete owners](cpp-named-owner-methods.md) also retain their original
storage until the final invocation, where all named aliases are checked together.
[Direct owning fields](cpp-field-owner-methods.md) can be read- or mutable-borrowed
with the same final root checks. [Independent temporary fields](cpp-temporary-field-methods.md)
also support consumption; named-record partial moves remain rejected.

The ordinary C++ call emitter performs substitution and emits a native template
call. Staging adds no owner wrapper allocation or reference count. Explicit Box
construction, deep container snapshots and returned value copies retain their
normal costs; generic borrowing does not make a returned container share mutable
storage with its caller.

## Composition and limits

Named receivers keep their final late borrow, so arguments can read or perform
completed nested mutations before the body starts. Fresh receivers are created
once before explicit arguments and retained through the invocation. Omitted
value arguments use the existing generic/default adapters and execute after
explicit values. Existing fully packed concrete rest arguments can participate.
Independent owning results retain ordinary transfers and destruction.

NoConsume, const roots, live references, moved-state checks, named-record partial
move restrictions and enclosing-expression conflicts remain active. Stateful
symbolic mixed calls inside a generic body still need a context-aware proof;
ordinary pure forwarding retains its existing rules. Saved/indirect owning
methods, general resource type arguments and escaping reference results are
separate profiles. Native libraries retain their explicit import contracts.

Synchronous array algorithms also accept
[direct generic method callbacks](cpp-borrowed-callback-inference.md). Their
closed types infer from the array operands before constructing a private
borrowed receiver environment; no escaping callable value is created.

See [the CLI example](../examples/generic-owner-methods.kirsrc),
[concrete generic resource calls](cpp-generic-owners.md),
[fresh argument modes](cpp-fresh-arguments.md),
[temporary receivers](cpp-temporary-receivers.md) and
[verification](verification/generic-owner-methods.md).

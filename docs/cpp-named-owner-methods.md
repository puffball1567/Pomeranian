# Named owners in instance method calls

An owning method can receive an existing owner while other arguments observe
the receiver. The compiler retains the original storage without copying it:

```ts
class Counter {
  owner: Box<int64>
  Read(): int64 { return boxRead(this.owner); }
  Adopt(next: Box<int64>, value: int64): int64 {
    boxWrite(next, value);
    this.owner = next;
    return this.Read();
  }
}
function result(): int64 {
  let counter = new Counter(box(int64(40)));
  const replacement: Box<int64> = box(0);
  return counter.Adopt(replacement, counter.Read() + 2);
}
```

This returns `42`. Binding `replacement` does not move or duplicate its payload.
The value argument finishes first, and the method then takes ownership of the
replacement. The former field owner is released automatically. The source name
cannot be reused after that transfer.

## Passing modes and evaluation

The method body determines how a concrete owner parameter is passed:

- Read borrowing preserves the named owner for later caller use.
- Mutable borrowing updates the original storage and requires a mutable source.
- Consumption moves the owner at the final invocation and invalidates its source
  name. A returned independent owner can remain live after the call.

Whole named Box, owning-array, owning-record, bounded and native arguments use
references to their existing storage. Fresh arguments retain their private local
owners. All independent value expressions finish in source order before the
final parameter borrows and transfers. A fresh receiver is created once before
those arguments; a named receiver keeps its existing stable binding.

A later value expression can read or complete an update of a retained owner
before the final call. Consuming that owner during argument evaluation instead
makes the final binding invalid and is rejected. Final argument aliases are
checked together: repeated readonly uses are allowed, while a mutable borrow
or transfer conflicts with another use of the same whole owner. The receiver
participates in that same final alias check.

For example, a readonly `cell.Same(cell)` is permitted when both parameters only
observe it. A method that mutates its receiver cannot simultaneously borrow that
same owner through another parameter. Distinct named owners remain independent.
Completed argument effects remain visible to the alias check of an enclosing
expression that does not provide its own sequencing.

## Composition and limits

Existing default adapters and closed generic value instantiations retain the
same modes and NoConsume receiver contract. A consuming adapter can forward its
owned parameter; a borrowed parameter cannot be promoted to consumption. Const
roots, live Ref observations and post-transfer uses retain their ordinary checks.

Direct Box/owning-array fields use the [field borrowing profile](cpp-field-owner-methods.md)
and are not silently extracted or transferred. References, shared handles,
tasks, channels, symbolic generic lifetimes and saved/indirect owning calls keep
their separate restrictions. Native imports retain their explicit ownership
contracts; no raw aliasing contract is inferred from C++ declarations here.

The C++ emitter binds named owners with references, moves them only for consuming
parameters and retains temporary owners until the call completes. It introduces
no heap control block or reference count. Explicit construction and copied value
arguments retain their normal costs; retaining a name does not clone its resource.

See [the CLI example](../examples/named-owner-methods.kirsrc),
[fresh arguments](cpp-fresh-arguments.md),
[closed generic methods](cpp-generic-owner-methods.md) and
[verification results](verification/named-owner-methods.md).

# Source value-class operators

Root source classes can declare readonly value operators using TS-like method
syntax:

```ts
class Distance {
  readonly amount: uint64 = 0

  operator +(other: Distance): Distance {
    return new Distance(this.amount + other.amount);
  }

  operator ==(other: Distance): boolean {
    return this.amount == other.amount;
  }
}

function result(): int64 {
  const total = new Distance(uint64(20)) + new Distance(uint64(22));
  if (total != new Distance(uint64(42))) return -1;
  return int64(total.amount);
}
```

The [runnable example](../examples/class-operators/main.kirsrc) uses the public
source driver. Explicit constructors preserve nominal class identity; an
unrelated record with matching fields is not an interchangeable operand.

## Selection and evaluation

Supported unary declarations are `+`, `-`, `!` and `~`. Supported binary
declarations are `+`, `-`, `*`, `/`, `%`, `&`, `|`, `^`, `<<`, `>>`, `==`, `!=`,
`<`, `<=`, `>` and `>=`. Unary declarations have no explicit operand parameter;
binary declarations have one. Comparison and logical-not results must be
`boolean`. Other results may be any accepted fixed value type.

Selection uses the left operand's nominal source class and the existing exact
value-method overload rules. Unary and binary forms can share a token. Binary
overloads can accept different fixed scalar or class types. Arguments evaluate
once in left-to-right order. There is no commutative lookup, reversed-operand
search or implicit C++ conversion search.

When a class declares `==` without declaring `!=`, inequality calls that equality
operator once and negates its result. A declared `!=` takes precedence. Equality
may deliberately differ from field-wise equality. Other comparisons are not
synthesized from each other. Operators on primitive fields retain Pomeranian's
existing arithmetic rules; declaring an operator does not change those rules
to C++ signed-overflow behavior.

## Value and lifetime contract

The receiver is readonly, like existing value methods. Operands and results must
be fixed, nonallocating value representations: booleans, fixed integers, floating
values, supported native enums, or fixed arrays/records/classes composed of
those types. Managed strings, owners, containers and callables are not accepted
in operator signatures. Operator bodies can use existing automatically managed
locals, including `box`, and return a fixed value after cleanup.

Declarations cannot be static, generic, defaulted or variadic. Mutating `this`
rejects. Compound assignment and increment/decrement on these classes reject;
they are not silently rewritten into a user-declared `+` or `-`. Overloaded
`&&` and `||` reject, preserving the existing logical short-circuit contract.
An ordinary method named `operator()` remains an ordinary named method.

## Explicit scalar conversions

A readonly `operator as()` declares one exact numeric or boolean target.
Its use corresponds to a C++ `explicit operator T() const`.

```ts
class Reading {
  value: int32_t;
  operator as(): int32_t { return this.value * 2; }
  operator as(): boolean { return this.value > 0; }
}

export c function readCode(n: int32_t): int32_t {
  const r = new Reading(n);
  if (r) { return r as int32_t; }
  return 0;
}
```

`int32_t(r)` also selects the numeric conversion. The receiver is evaluated
once. Equivalent target aliases select the same declaration, so declaring
both forms is an error. Assignments and arithmetic do not implicitly select
these conversions.

Boolean conditions in branches, loops, `?:`, `&&`, `||` and `!` can select
`operator as(): boolean`. Logical operators retain short-circuit evaluation.
A declared `operator !` takes precedence over converting its operand to boolean.

The exported C signature above contains only scalar types. Both C and C++
clients can include the generated header without knowing the class layout.
See [native conversion imports](cpp-native-scalar-conversions.md) for calls
to conversion members of external C++ classes and the
[verification results](verification/record-storage-and-conversions.md) for
the C11 and C++20 client tests.

## Representation and remaining native scope

The frontend lowers operators to ordinary typed KIR functions and calls using
the existing value-method machinery. Serialized KIR carries no new operator
node. Generated C++ uses the existing private value-record representation;
there is no runtime operator registry, dynamic dispatch or generic dictionary.
An operator declaration does not itself introduce a managed heap allocation.
Copies and arithmetic costs follow the existing value representation and body.

This implements source value-class expressions. It does not publish a native
C++ `operator+` ABI or enable infix expressions on imported owners. Separate
[native operator imports](cpp-native-operators.md) bind reviewed C++ member
operators as named calls. Free/friend operators, general conversions, reference-valued
operands/results, owned-resource signatures, class templates, mutation
operators, call/index operators and general C++ overload/conversion rules remain
separate work. Root class declarations retain the existing dependency-module
class restriction.

Parsing stays in `frontend/cpp/classes.cpp`; declaration validation and expression
selection live in `frontend/cpp/class_operators.cpp`. Existing checking dispatch
selects that helper, while KIR validation and C++ emission remain independent of
the source spelling. See [executed verification](verification/class-operators.md).

# Single inheritance and local base references

Declare the base class first. Mark a replaceable method with `virtual` and its
implementation in a derived class with `override`. This program returns `42`.
The base reference observes the update to `item.id` and calls the derived method.

```ts
class Base {
    id: int64;
    virtual score(): int64 { return this.id; }
}

class Scaled extends Base {
    factor: int64;
    override score(): int64 { return this.id * this.factor; }
}

function result(): int64 {
    let item = new Scaled(13, 3);
    const view: CppRef<Base> = item;
    item.id++;
    return view.score();
}
```

## Construction, lookup and lifetime

- The implicit constructor takes inherited fields in declaration order, then
  the derived fields. Inherited `readonly` fields keep their write restrictions.
- A local `const view: CppRef<Base> = item` requires a named instance created
  with `new` in the current or an enclosing scope. An unrelated class with
  identical fields cannot serve as the derived class. The view exposes only
  base fields and methods. Assigning to a field through the view is an error.
- An override must match the method's parameter types, arity and result.
  Inherited methods that call a virtual method on `this` also see the override.
  Each view has one statically known concrete receiver. The frontend checks
  member lookup against the base, then specializes calls for that receiver
  before KIR record lowering. Creating the view allocates no storage and
  takes no snapshot. An ordinary method still reads a by-value receiver.
- A [scoped destructor](cpp-class-destructors.md) runs for the derived part
  before the base part. A return from the derived destructor still reaches
  base cleanup. The base destructor sees final base fields and uses base
  dispatch. A derived class without its own destructor inherits base cleanup.
- Koichiro checks generated code before native compilation. An erased local
  base view creates no native pointer. Cleanup guards additionally require
  file-wide reference checks.

## Limits

The current subset covers one direct base, scalar fields, field-order
construction and distinct, non-generic instance methods with scalar parameters
and scalar or void results. Accessors, overloaded instance methods, explicit
constructors, `super`, multilevel and multiple inheritance are outside this
subset. Views cannot be copied, returned or passed as arguments. Selecting
an unknown derived type at runtime and exposing C++ class layouts or vtables
across an ABI boundary remain open. Use a hosted build. The current
`-freestanding` signature check rejects the generated class factories.

## Verification

The [source fixture](../internal/cppfrontendtest/testdata/class_inheritance/main.pome)
and [handwritten C++20 reference](../internal/cppfrontendtest/testdata/class_inheritance/reference.cpp)
exercise two derived types, calls through a base reference, nested virtual
calls, writes after binding, early return, handled errors and destructor order.
The C++ reference uses native virtual methods and a virtual destructor.
See the [toolchain and results](verification/koichiro-v0.4.3.md#single-inheritance-follow-up)
for the comparison, rejection and memory checks.

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendClassInherit' -count=1 -timeout=25m -v
```

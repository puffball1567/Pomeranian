# Source value methods

The C++ source frontend accepts a named function whose first parameter is
`this`. A call on a value passes an independent receiver value as that first
argument. The existing KIR direct-call representation and C++ value types are
used; no method object or new runtime dispatch is required.

```ts
type Point = { x: int64, y: int64 };

function move(this: Point, dx: int64 = 1): Point {
  return { x: this.x + dx, y: this.y };
}

function result(): int64 {
  const original: Point = { x: 4, y: 2 };
  const changed = original.move();
  return original.x + changed.x;
}
```

The receiver can currently be a supported scalar, fixed array, structural
record or owning byte string. Method calls can chain; trailing default
parameters use the same checked adapters as ordinary function calls and can
read the receiver. Literal integer, boolean, string and nonempty fixed-array
receivers also work in discarded call statements, such as `true.check()` or
`[1, 2].total()`. Array destructuring assignments keep their existing syntax;
bare non-call expressions remain rejected as statements. A callable record
field of the same name takes precedence over a value-method
function. The explicit `this` parameter cannot have a default value or appear
on an arrow declaration. A non-method function cannot be called with member
syntax. Type mismatch, missing method and local-name shadowing are rejected.
Shadowing also applies inside nested arrows and their default arguments.
Callable record fields retain precedence there, even when a mutable local
variable has the same spelling as the field. These lexical checks introduce
no captured runtime value for the member name.

Integer literal receivers such as `42.total()`, `0x2a.total()` and
`1_000.total()` keep the member separator distinct from a decimal point.
Identifier starts, including `_` and names such as `eWord`, begin a member.
Numeric exponent continuations retain numeric precedence: `1.e2` and `1.e+2`
are floating literals. Parenthesize the receiver when a member name would be
ambiguous with an exponent, for example `(1).e2()`.

Methods can share a source name when their receiver types differ:

```ts
function total(this: Point): int64 {
  return this.x + this.y;
}

function total(this: [2]int64): int64 {
  return this[0] + this[1];
}

function total(this: string): int64 {
  return len(this);
}
```

The receiver's exact checked type narrows the functions before KIR emission.
Transparent aliases and records with the same canonical field shape refer
to the same receiver type. Declarations with identical receiver and explicit
parameter types are duplicates, even if results or default expressions differ.
Different integer widths and fixed-array extents are distinct. There
is no implicit receiver conversion. A method
group cannot share its name with an ordinary function or module constant.

## Exact argument overloads

Methods on the same receiver type can differ by explicit argument types or
arity:

```ts
function pick(this: int64, value: int64 = this % 3): int64 {
  return this + value;
}
function pick(this: int64, value: boolean): int64 {
  return value ? this + 7 : this - 7;
}
function pick(this: int64, left: int64, right: int64): int64 {
  return this + left - right;
}

function result(): int64 {
  return 10.pick() + 10.pick(true) + 10.pick(3, 1);
}
```

Calls first filter exact receiver types and allowed arities, including omitted
trailing defaults. If multiple candidates remain, checked explicit arguments
must match their parameter types exactly. There is no conversion ranking,
return-type ranking or preference for fewer omitted defaults. Multiple matches
are an error; for example, `pick()` is ambiguous when both an integer and a
boolean overload supply defaults for their first explicit parameter.

Candidates narrow left to right. When the remaining candidates agree on an
argument's type, it supplies ordinary contextual typing, including for empty
arrays and nullable callbacks. Otherwise, that expression must establish its
own type. Without such context, integer literals use `int64`; write `int32(2)`
to select a narrow overload.
Explicitly typed arrays, records and function values also select overloads.
A contextless `null` cannot choose between different callback signatures.
Arguments are checked once and their runtime effects are not evaluated during
selection. Selected calls retain the existing receiver-first, left-to-right
argument evaluation and default-adapter behavior.

An overloaded name is called using member syntax, such as `point.total()`;
the bare function call `total(point)` and function value `const f = total`
are rejected. A method with only one declaration still has its ordinary
function-call form. Export an overloaded method through a separately named
wrapper:

```ts
export function pointTotal(p: Point): int64 {
  return p.total();
}
```

Direct public overload names are currently rejected.

## Scope-bound method values

A `const` declaration can select a value method without calling it. The
receiver is evaluated exactly once at that declaration and saved as an
independent value. Later changes to the original receiver do not affect it:

```ts
function add(this: Point, delta: int64 = this.y): int64 {
  this.x += delta;
  return this.x + this.y;
}

function result(): int64 {
  let point: Point = { x: 10, y: 2 };
  const addPoint: (delta: int64) => int64 = point.add;
  const alias = addPoint;
  point.x = 100;
  const values = map([1, 2], alias);
  return addPoint() + alias(1) + values[0] + values[1];
}
```

The visible signature excludes `this`. Each invocation passes a new value
copy of the saved receiver, so mutation of `this` in one invocation does not
change the next invocation's input. Receiver-dependent default arguments use
that saved receiver. Exact receiver-type overload selection and callable
record-field precedence are unchanged. Receiver expressions can be mutable
values, literals, selected elements/fields or computed expressions; checks and
effects occur even when the method is never invoked.

If more than one declaration matches the receiver type, the binding must have
a function type annotation. Its complete explicit parameter and result types
select one declaration without evaluating defaults:

```ts
const numeric: (value: int64) => int64 = 10.pick;
const alias = numeric;
const nested = (value: int64 = alias()): int64 => numeric(value);
```

Defaults are retained after selection, so `numeric()` remains valid here.
An absent or nonmatching annotation is rejected rather than choosing a method
from its declaration order. A single receiver-matching declaration still
allows an inferred binding.

Scope-bound methods and existing immutable captured arrows can have further
`const` aliases. These aliases preserve their original environment and default
argument adapters, including under later lexical shadowing. Type annotations
describe the visible, fully explicit call signature. Fixed-array algorithms
accept these bindings as synchronous callbacks and supply every declared
callback argument; they do not apply defaults.

The binding lowers to a private receiver snapshot and ordinary KIR calls or
an explicit callback environment prefix. It does not allocate a closure object
or require user release. Owning receiver values such as strings still use
their existing automatic value management and can allocate when copied.
Direct scalar/fixed-array/record method invocations also compose with the
bounded freestanding profile without a runtime function-pointer binding.
Another local arrow can capture and invoke a bound method or its alias,
including from a default expression. The saved receiver is passed as an
immutable environment value; nested calls retain the selected method and do
not reevaluate the original receiver expression. See
[nested immutable captures](cpp-local-defaults.md).

This remains a nonescaping representation: `let` method bindings, returning
the callable, storing it in an array/record, passing it to arbitrary callback
parameters are rejected. [Optional calls](cpp-captured-optional-defaults.md)
retain trailing defaults for non-generic fixed-arity saved methods and aliases.
General escaping environments and
shared/mutable capture semantics require separate lifetime support.

Chaining reuses checked receiver expressions instead of restarting type
checking for every preceding call. A regression fixture covers 48 successive
method calls within the existing expression-size limits. The checked-value
and lexical-shadow markers are private compiler nodes removed before KIR
emission.

This is a value-method subset, not C++ member-function import. A receiver is
copied by value and cannot mutate the caller's original value. Escaping bound
method values, C++ implicit conversion/overload ranking, native C++
class ABI and runtime-selected virtual receivers remain open.
[Source class inheritance](cpp-class-inheritance.md) supports local base
views with statically known receivers.

The executable test compares 203 inputs, including both signed 64-bit
extremes, against a separately handwritten Go implementation at Clang O0 and
O2 with UBSan. Compiler and generated-program memory checks run under
ASan/UBSan, standalone LSan and Valgrind; see
[recorded verification](koichiro-compiler-verification.md).

## Nominal source value classes

The frontend also accepts a first value-class subset:

```ts
class Point {
  x: int64;
  y: int64 = 4;

  moved(delta: int64 = this.x): Point {
    return new Point(this.x + delta, this.y - delta);
  }

  total(): int64 {
    return this.x + this.y;
  }
}

function result(): int64 {
  let original = new Point(3);
  const saved = original;
  const moved = original.moved(2);
  original.x = 10;
  return saved.total() + moved.total(); // 14
}
```

Without an explicit constructor, construction supplies fields in declaration order. All fields have explicit
types; trailing field initializers become constructor defaults. No field is
silently left uninitialized. Empty classes and semicolon-free member declarations
are supported. Methods declare typed parameters/results with ordinary bodies;
the compiler supplies the first `this` parameter internally. Existing method
defaults, member-call chaining and scope-bound receiver snapshots also apply.
Class methods have class-qualified compiler identities and a separate member
namespace. Free functions, module constants and local variables may have the
same spelling without interfering with member calls or bound member values.
Distinct classes can use the same method name through exact receiver-type
selection. Bare free-function calls do not expose a class's member function.
Same-class method overloads select exact explicit parameter types and accepted
arities. Bound references require a complete function type annotation to select
an overload; the selected reference retains its receiver snapshot and defaults.
Duplicate signatures (including transparent aliases), ambiguous defaults and
unmatched calls are diagnosed. There is no C++ implicit-conversion ranking.
Explicit standalone
`function method(this: Type, ...)` declarations retain their existing lexical
shadowing rules.

These are **value classes**, not JavaScript reference objects. Assignment,
function arguments/results, fixed-array elements and nested fields carry
independent values. Owning strings retain automatic C++ lifetime management.
Mutable local bindings allow checked field/index updates; `const` snapshots and
method receivers are deeply read-only. To update through a method, return an
updated value and assign it explicitly. Writing `this.x` or assigning `this`
inside a class receiver method is rejected rather than silently changing a copy.

Class names establish nominal source identity: two classes with identical fields
are not interchangeable. Structural literals cannot fabricate class instances,
and class values cannot silently become a structurally equivalent record.
Identity is preserved in aliases, nested aggregates, callback signatures and
exact-type overload selection. Forward declarations resolve through the existing
dependency checker; recursive by-value storage is rejected. `new Alias(...)`
selects the aliased class's constructor. Record spreads/destructuring can
extract structural field values, but do not construct a class instance.

After source checking, the frontend erases nominal types into existing structural
KIR value storage. No runtime type tag, garbage collector or user allocation/free
operation is introduced. Generated C++ currently uses the existing aggregate
representation and free functions, not native class declarations/member functions.
Separate-object library exports expose structural public value storage; this
does **not** establish native C++ class ABI identity or native class imports.

Custom constructor bodies have the checked subset described below. Explicit
`public` member modifiers are accepted. Local scalar-field classes can use
[scoped destructors](cpp-class-destructors.md) and
[single inheritance](cpp-class-inheritance.md). Private/protected access
control, shared reference identity and a native public class ABI remain open.
Owning hosted strings can allocate; this subset does not prove bounded allocation,
whole-program stack bounds or hard real-time execution. Existing limits include
64 classes per source, 64 fields and 64 explicit constructor overloads per class,
bounded canonical type encoding and
4096 scalar storage units per aggregate. The source plan remains partial.
Class-factory expansion has a 262,144-token generation limit, so repeated field
defaults cannot grow unchecked across overloads. Exceeding either overload or
expansion limits returns a diagnostic without generating KIR.

### Qualified static class methods

Static methods provide class-qualified functions without a receiver or object
construction:

```ts
class Point {
  readonly x: int64;
  readonly y: int64;
  static make(x: int64, y: int64 = 0): Point { return new Point(x, y); }
  static magnitude(x: int64): int64 { return x < 0 ? -x : x; }
}
type Alias = Point;
function result(): int64 {
  const point: Point = Alias.make(3);
  const magnitude: (x: int64) => int64 = Point.magnitude;
  return magnitude(point.x);
}
```

Class names and transparent class aliases accept dot or static string-literal
member selection (`Alias["make"](3)`). A class qualifier is not a runtime value:
there is no dynamic member lookup, implicit instance construction or evaluation
of instance field defaults. The method has only its declared arguments and
cannot declare or use a `this` receiver. Recursive/forward qualified calls are
checked as ordinary function calls.

Same-class static overloads select exact parameter types and accepted arities.
Contextual aggregate/callback arguments, defaults and ordinary owning class,
record, array, string, scalar or function results use existing checks. Return
types alone do not distinguish overloads. An overloaded method reference needs
a complete function type context. Stored callable values carry the full
signature, not declaration-site default arguments; omitted defaults work on
qualified named calls, not on a saved ordinary function value. Static callables
can be passed, returned, used in callback tables/records and selected lazily
without an instance-bound snapshot.

Array algorithms do not infer a complete overloaded callback signature from
their input elements. Select it first with a typed binding, then pass that
binding, for example `const f: (x: int64) => int64 = Point.magnitude; map([1, 2], f)`.

Free functions and lexical bindings with the same unqualified method spelling
do not alter a qualified static call. Static/instance methods, getters and fields
must not collide by name; overloading within the static group remains allowed.
An instance cannot call a static method through member syntax, and a class
qualifier cannot call an instance method. Separately named public wrappers may
export static operations through existing library output.

At most 64 static method/getter/constant/setter declarations (including method overloads) are accepted per
class. Excess declarations are diagnosed before KIR generation. Mutable or runtime-initialized static fields,
static constructor blocks, inheritance-based lookup and
native public C++ class ABI remain unsupported. `static` is contextual: an
ordinary instance field or method named `static` still works. This is checked
source sugar for functions, not runtime metaclasses or native class declarations.

### Qualified static class getters

Static getters expose computed values without constructing an instance:

```ts
type Action = (x: int64) => int64;
function add(x: int64): int64 { return x + 3; }
class Catalog {
  public static get label(): string { return "sample"; }
  static get action(): Action { return add; }
  static read(x: int64 = len(Catalog.label)): int64 { return x; }
}
type Alias = Catalog;
function result(): int64 {
  const saved: Action = Alias["action"];
  return Catalog.action(4) + saved(5) + Catalog.read();
}
```

Each reached dot or string-literal-key read calls the accessor once. There is
no cached value, static storage, implicit instance, or receiver binding. Reads
inside defaults, constructors, instance methods, callbacks and public wrappers
use the same typed expression rules. Unreached conditional/short-circuit reads
do not execute. Getters accept no parameters and must return a non-void value.

Scalar, string, array, record, nominal class and function results retain ordinary
owning-value semantics. A saved result is independent of later reads. Parentheses
after a getter read invoke the **returned function**, not the getter; the callee
is read before arguments, and indirect-call arity/types apply. Declaration-site
defaults of the returned function are not retained. Optional calls skip arguments
when the returned function is null, and null coalescing evaluates only a reached
fallback. A scalar getter cannot be called or assigned a function type.

Getter declarations share the existing member namespace and static declaration
limit. Duplicate getters, getter/method/field collisions, instance access to a
static getter, dynamic keys and assignments through the class qualifier are
rejected before KIR generation. Explicitly saved mutable owning results can be
changed normally. These are runtime computed reads, not compile-time module
constant expressions or native C++ class accessors.
[Static setters](cpp-class-static-setters.md) use ordinary checked calls;
mutable static storage and native public class ABI remain separate work.

### Qualified static class constants

`static readonly` fields with typed constant initializers are class-scoped
compile-time values. `public static readonly` is also accepted:

```ts
type Alias = Limits;
class Limits {
  public static readonly capacity: uint8 = 3;
  static readonly defaults: [Alias.capacity]int64 = [3, -7, 9];
  values: [Limits.capacity]int64 = Limits.defaults;
  constructor(readonly id: int64 = Limits.defaults[1]) {}
}
const WIDTH: int64 = int64(Alias["capacity"]);
type Row = [WIDTH]int64;
```

Constants accept fixed-width integers, booleans, byte strings and fixed
arrays/records composed of those values. The existing module-constant expression
rules, integer widths, lazy folding and expansion limits apply. Forward class,
alias, type and constant references are dependency-ordered, including constants
used in the declaring class's own array field extents. Cyclic type/value
dependencies and invalid evaluated operations are diagnosed before KIR output.
Class qualification does not require an already-completed instance layout.

Constants have no receiver, address/shared object identity, writable static
storage or runtime initializer. Typed values are substituted before KIR output;
they add no synthetic getter or initialization function. Defaults, lexical
callbacks and named public library wrappers use the same values. Class/alias
dot and string-literal-key reads are equivalent. Assignments through that
qualifier, including descendant array/record writes, are rejected; explicitly
saved mutable owning copies may be changed independently.

Methods, getters and constants share the 64-static-declaration cap and existing
member-name collision checks. Constants do not consume the separate 64-instance
field cap or become constructor parameters/instance members. User/native runtime
calls, static getter reads, callable values, constructor-created objects and
runtime or mutable static fields are not constant initializers. This is a
compile-time value facility, not JavaScript/TypeScript's general runtime
`static readonly` initialization behavior or a native C++ static-field ABI.

Scalar/fixed-scalar-array constants can be used in the bounded freestanding
profile with its normal array/record limits. Hosted owning string uses still
require the hosted runtime. The freestanding test audits the generated core
object for undefined symbols and writable static storage; it does not establish
target-specific hardware or execution-time guarantees.

### Readonly class fields

`readonly` applies to an individual owning field, not to the whole object:

```ts
class Document {
  readonly title: string;
  readonly lines: [2]string;
  edits: int64 = 0;
}
let document = new Document("Guide", ["first", "second"]);
document.edits++;
let lines = document.lines;
lines[0] = "detached copy";
// document.title = "Other" and document.lines[0] = "Other" are rejected.
```

Generated field-order constructors accept readonly fields and their trailing
defaults normally. Explicit constructor bodies may initialize and update their
own readonly fields within the existing complete-initialization rules, including
checked branch/switch groups. An incomplete field still cannot be read merely
because it is readonly. A constructor cannot mutate a nested class's readonly
field; that nested class controls its own construction.

After construction, assignments, compound updates, increment/decrement,
destructuring targets and loop actions cannot write through a readonly field.
This includes descendant field/index paths. Unlike TypeScript's shallow
`readonly` reference properties, owning value-path writes replace part of the
stored field value and are rejected. A detached array/record copy remains
mutable; a detached class still enforces its own nominal readonly fields.
Transparent aliases and nested arrays/records/classes retain these checks.
Replacing an entire value in a mutable binding or mutable containing field is
allowed; readonly does not freeze its containing variable.

Field reads, getters, methods and receiver-dependent defaults behave normally.
Unrelated classes with the same storage layout keep separate policies. The
spelling `readonly` is contextual: an ordinary field named `readonly` works.
Readonly methods/accessors and private/protected access control remain
unsupported. Explicit public modifiers and constructor properties are described
below.

This is source checking, not a runtime flag or a native C++ `const`-field ABI.
Policies are erased after nominal checking, leaving existing owning KIR storage
and automatic C++ lifetime management. Separately compiled C++ clients receive
structural public values; they are not constrained by this source-language
modifier. Foreign/native mutation boundaries require their own contracts.

### Read-only class getters

For [owning class receivers](cpp-class-setters.md#owning-class-receivers),
getters use explicit read-only KIR borrows. Ordinary methods
[infer nonconsuming read-only or mutable borrows](cpp-owned-methods.md). Their
setters use checked mutable borrows. The move-only receiver stays owned by its caller;
ordinary value snapshot rules continue to apply to copyable class storage.

Computed properties use a typed, parameter-free getter:

```ts
class Counter {
  value: int64;
  get total(): int64 { return this.value + 2; }
}
let counter: Counter = new Counter(5);
const saved: int64 = counter.total;
counter.value += 3;
// saved is 7; counter["total"] is now 10.
```

A getter creates no storage field. Every reached read invokes its checked body;
dot access and a static string-key access are equivalent. The receiver is
evaluated once. Getter calls are not memoized or assumed pure: native effects in
the body retain source ordering, and short-circuit expressions skip unreached
reads. Transparent class aliases preserve nominal member selection.

The receiver is deeply read-only, as for value methods. Returned strings,
fixed arrays, records and class values are independently owned copies, not
writable references into the receiver. Assigning to a getter-only property, updating its
returned array through the property path, or mutating `this` is rejected.
Saving `const saved = object.total` saves the computed value, not a bound method.

A getter may return a function value. `object.action(argument)` first reads
that function and then invokes it with checked arguments; saving `object.action`
saves the returned callable, not a receiver-bound method. Calling a scalar
getter as `object.total()` is rejected. Getter results retain contextual integer,
aggregate and function types. Receiver-dependent method defaults may read them.

Getters have no explicit parameters and cannot return `void`. Fields, methods
and accessors share a member namespace: duplicate properties and mixed member-name
collisions are diagnosed. One matching [instance setter](cpp-class-setters.md)
may share a getter's property name and type. Ordinary fields or methods named
`get` or `set` still work. Constructor bodies may read
a getter only after every field of `this` is initialized, even when the getter
itself reads fewer fields.

Public wrapper functions can expose computed values across separately compiled
objects. This uses existing structural public storage, not native C++ class ABI
identity. Inheritance and reference-object identity remain pending. Setter
properties use checked value replacement rather than shared reference mutation.

### Constructor parameter properties and public members

Constructor parameters marked `public`, `readonly`, or `public readonly`
declare and initialize an owning class field with the same name and type:

```ts
class Point {
  public constructor(readonly id: int64, public value: int64 = id + 1) {
    this.value += 2;
  }
  public get total(): int64 { return this.id + this.value; }
}
function result(): int64 { return new Point(3).total; }
```

Ordinary parameters remain local parameters, not fields. Property parameters
need a simple name and explicit value type; destructured properties and
private/protected properties are rejected. Public modifiers also work on
ordinary fields, readonly fields, methods, static methods, getters and
constructors. `public` and `readonly` remain usable as ordinary parameter or
member names where the following syntax identifies a name rather than a modifier.

Argument/default expressions run first, followed by declaration-order field
defaults, property initialization in parameter order, and the user body.
Properties start initialized, so complete early returns and dependent body
reads work normally. Changing a parameter in the body does not change its field;
owning arrays, records and strings retain independent value copies. Readonly
property fields follow the same post-construction descendant-write restrictions
as ordinary readonly fields, with construction-time updates still allowed.

Exact overloads may redeclare a shared property with compatible resolved types
and the same readonly policy. The first declaration establishes the field type;
later initialization is checked against it. An overload without a property
parameter must initialize the field in its body. Duplicate properties in one
signature, clashes with ordinary fields/methods/getters, inconsistent readonly
policies and incomplete initialization are rejected. Property fields count
toward the existing 64-field limit. Modifiers and initialization sugar disappear
before KIR; no new runtime flag, hidden allocation or manual release is added.

This does not preserve nominal class identity or readonly qualifiers in native
C++ public headers: the existing separate-object API is still structural value
storage, not a native class ABI.

### Explicit constructors and initialization

Multiple explicit constructors can coexist when their full parameter-type
sequences differ. `new` uses the existing exact-type/arity overload resolver;
only the selected constructor applies its parameter defaults and initialization
body. Fields/defaults and complete-initialization checks apply independently to
every body, including unused overloads. Defaults do not distinguish otherwise
identical signatures. Calls with no uniquely selected overload are rejected,
rather than choosing the first declaration. Constructor delegation is not yet
supported. With no explicit constructor, the implicit field-order constructor
retains its existing behavior.

```ts
class Message {
  text: string;
  constructor(text: string) { this.text = text; }
  constructor(value: int64) { this.text = formatInteger(value); }
  size(): int64 { return len(this.text); }
  size(suffix: string): int64 { return len(this.text) + len(suffix); }
}
function result(): int64 {
  const message = new Message(42);
  const measure: (suffix: string) => int64 = message.size;
  return measure("!");
}
```

```ts
class Counter {
  value: int64;
  label: string = "counter";

  constructor(initial: int64 = 0) {
    this.value = initial;
    this.label += "!";
    if (initial < 0) {
      this.value = 0;
    }
  }

  read(): int64 {
    return this.value;
  }
}

function result(): int64 {
  return new Counter(12).read();
}
```

Explicit constructor parameters replace the implicit field-order argument list.
Ordinary typed parameters and trailing parameter defaults apply; constructors
do not declare a return type or a `this` parameter. Constructor overloads select
exact argument types and accepted arities; ambiguous defaults are rejected.
A class alias selects the same constructor set and preserves nominal
source identity.

Field initializers run once per construction, in declaration order, before the
body. They may read already initialized fields through `this.field`; reading a
later or otherwise uninitialized field is rejected. Required fields can receive
an unconditional whole-field assignment at the outermost constructor-body level,
or complete assignment-only block/decision-tree initialization:

```ts
class Pair {
  x: int64;
  y: int64;
  constructor(n: int64) {
    if (n < 0) {
      this.y = n - 1;
      this.x = n;
    } else if (n == 0) {
      this.x = 0;
      this.y = 1;
    } else {
      this.x = n;
      this.y = n + 1;
    }
    this.y += this.x;
  }
}
```

Each leaf must completely initialize the same nonempty set of previously
uninitialized whole fields. First assignments and later updates retain source
order; a later initializer can read a field initialized earlier in that leaf.
The same group may update already initialized fields, including owning strings,
arrays, records, narrow integers, booleans and callback values. The written
incoming-field set can differ between arms: a selected leaf returns unchanged
incoming values for fields it did not write. Reads after an update observe that
updated value, not an earlier capture.

```ts
class Accumulator {
  base: int64 = 7;
  value: int64;
  constructor(n: int64) {
    if (n < 0) {
      this.base = n;
      this.value = this.base + 2;
    } else {
      this.value = n;
    }
    this.value += this.base;
  }
}
```

Nested complete `if`/`else if`/`else` trees and block leaves are accepted,
including local calculations before another complete initialization tree.
Every condition runs once when reached, and only the selected leaf
executes its declarations, calculations, calls and writes. Literals retain
contextual field types, including narrow integers, fixed arrays, callbacks and
nominal class values.

Complete `switch` groups can also first-initialize fields, including grouped
empty labels and nonempty fallthrough paths. A `default` is required, and every
case entry's reached path must initialize the same fresh field set. Existing
fields may be updated on some paths and retained on others. The subject runs
once; runtime case expressions are searched lazily in source order, including
when `default` appears before later labels. Falling through a matched path
does not evaluate the later labels again.

```ts
class SwitchedPair {
  base: int64 = 7;
  x: int64;
  y: int64;
  constructor(n: int64) {
    switch (n % 3) {
      case 0:
      case 1: { this.base += n; }
      default: {
        this.x = this.base + n;
        this.y = this.x + 2;
      }
    }
    this.y += this.base;
  }
}
```

Terminal `break`, including one at the end of a braced block or both arms of a
terminal `if`, ends the selected case path. The final case may exit naturally.
Nested complete switches, local loops, scoped switch initializers and mixed
constructor completion/continuation arms compose with these groups. Case-local
declarations still require an explicit braced block. A conditional switch escape,
or a mixture of completing constructor returns and continuing case paths within
one first-initialization switch, is not supported by this group rule. Previously
supported switches whose paths all complete construction with `return` remain
available. A first-initialization switch is limited to 64 case entries and 4,096
expanded statements across its reached case paths; oversized groups reject
during compilation rather than adding runtime limits. Statement counts include
nested statements and repeated fallthrough suffixes, including expansion inside
nested switches, after removing terminal case breaks.

```ts
class CalculatedPair {
  x: int64;
  y: int64;
  constructor(n: int64) {
    if (n < 0) {
      let adjusted = n - 1;
      adjusted -= 1;
      this.x = adjusted;
      this.y = this.x + 2;
    } else {
      const adjusted = n + 1;
      this.y = adjusted;
      this.x = this.y + 3;
    }
  }
}
```

Leaves accept local `let`/`const`, local scalar/aggregate updates,
discarded calls, whole-field first writes and subsequent updates to those fields.
Local bindings preserve shadowing, const protection and temporal-dead-zone
checks; they do not escape the leaf. Conditions and leaves can read initialized
outer values. A condition cannot read a field that will only be initialized by
its leaf. Field reads and whole-object snapshots are checked in execution order.

Local-only `if`/blocks and `while`/`for` loops can run before, between or after field
initialization groups within a leaf. Loops support ordinary `break`/`continue`
and can update fields already initialized in that leaf; a loop cannot perform
a field's first assignment because it may execute zero times. Local computations
can precede another complete nested initialization group and continue afterward;
the nested group initializes a disjoint fresh field set and may update fields
already available at its entry. For example:

```ts
class ComputedPair {
  x: int64;
  y: int64;
  constructor(n: int64) {
    if (n < 0) {
      let adjusted = n;
      let count = 0;
      while (count < 3) { adjusted += 1; count += 1; }
      this.x = adjusted;
      if (adjusted < 0) { this.y = this.x - 1; }
      else { this.y = this.x + 1; }
      this.y += 2;
    } else {
      this.x = n;
      this.y = this.x + 3;
    }
    if (n == 0) { return; }
    this.y += 1;
  }
}
```

An `if` arm, lexical block or `switch` case that cannot fall through can
initialize fields locally and finish the whole constructor with a bare `return`. Each completing
path must initialize every required field. Nested completing arms may initialize
different field subsets after a common prefix, and ordinary local/outer-local
updates retain their lexical scope. A completing arm skips all later constructor
actions; it does not return only a private initialization-group result.

```ts
class EarlyPair {
  x: int64;
  y: int64;
  constructor(n: int64) {
    if (n < 0) {
      this.x = n;
      this.y = this.x - 1;
      return;
    }
    this.y = n + 1;
    this.x = this.y + 2;
  }
}
```

Initialization inside a completing arm does not initialize the object on its
sibling or following paths, and its local bindings never escape. A continuing
arm still needs the complete initialization-group rules above. An `if` with one
completing arm and one continuing arm can use those groups in the continuing
arm and then execute the following constructor statements:

```ts
class DecisionPair {
  x: int64;
  y: int64;
  constructor(n: int64) {
    if (n < 0) {
      this.x = n;
      this.y = this.x - 1;
      return;
    } else {
      const adjusted = n + 1;
      this.y = adjusted;
      this.x = this.y + 2;
    }
    this.x += 3;
  }
}
```

Either arm may be the completing arm. The condition, including its short-circuit
operands and effects, is evaluated once; an inverted guard does not evaluate
the original condition again. The continuing arm retains its lexical block and
initialization-group scope: shadowed locals and their temporal dead zones do
not become visible to the following statements. Fully initialized fields and
ordinary lexical locals can be updated without introducing a private fresh-field
group. First writes in
loops are not admitted by this completion rule. Continuing switch paths require
the complete switch-group rules above.
Switch case-local declarations still require an explicit braced block. Missing
alternatives in continuing initialization trees, mismatched fresh first-write
field sets and writes to ordinary outer locals within private initialization
leaves remain rejected. These restrictions avoid leaking bindings, losing external
writes or manufacturing default field values.
Updates, branches, loops, nested selector writes and local calculations are
allowed after the affected field has been initialized. Missing initialization,
partial aggregate writes and compound updates cannot substitute for a complete
first assignment.

A bare `return` completes construction only when all fields are initialized;
returning a value is rejected. Using whole `this`, including member calls and
passing/copying the object, also requires all fields initialized. A copied `const`
snapshot can use existing immutable captures; directly capturing constructor
`this` in a lifted arrow is not supported. Ordinary methods on copyable classes retain read-only value receivers.
Owning classes instead use the [inferred-borrow method profile](cpp-owned-methods.md);
constructor initialization rules do not bypass either receiver contract.

Lowering stores fields as typed ordinary local values, preserving source-order
evaluation and updates, then assembles the nominal result. It does not allocate
raw object storage, invent zero-valued required fields, bypass a nested field's
constructor or introduce user-managed allocation/deallocation. Owning values
continue to be managed automatically. Simple assignment-only trees use lazy
value selections directly. Leaves with local actions or field dependencies use
private, immediately invoked functions. Lexical captures and unchanged inputs
are read-only value snapshots. Written incoming fields instead become typed,
mutable value parameters and are returned alongside newly initialized fields;
the caller adopts those returned values. These are owning copies, not borrowed
mutable state or escaping closures. A leaf that does not write a field returns
its incoming value unchanged.
This compiler-owned snapshot permission does not change the const-capture rules
for user arrows. Multi-field results use owning temporary records before
projection. The temporary does not establish shared object identity or expose
incomplete source objects. More general control-flow first
initialization, constructor delegation and user resource destruction
remain future work.

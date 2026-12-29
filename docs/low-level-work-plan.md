# Low-level implementation priorities

[Namespace-local aliases](cpp-scoped-namespace-aliases.md) extend root aliases
with lexical targets, scoped alias chains and qualified ancestor views.

Pomeranian's foundation is a TS-like surface over C++ capabilities. Development
prioritizes the low-level facilities needed to use existing C/C++ libraries and
write systems code. Programmers choose allocation and release strategies.
Higher-level APIs encapsulate resource management using these facilities.

## Native correspondence priorities

1. Unify argument conversion for fixed calls with one or several candidates.
   Test a call before and after adding a non-viable overload. Compare valid
   promotion, conversion and ambiguity cases against handwritten C++,
   including `f(int32_t)` and `f(bool)` with an `int64_t` argument.
   Reuse the conversion analysis for initialization, assignment and return.
   Cover ordinary and list-initialization contexts, including representable
   constant expressions.
2. Use named native struct types for direct C import and C export. Preserve
   declaration order and native type identity in a shared representation
   for ABI types. Compare by-value and checked pointer signatures with C
   clients compiled separately. Use non-alphabetical field names and nested
   structs to check layout and round trips. Publish the ABI change and
   migrate any existing exported layouts through a versioned boundary or
   a coordinated rebuild of all consumers.
3. Complete the native integer model. Integral promotions, literal types
   and undefined integer operations follow C++ (see the
   [verification record](verification/integer-promotions.md)). Remaining:
   distinct type identity for `long` and `long long` of equal width,
   C++ promotion for arithmetic on generic integer parameters, and
   checker support or verified guards for signed overflow, division
   overflow and invalid shift counts, which Koichiro v0.6.0 does not
   diagnose.

The [parity audit](cpp-parity-audit.md#open-native-semantics-and-abi-gaps)
lists the remaining differences in constructors, enums, switch, math and
C interop. The [ABI policy](pomeranian-target-policy.md#native-correspondence)
defines what a direct mapping preserves and how checked adapters are exposed.

## Priority for first usable implementations

The [correspondence inventory](cpp-pomeranian-correspondence.md) now includes
[references and pointers to scalars and native structs](cpp-local-aliases.md),
[scoped destructors](cpp-class-destructors.md) and
[single inheritance with local base views](cpp-class-inheritance.md).
All 37 original low-level families have an executable subset. Six meet their
full row criteria. The other 31 retain explicit limits. The next inheritance
milestones include runtime selection of derived receivers and checked base
reference parameters. Preserve the source lifetime checks and compare
dispatch and cleanup order with handwritten C++ under Koichiro.

## Standards coverage

The [expanded checklist](cpp-feature-milestones.md#standards-inventory)
tracks the C17 and C++20 language and library gaps separately from C23
and C++23 additions. Start each check with a defined native example or
an expected diagnostic. Compare C boundaries with a separately compiled
C caller or implementation. Compare C++ behavior with a handwritten
C++ reference. Record the target, language mode and independently checked
source form before marking the item complete.

## Inline assembly

The [`cpp-inline-assembly`](cpp-feature-milestones.md#cpp-inline-assembly)
family is scheduled after the core language and library checks. Source code
writes an `asm()` statement whose template and constraint strings pass to
C++ unchanged. Outputs, inputs and clobbers are bound to source values with a
TS-like call form. The checks then add `asm goto`, target selection by CPU
and operating system, and declared operand and memory effects. Koichiro
checks those effects at the statement boundary, because it cannot read the
assembly text.

## Condition declarations

`if`, `switch`, `while` and `for` accept a single initialized decision variable.
Selection initializers can precede that variable. Condition declarations in
`if`, `while` and `for` accept boolean, integer and floating-point values. The
correspondence table tracks these as verified increments within the `if-else`,
`switch` and `loops` rows. Broader condition conversions and ownership joins
remain open. See [syntax and scope](cpp-compiler-migration.md#condition-declarations),
[selection and while verification](verification/decision-conditions.md) and
[for verification](verification/for-decision.md).

Ordinary numeric tests in `if`, `while`, `do…while` and `for` compare the
evaluated value with zero at its own width. Hosted task handles can cross
case and loop boundaries while retaining shared results. See
[control value verification](verification/control-values.md).

## Ownership in control expressions

`while` conditions and `switch` subjects can transfer an owner to a consuming
call. Every continuing loop path must restore bindings that were live before
the condition. [Runtime case labels](cpp-switch-joins.md) can also transfer
owners, including imported move-only C++ objects. A match skips all later
comparisons, and fallthrough enters the next body directly. See
[control expression verification](verification/control-ownership.md) and
[switch dispatch verification](verification/switch-dispatch.md).

## Native string-view references

Explicit mutable/const lvalue/rvalue string-view result modes copy descriptors
before transient view arguments expire, then copy bytes before backing storage
is released. New view rvalue inputs and explicit const-reference casts preserve
constructor overload identity while keeping source string snapshots independent.
Methods, consuming owners, ordinary/static/global calls, null views and actual
standard-library assignment have focused tests. See
[contracts](cpp-native-view-references.md) and
[verification](verification/native-view-references.md).

## Ownerless native value/reference functions

Ordinary C++ free/static functions accept scalar/enum/fixed-array and string
rvalue inputs with explicit nonescape contracts. Four reference-result modes
copy values before wrapper-local storage expires, including zero-argument
static/global results with independent until-copy validity. Mutable string
rvalue results copy without changing library storage. Real move/forward
specializations and public source/library workloads extend usable interop.
See [contracts](cpp-native-free-values.md) and
[verification](verification/native-free-value-calls.md).

## Native scalar and fixed-array rvalue arguments

Native constructors, methods and owner-argument free/static functions accept
mutable/const rvalue references to independent scalar, enum and fixed-array
snapshots. Exact categories, scoped const aliases, source reuse and native
mutation isolation extend partial interop scopes. Floating bit patterns,
nested/empty arrays, standard optional constructors and public library calls
have focused differential coverage. This does not add source reference
variables or mutable lvalue writeback. See [the contract](cpp-native-snapshot-arguments.md)
and [verification](verification/native-snapshot-arguments.md).

## Native string argument categories

Native string inputs now also map `std::string&&`, `const std::string&&` and
`const std::string_view&` through explicit modes. Moves affect independent
wrapper snapshots; caller strings remain reusable. Exact native overloads,
const aliases, constructors, member/free/static calls, standard optional
construction, public CLI and separate-library calls have focused tests.
This extends partial string/native-boundary scopes without promoting general
source references or mutable string input aliases.
See [contracts](cpp-native-strings.md) and
[verification](verification/native-string-arguments.md).

## Native strings and views

Native class and owner-argument free/static calls exchange source owning strings
through exact `std::string` value/reference and `std::string_view` signatures.
References always copy, including rvalue results from borrowed owners. Views
copy explicit byte lengths before release and handle default empty views.
Target probes retain standard-library ABI identity; string input snapshots,
borrow/mutation/consume inference and automatic cleanup remain separate rules.
This extends partial string/native rows without widening trivial array leaves.
See [the contract](cpp-native-strings.md) and
[verification](verification/native-string-values.md).

## Native fixed-array values

Native constructors, methods and free/static calls exchange independent
`std::array` values with scalar/enum leaves, including bounded nested and empty
shapes. Four reference-result categories copy before native owner release;
array inputs remain independent snapshots. Header discovery retains alias scope,
exact shape and qualifier identity. Real optional-array methods and separate
library exports extend the executable interop matrix. This advances partial
array/native rows without adding source reference variables. See
[the contract](cpp-native-value-arrays.md) and
[verification](verification/native-value-arrays.md).

## Native free/static reference-result projections

Owner-argument free functions and static methods can copy scalar/enum results
from all four native reference categories. Exact function-pointer types,
explicit lifetimes and argument ownership survive discovery and KIR transport.
Multiple owners, independently live by-value results, static aliases and real
`std::get` template specializations extend usable library interop. Source aliases
never escape. This advances existing partial rows; it does not implement general
source reference variables. See [the contract](cpp-native-reference-results.md)
and [verification](verification/native-free-reference-results.md).

## Native rvalue-reference result projections

Native imports can copy mutable/const scalar or enum `T&&` results and discard
receiver-class `T&&` results. Result reference kind and receiver consumption
remain independent. Clang discovery validates explicit projections and aliases;
ordinary values survive receiver mutation/destruction. The matrix covers all
scalar widths, floating bits, native enums, real `std::optional` rvalue calls,
CLI/library boundaries and automatic release. This extends the existing partial
native import/class/operator profile without counting general source reference
values as implemented. See [the contract](cpp-native-reference-results.md) and
[executed verification](verification/native-rvalue-results.md).

## Native method reference-result projections

Named imports copy scalar/enum lvalue-reference results within the adapter or
discard receiver-class lvalue-reference results under a void source signature.
Consuming calls finish copies before owner destruction; no source alias is
introduced. Real `std::optional` reads and fluent `std::bitset` updates exercise
this boundary. General escaping native references remain separate work. See
[the result contract](cpp-native-reference-results.md).

## Native scalar conversions

Named member imports select bool, fixed-width integer, float and double
conversion operators directly. Clang target probes preserve exact native type
identity through typedefs and public class aliases; existing receiver contracts
retain borrow/mutation/consume behavior and automatic destruction. Direct
`std::chrono::month` conversion is included. See the
[conversion contract](cpp-native-scalar-conversions.md).

## Native class templates

Closed native class specializations accept structured type arguments and typed
integer/boolean constants, including an explicit empty argument list for C++
default template arguments. Existing constructor/member bindings retain native
type identity, automatic destruction, inferred borrows and transfers. C++ performs
template instantiation and checks the actual constructor/member signatures.

This advances the `native-classes` and `templates` correspondence rows. General
class discovery, nonmovable objects, reference-valued members and native exception
bridges remain separate work; the rows remain partial. See
[the feature contract](cpp-native-class-templates.md).

## Native receiver categories

Native `&`, `const &`, `&&` and `const &&` method bindings now preserve exact
member-pointer identity. Lvalue calls borrow; rvalue calls consume the inline
owner, with forwarding inference and use-after-consume rejection. Discovery
selects overloads by constness and qualifier. This expands native-class interop;
it does not complete general source reference variables.
See [the receiver contract](cpp-native-receivers.md).

## Native owner-valued results

Native free/static factories and instance methods return exact class values into
automatic inline owners. This includes explicit templated factories, borrowed
clone results, consuming cross-class results, forwarding and replacement. Direct
prvalue initialization retains C++17 result elision. Ordinary class results and
aliases can be discovered from headers; template discovery and reference-valued
results remain separate work. See [the result contract](cpp-native-owner-results.md).

## Native class reference arguments

Free/static calls, constructors, factories and members accept native class
`const T&`/`T&` arguments. Borrowing inference, identity-preserving adapters and
header discovery retain existing alias/readonly/liveness checks. This expands
interop without adding general source reference variables or pointer syntax.
See [the argument contract](cpp-native-object-arguments.md) and
[maintenance boundaries](compiler-architecture.md).

## Consuming native class arguments

Native `T`, `T&&` and `const T&&` arguments consume source bindings. Explicit
native modes, discovery and inference share one ownership mapping. Adapters
forward existing storage to native parameters without an additional wrapper move;
native move/destruction behavior retains C++ scope and expression lifetimes.
See [the consuming argument contract](cpp-native-consuming-arguments.md).

## Public nested native classes and aliases

Header discovery accepts ordinary public nested classes, public using/typedef
class aliases and nested scoped enum selections. Alias-qualified constructors,
members and static factories retain canonical native identity and inferred
ownership. Enclosing access and private alias qualifiers remain enforced; bounded
external queries retain the real class tree. See
[the nested-class contract](cpp-native-nested-classes.md).

## Explicit native member templates

Instance methods accept concrete structured type/constant specializations on
ordinary or closed class-template owners. Native C++ checks the complete member
signature, constraints and exception specification. Const/mutable/rvalue
receivers, owner results, snapshots and consuming native arguments retain their
existing ownership rules. Automatic member-template discovery remains separate
work. See [the member-template contract](cpp-native-member-templates.md).

## Source value-class operators

Root value classes declare unary/binary arithmetic, bitwise and comparison
operators with exact operand types. Readonly fixed-value signatures lower to
ordinary typed KIR calls; argument ordering and equality-based inequality are
preserved. This gives the operator row its first usable source subset. Imported
native infix operators, source conversion/free operators, public C++ operator ABI and mutable
or resource-bearing signatures remain separate milestones. See
[the operator contract](cpp-class-operators.md).

## Native member operators

Reviewed imports bind C++ member operators directly through exact native member
pointers. Public arithmetic/comparison, call/index, mutation and bool-conversion
declarations use existing borrowed/mutable/consuming receiver contracts and
automatic owner results. Header discovery selects ordinary overloads; explicit
catalogs also specialize operator templates. Native infix/ADL lookup and general
reference results remain separate milestones. See
[the native operator contract](cpp-native-operators.md).

## Foundation work

[Source namespace declarations](cpp-namespace-declarations.md) now group named
functions under qualified lookup, same-module reopening and lexical internal
lookup. Existing function/callback/generic/owner profiles lower to ordinary KIR
calls. Source modules keep independent namespaces; root wrappers provide public
boundaries. [Nested and dotted declarations](cpp-nested-namespaces.md) extend
this with ancestor lookup and relative child/sibling paths.
[Scoped types and constants](cpp-namespace-data.md) now use the same lookup,
with forward type/value dependencies and declaration-scoped array extents.
Namespace-local classes/imports and using declarations remain separate milestones.
[Root namespace aliases](cpp-namespace-aliases.md) now shorten existing source
scopes and visible imported namespace subtrees, including forward references,
alias chains and imported types/constants, without runtime wrappers.

Reviewed [native free operator bindings](cpp-native-free-operators.md) select
addressable namespace/global declarations and explicit native templates. They
retain automatic owner results and borrowed/mutable/consuming argument contracts,
including scalar-left overloads and direct standard bitset operators. General
source infix/ADL lookup remains separate work.

| Area | Required capability | Acceptance evidence |
| --- | --- | --- |
| Native type identity and discovery | Closed class templates, aliases, native layouts and canonical identity | Real headers, native signature checks, separate clients and target profiles |
| References and value categories | Distinct const/mutable/rvalue references, aliases and lifetime roots | Identity-preserving calls, valid mutation/moves, rejection of escapes and conflicting aliases |
| Raw pointers and layouts | Typed pointer operations and casts in explicitly verified low-level regions | Mandatory fresh Koichiro checks, counted extents/layout contracts, bounds and lifetime rejection cases |
| Classes and destruction | Base/derived construction, upcasts, virtual dispatch and special-member effects | Native behavior and destructor traces, ownership transfers and safe unwinding |
| Unions and operators | Active-member lifetimes, explicit operators and conversion rules | Native-equivalent selection, initialization and tagged-union verification |
| Namespaces and compile-time operations | Source declarations/name lookup and checked constant functions | Qualified/local lookup, declaration composition and native compile-time assertions |
| Atomics and device access | Explicit memory orders, access widths, volatile/MMIO and target contracts | Configured Koichiro checks, concurrency tests where applicable and target-specific evidence |

Detailed source syntax and KIR contracts are specified with each implementation.
These areas have different prerequisites and may advance together. A convenience
API addition should identify which underlying capability or practical workload
it unlocks. Memory-safety fixes and regressions remain priorities in every layer.

## Safety and cost

Manual lifetime control and high-level resource management both require
Koichiro verification before native compilation. Cover the allocator, transfer,
release and failure paths inside the implementation. Preserve existing RAII
contracts. General raw allocation and deallocation in source remain open.
See the [memory policy](memory-management.md).

Low-level interop preserves native type distinctions and allows efficient native
representations. Verification records allocation/move/destruction behavior where
relevant and compares generated operations with handwritten C++ and C for C imports.
Hosted cleanup does not establish bounded heap/stack use, freestanding support
or WCET. Strict systems profiles need explicit build/target budgets and evidence.

Progress is recorded in the versioned
[C++/Pomeranian correspondence catalog](cpp-pomeranian-correspondence.md). Its selected
low-level rows are independent of the older mixed source-capability plan and
the managed API inventory. Extending a partial row adds concrete capabilities;
it does not close unrelated pending families or establish C++ grammar coverage.

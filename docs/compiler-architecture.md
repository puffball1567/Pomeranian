# Compiler architecture and maintenance boundaries

[Namespace-local aliases](cpp-scoped-namespace-aliases.md) extend root aliases
with lexical targets, scoped alias chains and qualified ancestor views.

The active native pipeline is:

```text
Pomeranian source
  -> C++ source frontend
  -> serialized KIR
  -> KIR type/ownership/target validation
  -> C++ emission with checked ownership contracts
  -> Koichiro verification
  -> native C++ toolchain
```

The source frontend is implemented in C++. The current driver, binding tools,
KIR passes and emission are implemented in Go. Serialized KIR separates the
frontend AST from backend representations and supports independent migration of
these components. KIR validation and emission currently share the `kir` package;
they are separate responsibilities within that package rather than a package-
enforced dependency boundary.

## Memory management boundaries

The programmer or library author chooses a lifetime strategy. KIR records
borrow and consume modes. The C++ emitter preserves those choices and attaches
Koichiro contracts to the supported operations. The driver stops native builds
on Red or checker failure. A high-level API can hide allocation and release
from callers while keeping its implementation subject to the same checks.
The [memory policy](memory-management.md) lists the current limits. The
[Box verification example](verification/memory-policy.md) follows both
explicit release and an encapsulated implementation through the pipeline.

## Applied patterns

| Pattern | Concrete role | Maintenance benefit |
| --- | --- | --- |
| Compiler pipeline / staged transformations | Parsing/checking/lowering in `frontend/cpp`; KIR validation and emission | A source spelling change need not change the native runtime; a native adapter change need not change the parser |
| Adapter | `internal/cppbindings` converts Clang declarations and reviewed catalogs into KIR declarations | Clang transport, native aliases and library metadata stay outside KIR ownership validation |
| Facade / application service | `internal/sourcecompiler.Generate` coordinates bounded frontend processing, bindings, validation and requested output | CLI entry points reuse the same checked path |
| Value objects and immutable snapshots | Canonical KIR type descriptors; immutable decoded catalogs; independent resolved import copies | Import renaming and ownership inference do not mutate shared catalog definitions |
| RAII and move-only ownership | Generated `kir_native_owner<T>`, automatic destruction, explicit native value-result factories | Lifetime handling is centralized; users do not scatter release calls across control flow |

Operations use explicit typed data, functions and case dispatch. New expression
families extend the relevant validation/emission dispatchers. Feature helpers
keep the detailed rules outside those dispatchers. The current implementation
does not require a virtual visitor or a dynamically registered strategy object
for every compiler operation.

## Static property writes

`class_static_setters.cpp` owns accessor-pair checks and lowers temporary source
write statements into existing calls/branches. Shared qualifier validation lives
with static reads in `class_static_getters.cpp`; parser/check dispatchers retain
small hooks. Argument modes, cleanup and code emission remain in the ordinary
KIR pipeline. See [static setters](cpp-class-static-setters.md).

Constructor initialization classification also recognizes static writes as
ordinary call effects in `class_initialization_leaves.cpp`. Field/capture
checking remains in the existing constructor lowering; no new KIR node or
runtime lifetime mechanism is introduced. See
[constructor integration](cpp-constructor-static.md).

## Source operator responsibilities

`frontend/cpp/classes.cpp` recognizes operator declarations and retains the
ordinary class-member parsing path. `class_operators.cpp` owns the supported
operator vocabulary, fixed-value declaration checks and class-expression
selection. `check.cpp` dispatches to that helper and rejects unsupported class
compound/increment updates before ordinary expression desugaring can accept
them. Existing value-method overload selection, KIR function calls and backend
emission are reused. Source operators do not require a new backend AST node or
native public operator ABI. See [the contract](cpp-class-operators.md).

## Native interop responsibilities

Source namespace declarations have a separate parsing helper in
`frontend/cpp/namespace_declarations.cpp`. It collects static member identities
before ordinary declaration parsing. The parser carries the active declaration
scope into local arrows and constant extent parsing; lexical binding in
`source_module_bindings.cpp` resolves unqualified references before module
binding. Scope metadata is consumed before KIR serialization. Existing module
namespace views and backend library namespaces remain separate responsibilities.
`namespace_lookup.cpp` selects nearest ancestor functions and relative
child/sibling paths for nested scopes. Qualified descendant interfaces remain
distinct from inherited lexical visibility. Declaration expansion uses a bounded
explicit stack; lookup does not change the backend or KIR schema.
`namespace_aliases.cpp` separately collects root aliases, resolves their
dependency graph iteratively and binds bounded static views before module
type/value resolution. Views reuse existing identities; no KIR declaration or
backend wrapper is introduced for an alias.
`namespace_data_tokens.cpp` collects bounded type/constant declarations.
Namespace expansion records their declaration contexts alongside private
identities. The ordinary iterative module resolver and alias materializer use
that context for dependencies and constant array extents. Parser-local type
overlays retain lexical precedence in nested extent parsing. Resolved KIR does
not carry the source declaration-context metadata.

| File | Responsibility |
| --- | --- |
| `kir/native_objects.go` | Canonical native type identity and required headers |
| `kir/native_object_contracts.go` | Accepted native operation/type/effect combinations |
| `kir/native_object_arguments.go` | Receiver/free-call classification and native argument ownership policy |
| `kir/native_member_templates.go` | Shared structured callable-template validation for native free and member operations |
| `kir/native_operator_names.go` | Canonical member-operator spellings, shared by KIR contracts and discovery plan validation |
| `kir/native_free_operators.go` | Addressable free-operator names without widening type or ordinary foreign-call symbol validation |
| `kir/native_object_passing.go` | Passing-mode shape and supported argument modes |
| `kir/native_consuming_arguments.go` | Native consuming-argument categories and zero-extra-move wrapper parameter staging |
| `kir/native_argument_emit.go` | One validated argument's native signature, expression and constructor-invocability type |
| `kir/native_object_emit.go` | Compose native constructor/member adapters from validated argument plans |
| `kir/native_owner_results.go` | Native value-result transport, free adapters and distinct-result replacement |
| `kir/native_owner_runtime.go` | Emitted inline owner runtime and result-construction tag |
| `internal/cppbindings/discovery_aliases.go` | Bounded lexical alias resolution, retaining declaration scope |
| `internal/cppbindings/discovery_member_lookup.go` | Public class access, alias-qualified native member selection and canonical owner identity |
| `internal/cppbindings/discovery_operators.go` | Validate operator selection owners without widening native type/free-function symbol syntax |
| `internal/cppbindings/discovery_object_arguments.go` | Native class argument declaration adaptation |

These helpers share KIR data types. Validation establishes accepted shapes before
emission uses them. Discovery, ownership inference and validation call the same native argument
ownership policy. An argument-emission value records the three related C++
spellings together, avoiding separate ad hoc decisions for member pointers,
constructor checks and call arguments.

Alias resolution returns spelling together with lexical scope because an alias
such as `using ReadOnly = const Cell&` must keep the scope where `Cell` was
resolved. A spelling-only facade preserves existing scalar/result callers.

## Extension rules

1. Specify source-visible behavior, KIR shape, native signature and lifetime
   obligations before adding an adapter mode.
2. Keep Clang processes, paths and AST capture in the binding/driver layer.
   KIR type and ownership rules operate on data without invoking a compiler.
3. Put a feature's detailed rules in a cohesive module; keep dispatchers focused
   on selecting the rule. Split by responsibility rather than an arbitrary
   line-count target.
4. Preserve canonical transport and legacy encodings unless a versioned
   migration explicitly changes them. Resolved imports copy mutable slices and
   contracts before customization.
5. Add accepted compositions and rejected aliases/lifetime cases together.
   Compare full values with independent handwritten C++ models. Model the
   specified Pomeranian behavior where C++ lacks a corresponding operation
   or leaves the result unspecified.
6. Use fresh Koichiro checks before native compilation, followed by focused native
   compiler/sanitizer/leak checks. Group related changes into a regression batch.
7. Record target runtime costs separately from compiler/build costs. Extra boxes,
   reference counts, callable erasure and copies need explicit justification and
   workload evidence.

The parser and central source checker still contain large dispatch/control
sections. New syntax and semantic families should continue moving detailed logic
into feature modules. The KIR package also contains both core validation and
backend implementations; a future package split requires explicit core/target
interfaces. Those are ongoing maintenance boundaries, not completed isolation.

Constructor effect classification in `class_initialization_leaves.cpp` also
accepts [deferred calls](cpp-constructor-defer.md). Existing initialization
helpers and ordinary call/ownership checking preserve source scopes before
lowering to the existing KIR defer operation and inline C++ guards.

`class_initialization_effects.cpp` separates effect-only control classification
from initialization decision extraction. It tracks loop and switch jump contexts
while retaining the original scoped AST; `class_initialization_leaves.cpp` still
collects and materializes the field initialization groups.

Constructor effect classification carries a handled-error context alongside
loop/switch contexts. The field set remains fixed across protected paths.
`local_arrows.cpp` treats catch names as handler-local bindings when collecting
helper environments; protected-body dependencies still use the outer scope.

`class_try_initialization.cpp` extracts complete normal/recovered field groups
with a retained-statement budget. Constructor lowering returns the field group
from each successful arm of a private helper; incoming mutable value parameters
survive unwinding while fresh declarations remain arm-local. Leaf analysis
carries protected-error and catch-local scope information explicitly.
Try-arm analysis and materialization share continuation separation for guards
whose opposite arm always throws. Fresh writes on the surviving path retain a
lexical block; branch locals are not lifted into following constructor scope.

`control_flow.cpp` exposes an exact syntactic source-throw exit predicate using
the existing exit-set analysis. `class_initialization_exits.cpp` uses it to
classify abandoned initialization in a handled guard, keeping only writes to
incoming field state. Fresh field facts remain private to the throwing branch;
ordinary lowering still checks every value, scope and partial-object read.

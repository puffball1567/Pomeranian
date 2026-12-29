# Wildcard and type-only source exports

Wildcard clauses aggregate a module's public source declarations. Ordinary stars
include exported functions, constants and concrete aliases; type-only stars
include only concrete aliases. Private declarations remain private. Both forms
omit `default`; use an explicit named selection to forward a default.

```ts
// api.kirsrc
export * from "./values.kirsrc";
export type * from "./shapes.kirsrc";
export type { Message as Packet } from "./shapes.kirsrc";
```

Type-only local lists can publish private or imported aliases before or after
their declarations/imports:

```ts
export type { Count as Size };
type Count = int64;
```

Named type-only lists require actual types and reject function/constant values.
A type-only star over a value-only module has an empty surface. Supported
standard modules can participate in stars and named lists. Importer code still
uses the existing named import or `import type` forms.

## Conflict resolution

All explicit publications take precedence over wildcard candidates, regardless
of their position. This includes declaration exports, local lists and named
export-from clauses, for both types and values.

```ts
export * from "./left.kirsrc";
export * from "./right.kirsrc";
export { calculate } from "./left.kirsrc";
export type { Message } from "./right.kirsrc";
```

If both stars publish `calculate` or `Message`, the explicit selections resolve
those names. Other unresolved conflicts remain errors. The exporting module
rejects ambiguous names before KIR emission, even when an importer does not
select them. This is an eager checked-surface rule; it does not postpone
ambiguity until a runtime or later use.

The same defining declaration reached through a diamond or repeated canonical
path is deduplicated. Distinct declarations conflict even when their values or
underlying types are equal. Private source metadata tracks each exported type's
declaration origin through aliases and forwarding. This metadata resolves names;
aliases remain transparent for type checking and gain no nominal runtime/native
identity. A new `type Derived = Imported` declaration has a distinct origin from
the imported declaration when both are published under the same public name.

## Scope and limits

Stars introduce no local binding. A forwarding module must separately import a
name to use it locally. Its private declarations do not override public stars
unless explicitly published. [Default selections](cpp-default-module-exports.md)
use named forwarding. [Namespace publication](cpp-namespace-exports.md), including
`export * as Name`, is also supported. Existing resource/nominal/generic alias
and dependency-class restrictions continue to apply.

These are source API declarations. They create no native C++/C wrapper, public
constant storage, runtime type object, global initialization or new KIR opcode.
Explicit supported entry-module function exports remain the native library API.
A star-only source module is not by itself a native library API. Source-file
loading is required; stdin-only stars/type lists reject.

Source imports and re-exports have no separate clause count limit.
Named lists select at most 256 names. Stars expand to at most 4096 distinct
candidate names per forwarding module, including candidates later overridden by
explicit selections. This bounds expansion; it is not a total compilation
memory or execution-time guarantee. Existing source-root/path, file/graph,
declaration and per-value/type limits remain. Cycles reject before publication.
Compiler errors return ordinary diagnostics rather than intentionally executing
a failing generated program.

`TestCPPFrontendStarModuleExports` compares complete values with handwritten Go
under two explicit-clause orders, checks origin-sensitive diamond/ambiguity
rules, type filtering and private visibility, separate C++/C clients and a
restricted fixed-array freestanding profile. Compiler-memory inputs include
the accepted 4096-name boundary and rejected 4097-name case. Koichiro gates C++
compilation; ASan/UBSan and Valgrind check compiler and generated programs.
See [executed verification](koichiro-compiler-verification.md) for results and LSan
availability. Host-native profile checks do not establish bare-metal or
cross-target execution.

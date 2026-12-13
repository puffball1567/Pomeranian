# Pomeranian v0.2.0

Pomeranian v0.2.0 is an experimental source release for Linux x86-64.
The verified build uses Go 1.26.10, Clang 14 with C++20 and libstdc++,
and a separately installed Koichiro v0.4.3. The compiler checks generated
C++ with Koichiro before native compilation. Red findings stop the build.

## Upgrading from v0.1.2

Install [Koichiro v0.4.3](https://github.com/puffball1567/koichiro/releases/tag/v0.4.3).
From the v0.2.0 source root, build a fresh bundle in an unused directory.

```sh
GOTOOLCHAIN=local go run -buildvcs=false \
  -ldflags=-X=go-to-nim/internal/buildinfo.Version=0.2.0 \
  ./tools/pomeranian-bootstrap -out build/pomeranian-v0.2.0
build/pomeranian-v0.2.0/pomec version
build/pomeranian-v0.2.0/pomec doctor
build/pomeranian-v0.2.0/pomec run examples/quickstart/main.pome
```

The last command prints `42`. If Koichiro is outside PATH, pass
`-koichiro /path/to/koichiro` to bootstrap. Check project-specific tool
paths as well. The development version without linker flags is `0.2.0-dev`.
KIR stays at version 2. Regenerate saved artifacts from source when upgrading.
Older readers may reject new fields such as `cppAlias` and `destructor`.
For installations older than v0.1.2, also follow the
[checker migration guide](koichiro-migration.md).

## Source language

- [Single inheritance](cpp-class-inheritance.md) supports `extends`,
  checked `override` signatures and virtual calls through local, read-only
  base references. When the concrete receiver is known, the compiler
  emits a direct call. Runtime-selected receivers and a public C++ class
  ABI remain open.
- [Scoped destructors](cpp-class-destructors.md) observe the final scalar
  fields of local objects. Cleanup runs in reverse construction order,
  including early returns and handled unwinding. Derived cleanup precedes
  base cleanup.
- [Local references and pointers](cpp-local-aliases.md) support `CppRef<T>`,
  `CppRRef<T>` and a fixed `CppPtr<T>` to one scalar. Only `p[0]` is
  addressable. Reference returns and general pointer arithmetic remain open.
- [Condition declarations](cpp-compiler-migration.md#condition-declarations)
  bind values in `if`, `switch`, `while` and `for`. Numeric tests in branches
  and loops compare the value to zero at its own width. Hosted tasks can
  cross case and loop boundaries.
- [Control expressions](verification/control-ownership.md) and
  [runtime case labels](verification/switch-dispatch.md) track ownership
  transfers along each executed path. A continuing loop must restore
  owners required by its next condition.

## C++ interoperability

[Header discovery](cpp-header-discovery.md) recognizes scoped enums and
their enumerators, namespace aliases, selected declarations re-exported
through `using`, and additional constructor and overload forms. It can
resolve inherited native methods, operators and nested enums when lookup
is unambiguous. This includes selected multiple-base and virtual diamond
cases in imported C++ code. Source classes support one direct base.

Use [reviewed project selections](verification/reviewed-project-imports.md)
to keep checked signatures and ownership contracts in
`pomeranian.json` under `cppHeaders[].selections`. External library
contracts still need review. The compiler cannot infer every library's
lifetime guarantees from its headers.

## Verification and limits

- [Koichiro integration and test results](verification/koichiro-v0.4.3.md)
  describe the checker identity, memory checks and verified examples.
  A [known false positive](verification/koichiro-class-loop.md) can reject
  valid loop reassignment after a move. The build gate remains active.
- All 37 [selected low-level families](cpp-pomeranian-correspondence.md)
  have an executable subset. Six meet their full stated goals. All 19
  selected high-level families have partial implementations. These
  inventories cover selected goals only.
- Source class factories in the inheritance profile require a hosted
  build. Freestanding support remains limited to the
  [documented profiles](cpp-mmio.md). This release supplies source and
  verification reports. It includes no prebuilt toolchain.

See the [changelog](../CHANGELOG.md), [getting started](getting-started.md)
and [license and generated output terms](generated-output-permission.md).

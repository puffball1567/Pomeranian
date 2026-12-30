# Changelog

## Unreleased

## 0.3.10

- Clarify the Pomeranian project and maintenance tool descriptions shown on Go Packages.

## 0.3.9

- Use [Koichiro v0.6.4](docs/verification/koichiro-v0.6.4.md) for managed
  installations and native CI. Read the version and Linux archive and
  executable checksums from a shared release configuration.
- Edit `pomeranian-tools.local.json` in an installed bundle to select a
  different Koichiro or C++ compiler for that installation.

## 0.3.8

- Apply [C++20 integer promotions, literal types and implicit conversions](docs/cpp-integer-conversion.md#integer-operators-promotions-and-literals).
  Small untyped integer literals now infer a 32-bit signed type on the
  supported targets. Narrow integer operands promote before arithmetic.
  Existing code that relies on the previous width can specify its type.
- Apply the same numeric conversion rules to calls with one or more
  overload candidates. Rank exact matches, promotions and conversions,
  and reject ambiguous calls. Check integral switch case ranges after
  promotion.
- Preserve C field declaration order and emit C `_Bool`/`bool` in
  [C ABI exports](docs/cpp-source-cabi.md#native-abi-compatibility).
  Use named `struct` declarations for exported aggregates and rebuild
  existing native clients against the regenerated headers.
- Allow ordinary source imports of [`export c` declarations](docs/cpp-source-cabi.md).
  A separately built C library still exposes the selected functions through its generated header.
- Add `-g` for [.pome source locations in native diagnostics and debugging](docs/native-build.md#debugging-source-locations).
- Start editor diagnostics for standalone buffers through
  [`pomec lsp --stdio`](docs/editor-language-server.md).
- Import [qualified and fixed-width C bit-fields](docs/c-imports.md#bit-fields-in-c-records)
  in nested by-value records and fixed arrays.
- Avoid copying entire arrays for eligible record field updates and appends
  that call a helper. Reduce copies of read-only record arguments and returned
  records (#25–#27). See the [measurements](docs/verification/record-storage-and-conversions.md).
- Exclude source imports and re-exports from per-file limits on local export
  and native import clauses.
- Append strings in place for locals, arrays and record fields. Reserve a
  single result buffer for chained concatenations and pass read-only strings
  by reference in eligible private C++ helpers. Public signatures stay
  unchanged. See the [allocation measurements](docs/verification/performance.md).
- Keep a borrowed temporary alive across short-circuit expressions and
  share a single Box transfer across matching return paths.
- Reuse the parsed Clang declaration index during C++ import discovery.
  The shared 64 MiB input limit still applies to the original queries.
- Preserve `@arena` and `@arena_alloc` on empty and constant numeric arrays
  during C++ literal optimization.
- Lend mutable fixed and dynamic arrays to synchronous C functions. Check
  element counts, byte lengths and row layouts before writing in place.
- Query lock freedom for individual scalar bindings and shared atomic handles
  with `atomicIsLockFree(storage)`.
- Import read-only fixed C buffers that accept null through an explicit
  `nullable` contract in `cHeaders`.
- Derive byte counts for C buffer imports and validate strided reads against
  the array before calling C, returning the configured status for invalid layouts.
- Import retained C event callbacks through bounded queues. Poll copied scalar
  fields and detect dropped events without exposing native callback pointers.
- Declare parent handles for C allocators and reject early parent release,
  replacement or transfers of dependent children out of their local scope.
- Guide version switches through `pomec versions --remote` and `pomec use X.Y.Z`,
  including for published releases marked as prereleases.
- Build checked frontend snapshots once per Linux CI profile and share
  them across regression shards. Use a consistent GCC 11 header search
  path for Clang 14 and Koichiro's libclang 14 in those jobs.

## 0.3.7

- Use the Go-based [Koichiro v0.6.0](docs/verification/koichiro-v0.6.0.md)
  for new installations and native tests.
- Verify both Koichiro executables during installation. Include the C/C++
  frontend in build manifests and checked-object cache keys.
- Use the [versioned launcher](docs/compiler-installation.md#updating-across-koichiro-versions)
  to upgrade from a release that pins an older checker.

## 0.3.6

- Reduce the size of nested record and container types in serialized KIR.
  Upgrade the frontend and driver together, and regenerate saved KIR from source.
- Diagnose frontend KIR output limits directly. The default is 64 MiB and
  projects can select a limit up to 256 MiB.
- Remove the 64-module limit for compilation, dependency listing and native
  import discovery. Source file size, graph size, depth and declaration
  limits still apply.

## 0.3.5

- Use [Koichiro v0.5.3](docs/verification/koichiro-v0.5.3.md) for new
  installations and native tests. The checker verifies more ownership and
  exception contracts against function bodies.
- Describe task arguments as by-value inputs, including copied shared handles.
- Require the pinned checker version when building a release bundle.

## 0.3.4

- Preserve checked by-value calls when passing a reassigned `Array<T>`.
- Update scalar `Array<T>` storage directly for eligible self-assignments
  through `arrayWrite(...).value`.
- Diagnose discarded `Map.set` and `Map.delete` method results.
- Include the source file, line and column in module-constant diagnostics.
- Link to the existing `parseInteger<T>(text, base)` API from the README.

## 0.3.3

- Show live installation progress in terminals, including named phases
  and completed C++ compilation counts. Keep progress snapshots in regular logs.
- Select the source installer version from the checkout tag or Go module.
- Add focused Go tests for the toolchain probe, test runner, dependency
  reporting, formatter, binding CLI and bootstrap CLI.

## 0.3.2

- Install the `pomec` launcher through Go using the published module path
  `github.com/puffball1567/pomeranian`. The launcher installs the matching
  checked compiler release by default. See [compiler installation](docs/compiler-installation.md).

## 0.3.1

- Reuse parsed KIR record types and skip unnecessary type substitutions.
  The [SDL verification run](docs/verification/sdl-kir-performance.md)
  completed in 33.4 seconds after the previous compiler exceeded its
  240-second deadline.
- Call C libraries with [`import c`](docs/c-imports.md). Ownership comes from
  Koichiro annotations in the C header or an overlay. Handles are released
  automatically, and `pomec` can require Koichiro to verify the C sources.
- Pass fixed arrays and `Array<T>` to reviewed read-only C buffer interfaces.
  Call-scoped C callbacks accept scalar Pomeranian functions, with optional
  adapter-managed `user_data`.
- Package [C ABI exports](docs/cpp-source-cabi.md) with a generated C header.
  Use `pomec package --c-shared` to expose just those functions from a Linux
  shared library. Static packages keep their C++ interface.
- Preview and remove the managed compiler with `pomec self uninstall`.
  Use `--version` to remove one inactive release.

- [Install and switch pomec](docs/compiler-installation.md) with a per-user
  launcher, a pinned Koichiro download and versioned compiler bundles.
  Use `pomec self update` for compiler updates and `pomec use --offline`
  to switch between installed versions. Project package commands keep
  their existing behavior.

## 0.3.0

- Build the compiler frontend in parallel with the bootstrap option
  `-jobs N`. Compilation starts after the full Koichiro check.
- Run a project from its directory with `pomec run`. Select named examples,
  build all examples, and discover or filter tests. An explicit source
  still skips project discovery. See [project workflows](docs/project-workflows.md).
- Build C++ bridges, generate a binding catalog from a reviewed plan,
  and set runtime library paths for Linux. External build commands
  require explicit approval with `--allow-scripts` on each invocation.
- Opt into local reuse of verified objects with `--cache`. Changed inputs
  require fresh checks. Use `--no-cache` to rebuild or `pomec clean --cache`
  to remove the project's cached objects.
- Use [Koichiro v0.4.4](docs/verification/koichiro-v0.4.4.md) for the
  compiler and generated C++. This resolves a false positive when
  reassigning a moved-from class instance inside a loop.

- The new [native scalar names](docs/native-type-names.md) are reserved.
  Rename existing declarations and import aliases such as `double` before
  upgrading. Both `double(x)` and `x as double` now convert a numeric value.
  The previous spellings, including `float64` and `boolean`, remain available.
- Compare mixed signed and unsigned integers with the
  [C++20 comparison helpers](docs/verification/llvm-integer-parity.md)
  and check representability with `fitsInteger<T>(x)`.
- Pass [references and pointers](docs/cpp-local-aliases.md) to private
  functions, borrow fixed arrays and nested fields, and extend the lifetime
  of supported temporaries. Explicit scalar allocation uses `new T(value)`
  and `delete p` with checked ownership.
- Read [boxed arrays](docs/cpp-owned-arrays.md#reading-with-a-default)
  with a fallback value using `atOr` and `readOr`. The two operations
  differ on negative indices.

See the [upgrade guide and verification scope](docs/release-v0.3.md).

## 0.2.0

- Declare initialized conditions in `if`, `switch`, `while` and `for`.
  Numeric conditions in branches and loops compare with zero in their
  original type. See [decision declarations](docs/cpp-compiler-migration.md#condition-declarations).
- Track consuming calls in `while` conditions, `switch` subjects and
  runtime `case` labels, including skipped comparisons and fallthrough.
  See [ownership in control flow](docs/verification/control-ownership.md).
- Keep hosted task handles across loops and switch cases while preserving
  other handles to the same result. See [task controls](docs/verification/control-values.md).
- Use [single inheritance](docs/cpp-class-inheritance.md) with scalar fields,
  local `CppRef<Base>` views and checked `override` methods. Derived cleanup
  runs before base cleanup on scope exit and handled unwinding.
- Use Koichiro v0.4.3 as the development baseline. The frontend and KIR
  test suites automatically use the [versioned installation](docs/getting-started.md#select-a-fixed-koichiro-release).
- Check Koichiro v0.4.3 native move contracts and include the suppressed
  finding code, function and line when a checker override blocks compilation.
  See [verification and known limitations](docs/verification/koichiro-v0.4.3.md).
- Declare a [scoped destructor](docs/cpp-class-destructors.md) on a local
  scalar-field class. Cleanup observes the final field values on scope exit.
- Bind local scalar references with `CppRef<T>` and `CppRRef<T>`, and access
  a single scalar through a fixed `CppPtr<T>` with `p[0]`. These declarations
  require Koichiro reference checks. See [syntax and limits](docs/cpp-local-aliases.md).
- Import scoped C++ enum types by name from project-registered headers.
  Clang resolves the C++ type and underlying integer representation.
  Automatic by-value function imports can also use these enum types.
- Use discovered C++ enumerators as typed values with `Mode.Ready`, including
  through source aliases, module constants and native compile-time assertions.
- Import scoped C++ enums that a header re-exports through namespace `using`
  declarations, preserving the original enum type and enumerators.
- Share a scoped enum across automatically imported headers when Clang
  observes the same definition and enum values in each header.
- Share scoped enum types between a forward-only header and a separate
  defining header when Clang resolves a common declaration.
- Import scoped enum aliases created by C++ `using` or `typedef` and
  re-exported by a namespace `using` declaration.
- Discover unambiguous free functions re-exported by C++ namespace `using`
  declarations, retaining the usual signature and `noexcept` checks.
- Select an exact signature from a C++ overload set exposed by namespace
  `using`, including sets with both direct and re-exported declarations.
- Resolve C++ free functions and scoped enum types through namespace aliases
  in header registrations and explicit discovery plans.
- Select native constructors, methods, static factories and nested enumerators
  through C++ namespace aliases in discovery plans while preserving the
  original owner type and access rules.
- Register reviewed C++ import selections directly in `pomeranian.json`.
  Requested selections use the discovery plan's signatures and per-operation
  contracts during ordinary `pomec` commands.
- Discover public methods inherited through C++ base classes, including
  multiple bases with a unique declaring class and virtual diamonds.
  Calls preserve the declaring class's exact member-pointer type
  and the derived owner's borrowing and consumption.
- Discover ordinary methods exposed by class `using Base::method`
  declarations. Clang's visible overloads combine with the methods declared
  directly on the selected class.
- Discover parameterized constructors inherited through `using Base::Base`.
  The generated wrapper constructs and owns the complete derived object.
- Discover implicit default constructors with explicit zero-argument
  signatures and public `= default` constructors with compiler-checked
  exception specifications.
- Verify computed `noexcept` on ordinary and inherited constructors using
  the generated wrapper's actual construction expression.
- Discover inherited C++ member operators and class `using` re-exports
  with exact receiver and argument signatures.
- Discover public scoped C++ enums inherited by derived classes, including
  class aliases, class `using` selections and signatures using the derived name.
- Discover enum signatures of unambiguous re-exported C++ functions from
  their native function type, including direct imports without a separate
  type or enumerator selection.
- Select re-exported C++ enum overloads by exact type and passing modes,
  preserving the chosen declaration's nonthrowing contract.
- Discover inherited scalar conversion operators, including public re-exports
  through class `using` declarations and exact borrowing or consuming
  receiver overloads.
- Use scoped C++ enums in native struct fields, fixed array members, local
  native unions and type-based alignment requests. The compiler preserves
  each enum's identity and checks array bounds and active union members.

## 0.1.2

- Adopt Koichiro v0.4.0. Rename the checker options, environment variable,
  configuration keys, source annotations and internal interfaces. KIR v2
  carries the renamed checker requirements. See the
  [migration guide](docs/koichiro-migration.md).
- Declare native C++ structs with named scalar members in declaration order,
  aggregate initialization, copying, named field access and layout queries.
  Pass and return these structs by value in direct calls, including across
  source modules that share the type through a source import.
- Nest native structs by value and use chained field access, whole-member
  assignment and nested offset queries.
- Declare fixed scalar array members in native structs, with partial
  initialization and checked element access on C++ array storage.
- Write fixed-length array types as `T[N]` and multidimensional types as
  `T[N][M]`. Earlier prefix spellings keep source compatibility.
- Use multidimensional scalar arrays as native struct members with nested
  initialization and bounds checks at every subscript.
- Declare native struct arrays such as `Point[3]` and `Point[2][2]` as
  struct members. Initialize and copy elements by value and update their
  named fields through the original C++ array storage.
- Use constant array subscripts in native member layout queries such as
  `offsetOf<Frame>(points[1].x)`, including in `staticAssert`.
- Query native integer and boolean struct layouts in freestanding builds.
  The configured array and record limits cover nested arrays and empty
  C++ structs, and indexed offsets resolve during native translation.
- Use bounded native structs in freestanding functions, including partial
  initialization, by-value calls, copies and checked array-member access.
  The native build audits these objects before publishing them.
- Use numeric compound assignments and statement increments or decrements on
  native struct fields and indexed array members. Evaluate the right-hand side
  before the checked member path.
- Read `.length` from native array members and partially indexed rows,
  including in freestanding builds.
- Resolve scalar C/C++ imports directly from project-registered headers
  during a normal build.
- Match C++20 default atomic orders and add scalar compare-exchange forms
  that write back to the expected binding on failure.
- Query native union offsets and expose valid native boolean bit representations.
- Declare local scalar C++ unions and access their named members directly.
  The compiler verifies which member is active before Koichiro and native build.
  Omitted initializers and empty braces follow C++20, with member order preserved.
- Construct, copy and read two-member tagged scalar unions through a
  high-level API. Koichiro checks each guarded projection before native build.
- Read and write fixed-address device registers in freestanding objects with
  `mmioRead<T>` and `mmioWrite<T>`. The build requires a register map and
  successful configured Koichiro verification before compiling each access.
- Build freestanding objects with local lock-free scalar atomics and fences.
  The native build audits atomic objects for external dependencies and writable static storage.
- Share automatically managed `Atomic<T>` scalars between hosted tasks.
  Wait for a value change and notify one or all waiters.
- Add atomic load, store, exchange and strong or weak compare-exchange for
  fixed-width integers and booleans on the hosted C++20 backend. Integers also
  support arithmetic and bitwise fetch operations. Atomics and thread and
  signal fences take explicit memory orders. Source assertions can check native
  lock-free and alignment traits.
- Search configured Pomeranian catalogs, the public vcpkg registry, Conan
  Center, GitHub and GitLab.com in one command with `pomec search`.
- Add, restore, update and remove vcpkg dependencies from `pomec`, including
  in standalone C and C++ projects.
- Install, update and uninstall direct Git source packages with a checked-in
  lock file and package-name imports.
- Resolve transitive Git source dependencies from `pomec.package.json`.
  Each library can use its own dependency versions.
- Install source packages by name using a project's local or HTTPS catalog.
  The lock preserves the selected repository and version requirement.
- Support explicit prerelease versions, build labels and comparison groups
  in source package requirements. Bare installs still select stable releases.
- Find Koichiro on PATH during bootstrap and remember the selected Koichiro and Clang
  executables for subsequent compiler and binding discovery commands.
- Add `pomec package` to build a checked static C++ library and install a
  relocatable CMake target, with optional vcpkg manifest dependencies.

## 0.1.1

- Use `.pome` for new projects, command help and the quickstart example.
  Existing `.kirsrc` files can import and be imported by `.pome` files.
- Reject native or emitted artifact destinations reserved for Pomeranian source.

## 0.1.0

Initial experimental Pomeranian source-language release. The release build
identifies itself as `0.1.0`.

- Independent TS-like source frontend, KIR validation and C++20 generation.
- Apache-2.0 for Pomeranian and additional permission to distribute generated
  C++ sources, headers and binaries under terms of your choice.
- Floating rounding, sign and adjacent-value operations can be evaluated in
  module constants and in integer-valued fixed array lengths.
- Typed control flow, functions, records, classes, selected generics, collections
  and source modules, within the documented capability profiles.
- Local arrows infer their return type from their expression or block body,
  including branches, destructured parameters and checked captures.
- Local arrows can omit parameter types when the enclosing callable signature
  or array algorithm supplies them. An immediate call can supply the types
  from its arguments. Single-parameter arrows can use `x => ...`.
- The expected type of an immediate call can guide checking its arrow result,
  including narrow literals, empty collections and returned callables.
- A known callback signature also checks unannotated arrow results when the
  arrow explicitly types all of its parameters.
- Array algorithms supply more result context to inline arrows. A typed map
  result supplies its element type, folds use the accumulator type, and
  `forEach` and Box payload transformations use their declared result rules.
- A typed `flatMap` destination supplies the inline arrow's chunk type or
  literal element type, including empty chunks and conditional or block returns
  of different lengths.
- `flatMap` blocks on owning inputs can combine fixed and owning chunks with
  the same element type, including captured arrays and checked function results.
- Conditional `flatMap` returns can combine compatible fixed and owning
  chunks, including nested conditions and empty literal branches.
- Fixed-input `flatMap` with a typed owning result supports the same inferred
  chunk joins and appends one chunk at a time. Equal fixed chunks keep their
  shape and the final result can exceed 4,096 elements.
- Fixed-input `flatMap` can stream chunks from resolved named, generic and
  borrowed method callbacks into an owning result. When both extents are
  fixed, the result reserves its exact element count.
- An owning `flatMap` result can take over the first nonempty owning chunk's
  storage. Later chunks move their elements into the result. This applies to
  fixed inputs, owning arrays and arrays of Box values.
- Inferred `flatMap` returns use the destination element type in spread
  literals and `concat` segments. Fixed chunks preserve their shape within
  the fixed storage budget, and larger concatenations become owning chunks.
- The same inference reaches nested `concat` calls, conditional operands
  and builtin `.concat(...)` method chains.
- Plain array literals in inferred `flatMap` returns use owning chunks
  when an `Array<T>` destination would otherwise exceed the fixed storage
  or nesting limits.
- An unannotated `flatMap` result can join differently sized chunks with
  the same element type. Empty returns can learn their element type from
  another conditional branch or block return.
- Number-only literals in unannotated `flatMap` returns use the common
  numeric element type established by other checked chunks, with ordinary
  range and element checks.
- Plain `flatMap` chunks can mix number literals and computed values of a
  common numeric type. The computed values supply the literal width across
  conditional branches and block returns.
- In unannotated `flatMap` callbacks, typed spread sources supply the
  numeric element type to adjacent literal segments and other returns.
  Fixed chunks use owning storage when they exceed the fixed limit.
- The same inference reaches numeric literals inside nested inline spreads.
  Empty pieces take their element type from another piece of the chunk.
- Builtin `concat(...)` in unannotated `flatMap` callbacks infers numeric
  literals across operands and sibling returns, including nested
  concatenations, conditional operands and spreads.
- Builtin array `.concat(...)` supports the same inference across literal
  receivers and mixed call chains in unannotated `flatMap` callbacks.
- Conditional array receivers of `.concat(...)` in `flatMap` infer a shared
  element type, including empty branches, and evaluate only the selected
  branch.
- Inferred `flatMap` callbacks can obtain the type of an entirely empty
  concatenation from a later operand or another return, including string
  and boolean results.
- Fixed `[0]T` chunks preserve their shape when joined with inferred
  empty chunks in conditional and block `flatMap` callbacks.
- The C++ emitter combines nested array concatenations of builtin scalar
  and string elements to avoid intermediate arrays.
- Fixed string concatenation moves the strings from private operands into
  the result while preserving borrowed inputs and ordered snapshots.
- Nested concatenations of fixed string arrays can share one result
  construction. Fixed and owning flattening move string values from
  private rows and keep borrowed rows intact.
- Generated C++ record equality is available only for recursively
  comparable fields, including when specializations share a field layout.
- Generated `comparable` templates use the same recursive value rules,
  including for fixed arrays and complex values.
- C++ templates for `integer`, `signedInteger` and `unsignedInteger`
  accept the exact-width Pomeranian integer types. Number, ordering and
  value comparison share the same integer type rules.
- Checked division and unary integer operations, midpoint, GCD and LCM
  can initialize module constants and determine fixed array shapes.
- Checked bit ceiling, integer alignment and checked or saturating
  integer conversion also work in constant expressions. Checked
  conversion folds both integer and floating-point inputs.
- Map `filter` and `partition` infer arrow parameter types and can specialize
  named generic predicates using their value and key types.
- `value as T` syntax for explicit numeric conversions, with the same
  fixed-width behavior as `T(value)`.
- Automatic ownership/cleanup and selected C++ library binding contracts.
- Canonical `pomec` and `pomeranian-bindings` commands with version output.
- `pomec build` for checked hosted native executables, with include/link options,
  cancellation cleanup and preservation of an existing output on failed checks
  or compilation.
- `pomec run` for temporary checked builds, standard-stream and argument
  forwarding, program exit-status propagation and optional execution deadlines.
- Built-in `std/console` with typed `print`, `println`, `log`, `warn` and
  `error` output to the standard streams. Direct calls accept mixed string,
  boolean and numeric values.
- Hosted `main(): void` entrypoints and explicit stdout and stderr flushing
  through `std/console`.
- Checked `std/console` input with `readByte()` and byte-limited `readLine()`.
- Bulk binary console I/O with owning `Array<uint8>` inputs and results.
- Bounded whole-stdin reads into an owning string or byte array with
  `std/console.readAllText` and `readAllBytes`.
- Explicit version-1 project JSON for build/run entrypoints, native paths,
  tools, owner-pool capacity and deadlines, with CLI overrides and rejected
  ambiguous or unsupported settings.
- `pomec check` for Kenbi-gated hosted program/library syntax checking without
  linking or execution; `pomec emit` for atomic C++/KIR/native/C ABI header output.
- `pomec doctor`, `init`, `test`, `fmt`, `bindings` and `deps` for project setup,
  checked tests, source formatting and C++ integration.
- Kenbi-gated ELF objects with `pomec build -c` and host assembly with
  `pomec emit -emit asm`.
- Source Kenbi contracts use standalone `// @...` comments on functions,
  blocks, assignments or native imports, according to the contract.
- Source `@invariant` on private nongeneric functions, including calls that
  omit trailing default arguments. Kenbi checks supplied and default values.
- Source `// @preserves` and `// @invalidates` for Array storage contracts,
  with reference-validity checks required by either annotation.
- Explicit `// @spatial` and `// @initcheck` source markers, project and CLI
  checks for the mandatory bounds and initialization analyses.
- Source `// @counted_by(pointer: count)` on verified C++ imports of
  read-only fixed arrays. Kenbi checks the frozen adapter against the
  element-count argument passed by the generated wrapper.
- Source `// @unique(pointer)` on verified C++ imports of read-only fixed
  arrays, including combined bounds and exclusivity contracts.
- Mandatory Kenbi verification before publishing C++, KIR or headers, and
  explicit rejection of nonzero Kenbi Red counts across compiling commands.
- Required lock, tagged-union and reference checks on request from source
  annotations, project settings or `-kenbi-checks`. Reference checking
  requires a Kenbi binary with the corresponding analysis axis.
- Tool-independent command help and the `pomec version` alias.
- Checked source bootstrap producing a matching frontend/CLI bundle and a
  relative-path SHA-256 build inventory.
- Local deterministic source candidates tied to the recorded build and complete
  native smoke matrix, with checksum and evidence sidecars.

Support limits and compatibility policy are listed in
[the v0.1 scope](docs/release-v0.1.md).

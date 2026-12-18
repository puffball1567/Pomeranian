# Getting started with Pomeranian

The commands below build Pomeranian from the current checkout. The
[v0.3 release scope](release-v0.3.md) lists the supported platform and features.

## Requirements

The documented verification environment is **Linux x86_64**, Go **1.26.10**,
Clang **14.0.0** with C++20/libstdc++, and **Koichiro v0.4.4** in release mode.
Other host/toolchain combinations are not part of this first verified release
profile. Nim is needed only when building Koichiro separately, not to generate or
compile Pomeranian programs.

To build Koichiro v0.4.4 from source, check out tag `v0.4.4` at commit
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, install its prerequisites, and
run `nimble build -d:release` from the Koichiro checkout. Put the resulting
`koichiro` on PATH or pass its path during setup below. See the
[release verification record](verification/koichiro-v0.4.4.md) for the binary
identity and tested features. Version 0.4.4 resolves the
[loop reassignment false positive](verification/koichiro-class-loop.md).
The compiler continues to stop on Red findings.

[Go installation instructions](https://go.dev/doc/install) cover installing
the Go toolchain used for this build.

## Per-user installation

Run `sh scripts/install.sh` from this checkout for a managed compiler.
The installer can fetch Koichiro and retain multiple compiler versions.
See [install and switch pomec](compiler-installation.md).

## Build the compiler bundle

Follow the [v0.3.0 upgrade instructions](release-v0.3.md#upgrading-from-v020)
to build a fresh bundle and regenerate saved KIR. Projects older than
v0.1.2 also need the [Koichiro migration guide](koichiro-migration.md).

With `go`, `clang++` and `koichiro` on PATH, run the following from the
root of this source checkout. Omit `-ldflags` for a development build.

```sh
GOTOOLCHAIN=local go run -buildvcs=false \
  -ldflags=-X=go-to-nim/internal/buildinfo.Version=0.3.1 \
  ./tools/pomeranian-bootstrap
build/pomeranian/pomec doctor
```

The bootstrap accepts `-koichiro /path/to/koichiro` and `-cxx /path/to/clang++` if
the tools are outside PATH. `KIR_KOICHIRO` can also select Koichiro. The build
verifies static positive controls and checks every frontend translation unit
for ownership, bounds and initialization before compiling the frontend and
building both CLIs. Native frontend compilation can take several minutes.
To compile several translation units at a time, add `-jobs 4` to the bootstrap
command. The default is one job. The complete Koichiro check finishes before
any compilation starts. Parallel jobs use more memory and temporary disk
space. The linker receives objects in source order.
Go toolchain downloads are disabled for the child Go builds.

The output directory must be new; an existing bundle is not overwritten.
Choose another `-out` path for another build. Failed builds clean their staging
and scratch files and publish no incomplete bundle. No generated native code
is compiled by the positive controls.

### Select a fixed Koichiro release

If a sibling Koichiro checkout is also used for active development, keep a
separate copy of the release executable. From the Pomeranian root, first
confirm that the sibling binary reports `koichiro 0.4.4`. Use fresh paths
for the installation.

```sh
../koichiro/koichiro --version
install -D -m 755 ../koichiro/koichiro build/koichiro-v0.4.4/koichiro
GOTOOLCHAIN=local go run -buildvcs=false ./tools/pomeranian-bootstrap \
  -koichiro build/koichiro-v0.4.4/koichiro -out build/pomeranian-koichiro-v0.4.4
env -u KIR_KOICHIRO build/pomeranian-koichiro-v0.4.4/pomec doctor
env -u KIR_KOICHIRO build/pomeranian-koichiro-v0.4.4/pomec run examples/quickstart/main.pome
```

`doctor` should show Koichiro 0.4.4 at the versioned path. The quickstart
prints `42`. The installed compiler reads `pomeranian-tools.json` beside
the executable. The KIR and frontend test suites locate the versioned
executable automatically and check its reported version. Ordinary use of
this installation requires no checker flag or environment variable.

### Bundle contents

The bundle contains:

- `pomec`: source-to-KIR/C++ driver.
- `pomeranian-bindings`: selected Clang declaration discovery.
- `pomeranian-frontend`: the matching independent C++ frontend.
- `pomeranian-tools.json`: local paths to the Koichiro and Clang executables selected at setup.
- `build-manifest.json`: version, relative source hashes, tool/artifact hashes,
  frontend flags and checker summary.
- `LICENSE`, `NOTICE`, `THIRD_PARTY_NOTICES.md` and
  `docs/generated-output-permission.md`: license and attribution documents.
  The `licenses/go` directory contains the selected Go toolchain's license
  and the notices found for the standard-library dependencies used in the
  build. Keep these files with any copies of the built bundle.

The manifest detects changed inputs and identifies artifacts. It is not a
signature, a hermetic-build claim or a proof about arbitrary external libraries.
Move the three executables together with `pomeranian-tools.json` when
the tool paths will remain valid. The driver finds both the frontend and the
local settings beside its executable, including when invoked through a
symlink. If you move Koichiro or Clang, update its path in
`pomeranian-tools.json`. You can remove the file to use PATH, or select
different tools with flags or in an explicit
[project file](project-files.md#fields-and-precedence).

```sh
build/pomeranian/pomec -version
build/pomeranian/pomeranian-bindings -version
```

Both commands report the bundle version. Version queries do not require a
frontend, source file, binding plan or Clang execution.

## Generate and run a program

The compiler command is `pomec`; Pomeranian remains the language name.
`pomeranian-bindings` and `pomeranian-frontend` retain their existing helper names.
New bootstrap bundles contain `pomec`. The `tools/pomeranian` package remains a
compatibility entrypoint with the same options and compilation behavior.
The [command verification record](verification/pomec-command.md) includes the
new bundle identity and native smoke results.

[The first example](../examples/quickstart/main.pome) sums a fixed array.

```sh
build/pomeranian/pomec build -o build/main examples/quickstart/main.pome
./build/main
```

The build command generates C++, checks the static controls and generated unit
with Koichiro, then invokes Clang/C++20 at O2. The example prints `42`. Failed
verification or compilation preserves a previous executable and cleans staging.
The command does not execute the program. See [native build](native-build.md)
for search/link options, deadlines and the initial Linux x86_64 host profile.

To build and execute with automatic temporary-file cleanup:

```sh
build/pomeranian/pomec run examples/quickstart/main.pome
```

This also prints `42`. The same mandatory generated-code checks run before
execution. [Running programs](running-programs.md) covers arguments, streams,
exit status and the optional execution deadline.

For C++ source output and a manually controlled native pipeline:

```sh
build/pomeranian/pomec emit -executable -o build/main.cpp examples/quickstart/main.pome
```

The public driver emits file-wide Koichiro opt-in comments for ownership, bounds
and initialization in C++ implementation output. They configure analysis;
they are not a verification result. Run Koichiro before native compilation and
stop if it reports an error. In a shell, the conditional chain below enforces
that order:

```sh
"<path-to-koichiro>" --format=json build/main.cpp -- -std=c++20 &&
  clang++ -std=c++20 -O2 build/main.cpp -o build/main &&
  ./build/main
```

The checker prints JSON, followed by the program's output `42` on success.
No generated program is executed after a checker or compiler failure.
The [second example](../examples/quickstart/modules.kirsrc) combines a relative
function import and a local value class; substitute its source filename to run
it through the same steps. It also prints `42`.

For validated KIR JSON instead of C++:

```sh
build/pomeranian/pomec emit -emit kir \
  -o build/main.kir.json examples/quickstart/main.pome
```

Without `-executable`, C++ output has no generated `main`. Library mode and
selected C ABI exports are documented in [the source driver](cpp-source-driver.md).
New projects use `.pome`. Relative imports can refer to either `.pome` or
existing `.kirsrc` files using their full filenames.

## C++ libraries

Register a header in `cppHeaders` for
[automatic scalar imports](cpp-header-discovery.md#automatic-scalar-imports).
The [owning string-array example](cpp-native-string-arrays.md) contains native
headers, explicit selections and source code. `pomeranian-bindings` emits the
catalog consumed by `pomec -cpp-bindings`. Native include and link flags
must also be supplied to the final compiler. Discovery parses declarations; it
does not prove a library's lifetime promises or automatically bind every header.
Use the explicit [verified import profile](cpp-verified-imports.md) where it
applies. Full arbitrary C++ discovery and general source pointer/manual blocks
remain outside v0.3's implemented scope.

## Diagnostics and help

`pomec help` lists the command interface; `pomec help check` and
`pomec help emit` describe verification and source-output options. Use
[`check` and `emit`](compiler-commands.md) to validate an entry or produce
artifacts without building/running an executable. `pomec version` is an alias
for the existing standalone `-version` query.

`pomec -h` and `pomeranian-bindings -h` describe current options. Errors go
to standard error and return a nonzero exit status. Generation returns no source
artifact on failure; shell redirection can still create an empty destination
file. Treat a failed generation command as a failure rather than compiling that
file. The driver never silently chooses a frontend from `PATH`.

Development and memory checks are described in [contributing](../CONTRIBUTING.md)
and the [verification index](koichiro-compiler-verification.md).

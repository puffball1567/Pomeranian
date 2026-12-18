# Project and compiler workflow

Use [compiler management](compiler-installation.md) to install, update or switch pomec.
See [multi-target projects](project-workflows.md) for named examples,
native dependencies, runtime library paths, prebuild hooks, cache reuse
and cleanup. Use `pomec help <command>` for flags. Run the
[one-time setup](getting-started.md#build-the-compiler-bundle) to build the
compiler bundle with its Koichiro and Clang selections.

```sh
pomec doctor
pomec init sample
pomec test -project sample/pomec.json
```

`doctor` prints the paths and versions of the selected frontend, Koichiro and
C++ compiler. It also checks configured include and library directories. The
frontend version line identifies its driver protocol. Use `check` to validate
an actual program and `build` to validate linking.

`init [directory]` creates `pomec.json` and `main.pome`. The sample prints
42 and its build output is `build/main`. The default directory is the current
directory. Each destination must be absent.

`test` accepts explicit source entries or discovers tests from the current
project. By default it scans `tests/**/*.pome` and falls back to the entry
when no tests exist. Use `pomec test --filter choices` to select matching
cases. Each case is a Pomeranian program and a nonzero
exit status fails the case. Program output goes to stdout. Case status and
the summary go to stderr. Explicit cases run in argument order and the CLI exits
nonzero if any fail. `-run-timeout` defaults to 30 seconds per case. Each build
uses the same Koichiro gate as `run` and cleans up its temporary executable.

```sh
pomec test -project pomec.json tests/first.kirsrc tests/second.kirsrc
pomec fmt --check src/main.kirsrc
pomec fmt -w src/main.kirsrc
pomec fmt src/main.kirsrc
```

`fmt` adjusts brace indentation and trailing whitespace in code. It preserves
line endings, inline spacing, semicolons and the contents of comments and
literals, including template interpolation. `-w` replaces changed regular
files atomically. `--check` lists paths needing formatting and exits nonzero
when there are changes. The default writes one formatted source to stdout.

## C++ bindings and dependencies

```sh
pomec bindings -plan selections.json -I include > bindings.json
pomec deps -project pomec.json
```

`bindings` shares the declaration selection and reviewed contract handling of
`pomeranian-bindings`. Supply the functions and contracts in a plan. The
result is the catalog consumed by `-cpp-bindings` or the project's
`cppBindings` field. See [verified imports](cpp-verified-imports.md) for
contracts requiring Koichiro. Binding discovery uses the bundle's Clang
selection. Pass `-clang` to select a different executable.

`deps` uses the frontend's module resolution rules and returns versioned JSON
with sorted canonical source paths and built-in module names. It includes
the selected catalog path and its header names before C++ include resolution.
For transitive C++ includes, use the native compiler's dependency reporting.

## Object files and assembly

```sh
pomec build -c -o build/main.o main.pome
pomec build -c -library sample -o build/sample.o library.pome
pomec emit -emit asm -executable -o build/main.s main.pome
pomec emit -emit asm -freestanding core.pome
```

`build -c` produces a Linux x86_64 relocatable ELF object. It requires an
explicit `-o` and checks the artifact before replacing an existing object.
`-library` selects an exported library. `emit -emit asm` writes to stdout or
the requested file. Assembly includes a program entry point when
`-executable` is selected. Both operations pass generated C++ through Koichiro
before Clang runs and use the host data model. Freestanding options select
the restricted source profile and `-ffreestanding` for Clang.

## Library packages

`pomec package -project pomec.json` exports an installed static library and
C++ header as a CMake target. See [library packages](library-packages.md) for
the project fields, vcpkg integration and consumer configuration.

## Source dependencies

Use `pomec search QUERY` to find packages and public repositories across
vcpkg, Conan Center, GitHub, GitLab.com and the configured Pomeranian catalog.
`pomec install vcpkg:PORT` adds and installs a vcpkg dependency, including in
standalone C and C++ projects. See [vcpkg dependency management](library-packages.md#managing-vcpkg-dependencies).
Use `pomec install NAME[@VERSION]` with a configured catalog, or specify the
Git repository and version directly. Manage the lock with `pomec update` and
`pomec uninstall NAME`. See [source packages](source-packages.md). Commit
the lock file so other checkouts can restore the same dependencies.

Results and reproduction steps are in the
[workflow verification record](verification/workflow-and-cpp-reference.md).

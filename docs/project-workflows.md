# Projects with multiple executables and native dependencies

With a current compiler bundle on PATH, try the [bridge project](../examples/projects/bridge/pomec.json).
It builds a C++ selection helper and generates its import catalog from a
[reviewed plan](../examples/projects/bridge/selections.json).

```sh
cd examples/projects/bridge
pomec run
pomec run --example choices
pomec build --all-examples --release
pomec test --filter choices
pomec clean
```

## Selecting a project

With no source argument, project commands look for `pomec.json` in the current
directory. A direct source such as `pomec run file.pome` uses standalone mode.
Pass `--cache` with a source file to discover the local project and enable
reuse. An explicit `-project path` takes precedence in both cases. A discovered
project that sets a frontend, compiler or checker requires explicit selection
after reviewing those paths.
Use `pomec help run` to see the options without loading a project.

The existing [version 1 settings](project-files.md) also support the following
fields. This example assumes the libraries, headers and binding plan already
exist.

```json
{
  "version": 1,
  "entry": "examples/panel.pome",
  "output": "build/panel",
  "includeDirs": ["native/include"],
  "libraryDirs": ["native/lib"],
  "runtimeLibraryDirs": ["native/lib"],
  "rpath": true,
  "libraries": ["cbss_window", "SDL3"],
  "cache": true,
  "examples": {
    "choices": { "entry": "examples/choices.pome" },
    "editor": {
      "entry": "examples/editor.pome",
      "output": "build/editor",
      "libraries": ["editor_core"]
    }
  },
  "native": {
    "cpp": { "sources": ["native/bridge/**/*.cpp"] },
    "bindings": { "plan": "bindings/plan.json" }
  },
  "tests": {
    "include": ["tests/**/*.test.pome"],
    "cases": {
      "choices": {
        "entry": "tests/choices.test.pome",
        "libraries": ["fixture"],
        "env": { "APP_MODE": "test" },
        "platforms": ["linux"],
        "requiresEnv": ["DISPLAY"]
      }
    }
  }
}
```

## Targets and link order

- `--example NAME` selects a target for `build`, `run`, `check`, `emit` or
  `deps`. The project can omit `entry` when only named targets are used.
- `build --all-examples` queues examples in name order and rejects duplicate
  output paths. Each successful build publishes its own executable.
  The default example output is `build/examples/NAME`. A main entry with
  no output in an automatically selected project uses `build/<entry stem>`.
- `--release` requests `-O 3` for `build`, `run` or `test`. An explicit `-O`
  wins. Release builds keep the same verification requirements.
- Project settings resolve against the configuration directory. Include
  directories, library directories and library names are concatenated in
  project, target, CLI order. Repeated libraries are preserved.
- `libraryDirs` selects link-time search directories. `runtimeLibraryDirs`
  prepends paths to the executed child's `LD_LIBRARY_PATH` on Linux.
  Target `env` values apply to that child only. The child's working directory
  remains the caller's directory. The shell, compiler and checker environment
  stays unchanged.
- `rpath: true` also embeds the absolute runtime directories in the linked
  executable. The verified Linux linker emits `DT_RUNPATH`. Use this for
  direct dependencies on the same machine. Moving a build or loading
  indirect dependencies may require different paths. Omit it for builds
  that must not embed local paths. Only Linux x86-64 is currently supported.

## Test discovery

`pomec test` searches `tests/**/*.pome` by default. Without a `tests` section
or discovered programs it runs the project entry for compatibility.
A `tests` section selects only its `include` patterns and named `cases`.
An explicit case takes precedence over discovery for the same file.
Several named cases can exercise one program with different settings.

`**` as a complete component matches zero or more directories. Patterns
use slash separators, stay within the project and skip symlinks. Matched
paths are sorted and deduplicated. Explicit CLI test files retain argument
order and replace discovery. `--filter TEXT` selects names or filenames
containing the literal substring. An empty selection fails before hooks run.

Cases can add the same directories, libraries and environment as examples.
`platforms` accepts OS names or OS-architecture pairs such as `linux-amd64`.
`requiresEnv` checks nonempty variables inherited from the caller before
case overrides. Unmet conditions produce `SKIP`. A nonzero program exit
fails a case. A numeric value printed by `result()` is program output.

## Native build steps

1. Optional prebuild steps run once per `build`, `run` or `test` invocation
   that has a runnable target. Each command runs in a separate `/bin/sh -ec`
   in the project directory. A failure stops the build. Review the commands
   and pass `--allow-scripts` each time. Neither automatic discovery nor
   `-project` grants permission. Script output goes to diagnostics.
2. `native.bindings.plan` drives the same Clang discovery as `pomec bindings`.
   The generated catalog is temporary and uses the target's include paths and
   definitions. Use `cppBindings` for a prebuilt catalog, or pass an explicit
   `-cpp-bindings` override. Discovery runs on each build so header or
   signature changes are visible before generation.
3. `native.cpp.sources` expands required patterns for `.cpp`, `.cc` and `.cxx`
   files. The driver stages private copies with mandatory Koichiro opt-ins.
   It checks the generated program and each bridge with matching defines
   and include paths before object compilation. `pomec check` checks the
   bridges without linking. All inputs needed by `check` must already exist.
4. The driver links checked objects with the selected libraries. The bridge
   source list applies to hosted executables. A single `build -c` object
   cannot include those extra translation units.

For an external build add a generic hook, for example

```json
{
  "scripts": {
    "prebuild": [
      "cmake -S vendor -B build/vendor -G Ninja",
      "cmake --build build/vendor"
    ]
  }
}
```

A Rust dependency can use a command such as
`cargo build --release --manifest-path native/rust/Cargo.toml` in that list.
The external build tool handles its own dependency graph. Supply the resulting
library through the regular library settings and a compatible interface.
Hooks run with the caller's privileges. Code compiled inside a hook and
prebuilt libraries are outside pomec's Koichiro checks.

## Parallel builds and per-library settings

`pomec build --jobs 4` allows up to four concurrent compilation jobs.
`-j 1` selects serial execution. The default for `build`, `run` and `test`
is the smaller of four and the Go runtime's CPU limit. Each target completes
its Koichiro checks before compiling any of its objects. Linking waits for
all objects and preserves input order. With `build --all-examples`, targets
share this limit, run after a single prebuild step and can finish out of
order. Tests still run in sequence. For `package`, an explicit job count is
passed to CMake through `--parallel`. Otherwise CMake uses its own default.

Use `native.cpp.libraries` for groups of local C++ sources with private
compile settings. In this example both groups can call the same function
defined in `common.cpp`. Each group can use a different `config.hpp` and
a different value of `MODE`.

```json
{
  "version": 1,
  "entry": "main.pome",
  "cache": true,
  "native": {
    "cpp": {
      "sources": ["native/common.cpp"],
      "libraries": [
        {
          "name": "reader",
          "sources": ["reader/*.cpp"],
          "includeDirs": ["reader/include"],
          "cppDefines": ["MODE=1"],
          "standard": "c++17",
          "optimization": 1
        },
        {
          "name": "writer",
          "sources": ["writer/*.cpp"],
          "includeDirs": ["writer/include"],
          "cppDefines": ["MODE=2"],
          "standard": "c++20"
        }
      ]
    }
  }
}
```

The generated code and shared sources use C++20. Groups accept C++17 or
C++20 and optimization levels 0 through 3. Omitted settings inherit the
target defaults. Private include directories precede shared include
directories. A private macro must not redefine a shared one. Koichiro,
preprocessing and compilation receive the same group settings. Keep
declarations and layouts that cross a group boundary compatible.

Each file belongs to one group or the shared source list. All groups are
linked as objects in declaration order after the shared sources. The
top-level `libraries` list still selects existing libraries at link time.
These settings do not run dependency build scripts or create archives.

## Incremental builds and cleanup

Enable local reuse with `"cache": true` or `--cache`. `--no-cache` forces
fresh checks and compilation. The default is off. The cache stores each verified object
under the project path, input identity and build fingerprint. Different
configurations can coexist. On a miss, concurrent processes lock only the
requested object and recheck it after acquiring the lock. Successful writes
publish atomically. Changing one group's private flags leaves unrelated
objects reusable. Never share the cache with an untrusted user.

The fingerprint includes driver, frontend, compiler and checker binary
digests, environment, host, flags, project settings, resolved source inputs,
binding catalog, staged C++, Koichiro options and contracts, preprocessor
output with comments, and compiler-reported headers. An unreadable dependency
graph disables reuse. Changed inputs during compilation fail the build.
A corrupt object or a mismatched key requires a fresh Koichiro pass. Reuse
is reported on stderr. The final link runs every time so external library
changes take effect. Use `--no-cache` when changing external toolchain
components that are not captured by those inputs.

`pomec clean --cache` removes cached objects and verification entries for
the selected project. `pomec clean` also removes unchanged local executables
tracked by successful project builds. Untracked files, edited outputs,
external build directories and package installations are preserved.

See the [workflow verification results](verification/project-workflow.md).

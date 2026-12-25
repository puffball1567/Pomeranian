# Project files

Project commands share a versioned JSON format. Without a source filename,
they look for `pomec.json` in the current directory. Select a different file
with `-project`. See [multi-target workflows](project-workflows.md) for
examples, test discovery, runtime libraries, build hooks and caching.

```json
{
  "version": 1,
  "target": "linux-x86_64",
  "entry": "src/main.pome",
  "output": "build/app",
  "moduleRoot": "src",
  "optimization": 2,
  "boxSlots": 64,
  "buildTimeout": "2m",
  "runTimeout": "10s"
}
```

```sh
pomec build -project pomec.json
pomec run -project pomec.json -- program-arguments
```

The project can supply the source filename and build output. `run` ignores the
configured persistent output and always uses a fresh temporary executable.
`check` also ignores that output, and `emit` writes to stdout unless its own
explicit `-o` is supplied. Native link settings apply to build, run and test.
Compilation requires successful Koichiro verification. External prebuild
commands require explicit `--allow-scripts` approval for each invocation.

The [committed quickstart project](../examples/projects/quickstart/pomec.json)
can be selected from any working directory by passing its path. Its entry,
output and module root remain relative to the configuration location.

## Fields and precedence

Use the [Koichiro migration guide](koichiro-migration.md#update-project-files-source-and-scripts)
to update checker keys in an existing project and its build scripts.

| Field | Meaning |
| --- | --- |
| `version` | Required integer, currently 1. |
| `target` | Optional target ID; currently only `linux-x86_64`. |
| `entry` | Default source filename. An explicit CLI filename takes precedence. |
| `output` | Default persistent executable for `build`; other commands ignore it. |
| `moduleRoot` | Allowed source module root. |
| `cppBindings` | Reviewed native import catalog. |
| `cHeaders` | C headers for [`import c`](c-imports.md) |
| `cppHeaders` | Headers for [automatic scalar and enum imports](cpp-header-discovery.md#automatic-scalar-imports) and [reviewed C++ selections](cpp-header-discovery.md#reviewed-project-selections). |
| `koichiroChecks` | Additional required checks from `locks`, `taggedUnions`, and `references`. Source and CLI requirements are added to this list. |
| `cppDefines` | C++ preprocessor definitions in `NAME` or `NAME=TOKEN` form, shared with Koichiro and the compiler. `-D` adds definitions with distinct names. |
| `includeDirs` | Native include directories, shared with Koichiro and the compiler. |
| `libraryDirs` | Native library search directories. |
| `libraries` | Native library names, in link order. |
| `runtimeLibraryDirs` | Search directories for the executed program. |
| `rpath` | Embed runtime directories in linked executables. |
| `examples` | Named executable targets. |
| `tests` | Test discovery patterns and case options. |
| `scripts.prebuild` | Explicitly trusted external build steps. |
| `native.cpp.sources` | C++ bridge source patterns. |
| `native.bindings.plan` | Reviewed catalog generation plan. |
| `cache` | Enable verified object reuse for executable builds. |
| `package.name` | C++ namespace and CMake package name for `pomec package`. |
| `package.cShared` | Set to `true` for a Linux shared library with only [selected C exports](library-packages.md#a-shared-library-for-a-c11-project). Defaults to `false`. |
| `package.output` | New installation prefix for the package. |
| `package.vcpkgManifest` | Optional path to the package's `vcpkg.json`. |
| `package.dependencies` | CMake dependencies as `PACKAGE=PACKAGE::TARGET` strings. |
| `optimization` | Integer 0..3, equivalent to `-O`. |
| `boxSlots` | Scalar-owner pool capacity 0..4096; not a total-heap bound. |
| `maxKirMiB` | Serialized frontend KIR budget in MiB, from 1 through 256. Zero or omission uses 64. `-max-kir-mib` overrides it. |
| `buildTimeout` | Positive duration for generation/check/compile, such as `2m`. |
| `runTimeout` | Nonnegative execution duration; `0s` means unlimited. |
| `sourceRegistry` | Local catalog path or HTTPS catalog URL for initial source package lookup by name. |
| `tools.frontend` | Optional checked frontend executable. |
| `tools.koichiro` | Optional selected Koichiro release executable. |
| `tools.cxx` | Optional host C++ compiler. |

Tool precedence is **explicit CLI option > project > `KIR_KOICHIRO` (Koichiro only)
> bundle settings > PATH**. The bootstrap writes tool paths to
`pomeranian-tools.json`. Without a saved selection, the compiler looks for
`koichiro` and `clang++` on PATH. For other scalar settings, explicit CLI options
take precedence over project values and their defaults. Explicit zero values
such as `-O 0`, `-box-slots 0` and `-run-timeout 0s` are retained.
The entire project is validated before applying overrides, so a malformed
setting cannot be hidden by an override.

List values are concatenated **project first, CLI additions afterward**. This
preserves configured include/search order and library link order. To replace a
configured list, edit or select a different project file.

File/directory values in JSON resolve relative to the project file; explicit
CLI paths resolve relative to the caller's working directory. Bare tool names
such as `clang++` use PATH. Tool paths containing a separator, such as
`./tools/koichiro`, resolve relative to the project file. Paths may be absolute or
refer to parent directories; the project format is not a filesystem sandbox.
Compiler tools receive argument arrays. Only explicitly enabled prebuild scripts use the shell.

For a native library, add the existing reviewed binding catalog and paths:

```json
{
  "version": 1,
  "entry": "src/main.pome",
  "output": "build/app",
  "cppBindings": "native/bindings.json",
  "includeDirs": ["native/include"],
  "libraryDirs": ["native/lib"],
  "libraries": ["example"]
}
```

Catalog creation and library lifetime/effect contracts keep their existing
review requirements. Projects do not infer safe bindings from arbitrary headers.

## Validation and current target scope

The loader requires a regular, non-symlink file no larger than 1 MiB. It rejects
unknown fields, duplicate keys, case-variant field aliases, explicit `null`,
invalid types, trailing JSON, excessive nesting, invalid bounds/deadlines and
unsupported versions/targets. Field names use the exact spellings above.
Empty explicitly selected project paths and source filenames are errors.

Build failure preserves a previous executable. The selected configuration file
is also a protected input, including hard-linked aliases; it cannot be replaced
as a build output. `run` retains its temporary cleanup and stream/status rules.

Version 1 selects the existing hosted Linux x86_64 native profile. Cross targets,
freestanding project builds, standard-library/ABI selection and arbitrary
compiler flags remain outside this format. The wider
[target profile design](target-toolchains.md) describes their planned model;
unsupported settings are rejected rather than silently ignored.

## Verification

```sh
python3 scripts/verify-project.py --driver build/pomeranian/pomec \
  --bindings build/pomeranian/pomeranian-bindings \
  --koichiro "<path-to-koichiro>" --report build/project-smoke.json
```

The matrix runs build/run at O0/O2 for three handwritten C++ comparisons from a
different working directory, verifies CLI overrides and literal program
arguments, protects the selected configuration/output, and rejects invalid
projects without execution. Configured public C++ output also receives
ASan/UBSan and full-Valgrind checks. The complementary
[native memory matrix](native-build.md#verification-matrix) exercises the same
driver's default settings. Both scripts remove their own scratch. See the
[recorded project results](verification/project-settings.md) for identities,
configured memory results and current scope.

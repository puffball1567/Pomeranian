# Checked native builds

`pomec build` generates C++, verifies it with Koichiro, and compiles and links a
hosted executable. The initial verified profile is Linux x86_64 with a checked
Pomeranian frontend, Clang/C++20 and libstdc++. Use
[getting started](getting-started.md) to build the compiler bundle.
Use [`pomec run`](running-programs.md) to execute a temporary build instead.
Both commands accept a [project file](project-files.md) for shared settings.
Commands without a source filename look for `./pomec.json`. See
[multi-target builds](project-workflows.md) for C++ sources and checked caching.

```sh
build/pomeranian/pomec build -o build/main examples/quickstart/main.pome
./build/main
```

The program prints `42`. Options can appear before or after the single source
filename. `--` introduces a literal filename, including one starting with a
dash. Entry and output paths come from CLI options or project settings.

## Verification and output lifecycle

The command validates options, resolves the selected tools and generates C++
with the same frontend, KIR validator and emitter as source-only generation.
Ownership, bounds and initialization opt-ins are shared by both paths. Koichiro
must detect the deliberately invalid static controls and accept the complete
generated translation unit with all three axes in file mode and zero unsafe
vouches. Only `LLM_REVIEW` advisories tied to source
`@llm` notes are accepted and displayed. Static controls are analyzed only.

Compilation follows verification. Cache lookups can run the preprocessor
before verification to identify header inputs. Generated C++ is hashed across checking
and compilation; detected changes abort publication. Compilation uses C++20,
`-Wall -Wextra -Werror` and the selected optimization level. Include directories
are passed to both the checker and native compiler. Commands use argument
arrays; paths containing spaces are supported without shell interpolation.
The result must have a Linux x86_64 ELF executable/PIE header and nonzero entry
point; other architectures, object files and non-ELF outputs are rejected.

All generated files live in a private staging directory beside the requested
output. On success the executable is renamed into place. An existing regular
executable can be replaced; inputs, tools, symlinks, directories, nonexecutable
files and source/catalog files are protected. Check/compiler failure preserves
an existing output. Staging is removed on success, failure or handled
cancellation. Compiler diagnostics and progress go to stderr; the command does
not run the resulting executable or emit generated C++ to stdout.

## Options

| Option | Meaning |
| --- | --- |
| `-o <file>` | Required output executable. |
| `-project <file>` | Explicit version-1 project JSON; may supply the entry and output. |
| `-koichiro <file>` | Koichiro release checker override. |
| `-frontend <file>` | Checked frontend override; otherwise select the sibling `pomeranian-frontend`. |
| `-cxx <file>` | Host C++20 compiler override. |
| `-O <0..3>` | Optimization level; default 2. |
| `-g` | Include original source locations and DWARF debug information. |
| `-I <directory>` | Repeatable native include directory, shared with Koichiro. |
| `-D NAME[=TOKEN]` | Repeatable C++ preprocessor definition, shared with Koichiro. Definitions can also come from project `cppDefines`; each name may be supplied once. |
| `-L <directory>` | Repeatable native library search directory. |
| `-l <name>` | Repeatable linked library name. |
| `-cpp-bindings <file>` | Reviewed native binding catalog. |
| `-module-root <directory>` | Allowed source module root. |
| `-box-slots <0..4096>` | Optional scalar-owner pool capacity; not a total-heap limit. |
| `-max-kir-mib <0..256>` | Frontend KIR output budget in MiB. Zero selects the 64 MiB default. |
| `-timeout <duration>` | Complete generation/check/compile deadline; default `2m`. |

See [tool selection precedence](project-files.md#fields-and-precedence) for
the defaults. For a selected native import, first generate the binding catalog.

```sh
build/pomeranian/pomeranian-bindings \
  -plan examples/native-string-arrays/selections.json \
  -I examples/native-string-arrays > build/strings.bindings.json
build/pomeranian/pomec build \
  -cpp-bindings build/strings.bindings.json -I examples/native-string-arrays \
  -o build/strings examples/native-string-arrays/main.kirsrc
```

## Debugging source locations

```sh
pomec build -g -O 0 -o build/app main.pome
gdb build/app
```

`-g` carries source locations for functions and statements through KIR.
The generated C++ uses `#line` for the file and starting line of each mapped
statement. Native builds with `-g` also include DWARF 4 information for GDB
and runtime report symbolization. `pomec emit -g -emit cpp` includes the same
directives. Private executable function names can include the source name
after a unique numeric prefix. Parameter declarations show the source name
beside the generated name when both can be represented as C++ identifiers.
The recorded locations may contain absolute source paths.

Koichiro checks the generated translation unit in its original coordinates.
When printing a rejected finding, Pomeranian adds the original source file,
line and starting byte column if it has a matching statement. Compiler-created
operations can have generated locations, and several C++ lines can implement
one statement. Local variables and parameters still use generated C++ names.
See the [debug location verification](verification/debug-locations.md).

The C++ emitter gives wide concrete record signatures type aliases and wraps
wide template parameter lists. Private record definitions show the source
field name beside each generated slot. These definitions use the same C++
record layout and function types at either optimization level.

Catalog lifetime/effect contracts remain reviewed external assumptions. Linking
a prebuilt library does not verify that library's implementation. This command
does not establish arbitrary-library safety or a hermetic toolchain environment.

Native builds use the host data model. Use `build -c -freestanding` for a
[freestanding object](cpp-freestanding-source.md), including
[fixed-address MMIO](cpp-mmio.md) with a register map. Cross targets, custom
compiler flags and other source-generation modes are covered by the
[source-generation interface](cpp-source-driver.md).

## Verification matrix

```sh
python3 scripts/verify-native-build.py --driver build/pomeranian/pomec \
  --bindings build/pomeranian/pomeranian-bindings \
  --koichiro "<path-to-koichiro>" --report build/native-build-smoke.json
```

The matrix builds three committed examples at O0/O2, checks their output against
independently handwritten C++, runs full Valgrind, and checks separately gated
ASan/UBSan builds of public C++ output. It also runs the three examples through
`pomec run` at O0/O2, plus native stdin and normal nonzero-exit examples.
It verifies rebuilds, paths with spaces,
include/library flags and preservation of an existing executable after invalid
source or a missing checker. The script requires Python 3, Go, Clang and
Valgrind, and removes its own scratch files. ASan leak detection is disabled;
the matrix uses full Valgrind for leaks and does not run LSan.

The [recorded native-build results](verification/native-build.md) include the
independent comparison, failure-policy tests and artifact identities.

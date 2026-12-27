# Running programs

`pomec run` performs the same mandatory checked build as `pomec build`, executes
the result, and removes the temporary executable. The current host profile is
Linux x86_64 with Clang/C++20 and libstdc++.

```sh
build/pomeranian/pomec run examples/quickstart/main.pome
```

The example prints `42`. `run` uses the Koichiro and Clang selections from
[setup](getting-started.md). Each invocation links a fresh executable.
Projects can opt into [checked object reuse](project-workflows.md#incremental-builds-and-cleanup).
Use `build` to retain an executable. The `run` command rejects `-o`.

With no filename, `run` reads `pomec.json` in the current directory. With a
filename, use `--cache` to discover that project and reuse its checked objects,
or use `-project` to select the configuration explicitly. A configured
persistent output is ignored by `run`. See [project files](project-files.md).

```sh
pomec run --example choices
pomec run --cache src/main.pome
pomec run -project pomec.json -- program-arguments
```

## Arguments and standard streams

Compiler options can appear before or after the source filename. `--` ends the
compiler options and sends the remaining strings unchanged to the program:

```sh
pomec run app.pome -- --name "value with spaces"
```

Arguments are passed as OS argv, available through applicable native bindings.
They are not interpreted by a shell. A filename beginning with a dash can be
written as `./-app.kirsrc`, because `--` is reserved for program arguments here.
An entry filename is required, either from the CLI or the project. Source input
through stdin is not accepted by
`run`. This leaves stdin available for the running program.

The child inherits the caller's working directory and environment, with
target `env` overrides and project `runtimeLibraryDirs` applied only to the
child. Its stdin,
stdout and stderr use the corresponding caller streams. Build/check diagnostics
also use stderr, while stdout contains only the program's output. The temporary
build location does not change the program's working directory.

For program output, import [`std/console`](cpp-console.md) and define
`function main(): void` in the entry file. Its stdout consists of the
program's writes. The same module reads stdin with `readByte()`,
`readLine()`, and `readBytes()`. A zero-argument `result()` function takes precedence and prints
its scalar result as the final stdout line.

The committed native-I/O example reads one character and reports its integer
value. First create its reviewed import catalog:

```sh
pomeranian-bindings -plan examples/native-run/selections.json \
  -I examples/native-run > build/run-io.bindings.json
printf A | pomec run \
  -cpp-bindings build/run-io.bindings.json -I examples/native-run \
  examples/native-run/read.kirsrc
```

It prints `65` on stdout and `character read` on stderr, alongside the checker
summary. The companion `exit.kirsrc` exits normally with status 7; it is not a
crash test and contains no live user-owned resources at process termination.

## Deadlines, status and cleanup

`run` shares the [native build options](native-build.md#options), except `-o`.
`-timeout` limits generation/checking/compilation and defaults to `2m`. Program
execution has a separate `-run-timeout`, which defaults to `0` (no limit):

```sh
pomec run -run-timeout 10s app.pome
```

| Outcome | CLI status |
| --- | ---: |
| Program completes successfully | 0 |
| Program returns a nonzero status | Same program status |
| Program terminates independently by a signal | 128 + signal number |
| Generation, checking, compilation or start fails | 1 |
| Build or execution deadline expires | 124 |
| Request is interrupted | 130 |

An ordinary program failure is returned without an additional compiler-error
line; its own stderr is preserved. Deadline/interruption diagnostics identify
the affected phase. A failed build never starts the program.

The executable lives in a private `pomec-run-*` directory under the system
temporary directory or `TMPDIR`. It and all build staging are removed after
success, nonzero exit, failed build or handled interruption/deadline. For
noninteractive streams, Linux uses a separate process group so a deadline also
stops descendants. Character-device streams retain the foreground job's group
for terminal compatibility. As with normal process cleanup, uncatchable process
termination cannot run deferred cleanup.

The [native verification matrix](native-build.md#verification-matrix) exercises
`run` at O0/O2, independent Go outputs, I/O, normal status 7 and failure cleanup.
The same generated programs receive separate ASan/UBSan and full-Valgrind checks.

See [the recorded run results](verification/run-command.md) for actual command,
pseudo-terminal, memory and cleanup evidence.

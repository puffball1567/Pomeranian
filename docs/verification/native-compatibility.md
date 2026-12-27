# Hosted build and dependency checks

These [native dependency checks](../native-compatibility.md) ran on
Linux x86-64 with a locally built pomec CLI, the v0.3.2 frontend and Ubuntu
Clang 14.0.0. The checker was the [Koichiro v0.4.4 release build](koichiro-v0.4.4.md)
at revision `c7d83e383290f446916c45ff8b383e33d7d84fb3`, executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.

The smoke project used a single entry point with no native dependencies.

```pome
function result(): int64 { return 42; }
```

| Check | Observed result |
| --- | --- |
| Default hosted build | Koichiro positive control passed. One translation unit, zero Red and zero memory functions. The executable printed `42`. |
| Explicit `-cxx gcc` | Unsupported compiler diagnostic, no output executable |
| Project database containing `g++-14 -std=c++20 -c x.cc` | GCC compatibility diagnostic, no output executable |
| Valgrind full leak check on the default executable | Exit 0, output `42` |
| Non-PIE ASan and UBSan on the checked C++ output | Exit 0, output `42` with leak detection disabled |
| Standalone non-PIE LSan at O2 | Exit 0, output `42` |

A separate PIE sanitizer run ended with SIGSEGV without a sanitizer
diagnostic. The cause remains undetermined. The passing sanitizer checks
used `-fno-pie -no-pie`. This smoke program tests tool selection and has no
memory management workload.

## Dependency updates

Tests with local Git repositories confirmed that a rejected dependency
update left the lock file unchanged and the previously installed package
usable. The application printed `40` before the update, `41` after an
in-range update and `42` after a successful major upgrade. The final
program also printed `42` under Valgrind, ASan with UBSan, and standalone
LSan. Each build passed the Koichiro positive control and reported zero Red.

The vcpkg checks used a simulated installation. These tests do not establish
ABI compatibility for separately compiled native libraries.

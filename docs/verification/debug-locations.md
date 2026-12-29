# Native source location verification

The debug-location profile was verified on Linux x86-64 with Clang 14 and
the [official Koichiro v0.5.4 build](koichiro-v0.5.4.md), revision
`cd5ec18429a617f4eb8e7e60f78c10de6af2665c`, executable SHA-256
`b8f9575ba7643acbd6c71132e3e347c617b1e032f292ea22230cffa670ae77fe`.
Before compilation, Koichiro checked 256 frontend translation units and
reported 111 modeled memory functions, 33 verified functions and zero Red
findings. The baseline bundle smoke tests passed.

```sh
python3 scripts/verify-debug-locations.py \
  --driver build/pomeranian/pomec \
  --koichiro build/koichiro-v0.5.4/koichiro
```

The debug build matched the handwritten C++ output of `42` under ASan,
UBSan, LSan and Valgrind. GDB resolved the file with a space in its name
and stopped at `worker module.pome:3`. Continuing finished normally.

A failing invariant call was rejected with `INVARIANT_NOT_MAINTAINED`
with or without debug information. With `-g`, the driver added
`worker module.pome:4:3` and retained the original generated C++ diagnostic.
The invalid program was checked without compilation or execution.

## Generated C++ readability

The debug smoke also passed with the two [Koichiro v0.6.0 executables](koichiro-v0.6.0.md)
on Linux x86-64. GDB resolved the source breakpoint. The executable matched
the expected result under ASan/UBSan and Valgrind, and the rejected invariant
kept both its generated position and the mapped source position.

A multi-module background-gradient workload was emitted before and after
the record formatting change with the same frontend and `-g -executable`.
The C++ output used 82 aliases for wide record signatures. Lines over 2,000
characters fell from 1,324 to 852, and output size fell from 12,908,720 to
9,577,917 bytes. The longest line stayed at 47,366 characters.

With source names carried across module boundaries, the same workload emitted
614 distinct function symbols with source-name suffixes. That build measured
9,613,448 bytes, 853 lines over 2,000 characters and a longest line of 47,401
characters. Large expressions and some local types still expand in place.
The module probe also confirms that names in regular output are unaffected.

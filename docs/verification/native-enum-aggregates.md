# Scoped C++ enum aggregate verification

Pomeranian preserves the scoped enum type and its fixed underlying
representation when placing it in a native struct, inline array member
or local native union. The [source guide](../cpp-native-enums.md#native-aggregate-members)
shows the syntax.

## Checker identity

Verification used Koichiro v0.4.1 from the release tag at commit
`7e0fdca722a8ff8a976c5432095c6314f254df92`, tree
`98e726b07b22533930deb9c92a8f58c4520e92e1`. A release-mode build with
Nim 2.2.10 and checksums 0.2.2 reports
`koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)` and has SHA-256
`0e14433590e991626a85318fc3cdee0fa068b27507296203ab3d5c69ab5f2951`.

The previous [v0.4.0 baseline](koichiro-v0.4.0.md) predates the
reference-count checks for C++ `delete`, `delete[]` and user-defined
destructors. The new release reported the seven expected `COUNT_LEAK`
findings in its `t339_refcount_destroyed_holder.cpp` diagnostic fixture.
The mixed positive and negative fixture was analyzed without execution.
The full frontend gate covered 246 C++ translation units and 868
reported function-name entries with zero Red findings and zero unsafe
vouches.

## Results

The generated program and [handwritten C++](../../internal/cppfrontendtest/testdata/native_enum_aggregates/reference.cpp)
produced the same 14 lines at `-O0` and `-O2` on Linux x86-64 with
Clang 14. They compared native member layout, by-value struct calls,
partially initialized enum arrays, writes through checked indices and
active union member copies. The generated program passed UBSan,
ASan/UBSan and full Valgrind at both optimization levels, and the
frontend passed Valgrind while translating the fixture.

Standalone LSan passed for the generated program at both optimization
levels outside the sandbox. The positive control detected its intentional
32-byte leak. Test runs inside the sandbox skipped standalone LSan after
its runtime reported a ptrace restriction.

Type-checking controls reject integer and mismatched enum assignments,
out-of-bounds indices and reads of inactive union members. A mismatch
between the declared integer representation and the C++ header also
rejects during native checking. A
layout-only program with a transitive enum alignment dependency resolves
the C++ header and uses the hosted profile. The equivalent freestanding
request rejects before emission. The public compiler command matrix also
passed, including ten paths that reject Koichiro Red.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeEnum(Aggregate|AlignmentDependency)' -count=1 -v
```

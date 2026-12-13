# Scoped enum verification across headers

The [fixture project](../../internal/cppfrontendtest/testdata/automatic_enum_headers/pomeranian.json)
imports `Mode` from its defining header and from a separate facade header.
The imported names compose in a static assertion, native struct field and
by-value function calls. The dependency report retains both header paths.

The rejection cases distinguish a separate definition with the same name
and values from a common definition whose values change with a macro. The
binding tests also check function-only imports, reversed registration order
and an existing explicit catalog using the original enum descriptor.

## Checker and toolchain

The release baseline is Koichiro v0.4.1 commit
`7e0fdca722a8ff8a976c5432095c6314f254df92`. This development verification
uses Koichiro commit `6b78fae4854d84af411f10907f21733451cc9413`, tree
`fdf2f0820f4917f86db003752e2c95d90facd5f5`. That revision adds the experimental
`.koir.json` input format. Pomeranian invokes the C++ checker path.

The checker was built in release mode with Nim 2.2.10 and checksums 0.2.2.
It reports `koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)` and has
SHA-256 `ea23b199b00c298c9449e805bec430e5e346ebaa19956d89198f3d171bd3f113`.

The Linux x86-64 run used Go 1.26.10, Clang 14 and Valgrind 3.18.1.
Before native compilation, Koichiro passed its positive control and reported
zero Red findings across 246 frontend translation units and 872 reported
function-name entries for ownership, bounds and initialization. The generated
fixture passed the gate with six memory functions verified.

## Results

- At `-O0` and `-O2`, the generated program matched the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/automatic_enum_headers/reference.cpp).
  Both printed `42`, `42` and `5` on separate lines.
- ASan, UBSan, standalone LSan and Valgrind passed for the generated program at
  both optimization levels. LSan detected the 32-byte positive-control leak
  when run outside the sandbox. Valgrind reported zero errors and zero bytes
  in use at exit for the program and both frontend subprocesses.
- Fourteen frontend groups passed, including both rejection cases, existing
  enum imports, native aggregates, inline namespaces and `noexcept` discovery.
  Binding discovery, source compilation, native build, targeted KIR checks and
  the coverage-report tests passed. The public CLI matrix passed all ten
  Koichiro Red rejection cases.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeEnumHeaders' -count=1 -v
```

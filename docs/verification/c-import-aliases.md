# C import aliases

Verified on 2026-12-18 with Clang 14.0.0 on Linux x86-64. The official
Koichiro 0.4.4 binary used for all checks is from release commit
`c7d83e383290f446916c45ff8b383e33d7d84fb3`. Its SHA-256 is
`8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2`.
The development checkout at `6ad5259df5cbccf4a309ab687491b37d20b8b694`
includes revised coverage and loop handling. Pending changes to C lock
analysis and IR ownership reporting were reviewed separately. The checks
used the release binary.

The original frontend rejected `import c { Box as CBox }` during import
discovery. The repaired frontend resolves the C declaration under its
original spelling. The C alias and the built-in `Box<T>` resolve in
the same source file. The compiled program returned `42`, and the
generated adapter called the original C function named `type` through
its local alias. An unaliased reserved name and a reserved alias are
rejected before native compilation.

Koichiro reported zero findings and zero Red across 252 frontend
translation units. Its report counted 105 memory functions and 26
verified. The C fixture reported zero findings and verified all three
modeled memory functions.

The public CLI build used compiler SHA-256
`e20b1cb95a1471055b8cb1dd1b2daa74c0c601e15bca892f59e24576d29fcb17`
and frontend SHA-256
`034ea9230241378f8f3289cc189b7a69139788cecee6f165afeb7a0d51ad2216`.
The small alias reproducer and the C handle fixture both returned `42`.
Executables instrumented on both sides of the C call passed ASan and UBSan.
Valgrind reported zero errors and zero bytes in use at exit for both.
The bundle also passed the 18 public-command smoke runs for quickstart,
source modules and native strings at O0 and O2 with UBSan, ASan and
Valgrind.

The original sanitizer test passed a C object to Koichiro's source parser
and hit `PARSE_ERROR`. The test now passes the object to the linker after
the source check succeeds. Both C and C++ test objects use DWARF 4 so
Valgrind can read their debug information.

All five selected test groups passed, including the rejection and C implementation
checks and the ASan and Valgrind subtests.

The regression fixture is in
[the C import tests](../../internal/cppfrontendtest/c_imports_test.go).

```sh
KIR_KOICHIRO=/path/to/koichiro go test ./internal/cppfrontendtest -timeout 20m \
  -run '^(TestCPPFrontendCImports|TestCPPFrontendCImportRejections|TestCPPFrontendCImportVerifiesImplementation|TestCPPFrontendCImportContextualName|TestValidateCHeaders)$'
```

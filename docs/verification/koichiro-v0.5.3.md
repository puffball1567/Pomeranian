# Koichiro v0.5.3 verification

The [official release](https://github.com/puffball1567/koichiro/releases/tag/v0.5.3)
resolves to commit `4a1d815257520f7e965d432ebc7e1bf2aefe0e8a`.
The comparison used the previous verified Koichiro v0.5.2 revision
`e4a105bd9106d72494cb11da174cb71cbab6d902`. The development checkout
also had a newer CI change. Both the official executable and a clean build
from the release tag reported
`koichiro 0.5.3 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
The source build used Nim 2.2.10, checksums 0.2.2 and `-d:release`.

| Artifact | SHA-256 |
| --- | --- |
| Official Linux x86-64 archive | `dc90a36e5546c8c40e5e112209e88b795b817a65791b2c530a0fe29ca55b490e` |
| Official executable | `62a23cf23860a177a84557e5d3db03d5a9f16e84fb6ffbd9d9972ea776833aba` |
| Executable built from the tag | `1c3c4a714af9cab496cd99d478decbd61a8a7a7153253debecca55306b8d73ed` |

The installer verifies the archive and extracted executable before use.
Versioned compiler bootstraps require Koichiro 0.5.3. The bundle manifest
records the exact checker digest used for the build.

The new checker validates constructor arguments, output ownership,
ownership transfers and exception contracts. It resolves more calls in
templates and included code. Pomeranian continues to consume version 1
reports. The parser transfers finished statements and functions into their
vectors. The checker accepts that ownership flow and the parser avoids
copies of those objects.

## Results

The clean frontend build passed file-wide ownership, bounds and
initialization checks on 256 translation units. The report contained 110
modeled memory functions, 33 verified functions and zero Red findings.
The quickstart printed `42` with the bundle's checker selection.

Ten public-command Red cases stopped before compilation or execution.
The reference and review fixtures passed the handwritten C++ comparisons,
memory checks and expected rejections. Three C import fixtures matched
handwritten C under ASan, UBSan, LSan and Valgrind. The annotation inventory
matched both Koichiro executables, with 59 native directives and 52 directly
expressible in Pomeranian.

## Task arguments

The task launcher accepts copied values and private copies of synchronized
handles. It passes those copies to the asynchronous worker. The former
`@moves(value)` comment gave the launcher a generic ownership contract
that also applied to scalar instantiations. The emitted helper now describes
its by-value argument in an ordinary comment. The checker still verifies
the generated program, including the borrow contract on task joins.

## Branch-dependent vector insertion

Koichiro v0.5.3 reports `USE_AFTER_MOVE` at the return after a conditional
copy or move into the same vector. The moved-from object is a local element
source and is unused after insertion. The vector remains valid in both
branches. The checker reported the same finding with the two 0.5.3
executables above. Koichiro v0.5.2 accepted the example.

```cpp
// @koichiro file
#include <string>
#include <utility>
#include <vector>
struct Value { std::string text; };

std::vector<Value> collect(bool move) {
    std::vector<Value> values;
    Value item{"value"};
    if (move) {
        values.push_back(std::move(item));
    } else {
        values.push_back(item);
    }
    return values;
}
```

Save the example as `vector-repro.cpp` and run the checker without building it.

```sh
koichiro --format=json vector-repro.cpp -- -std=c++20
```

The 0.5.3 executables exited with status 1 and reported
`use of 'values[]' after move`. When both branches move the finished local
value, the diagnostic disappears. The two affected parser paths now use
that form.

## Published patch

A clean Linux installation from the Pomeranian v0.3.5 tag verified the
release source inventory and Koichiro archive, built all 252 frontend
translation units and selected Koichiro 0.5.3 in `pomec doctor`. The
quickstart printed `42`.

Additional contract suites found cases where the new checker rejects
generated code before native compilation. The affected constructs are
listed in the [release notes](https://github.com/puffball1567/Pomeranian/releases/tag/v0.3.5).
In the published bundle, the callback suite reports lock diagnostics for
`kir_owned_scalar` under file-wide lock checks. A separate development
callback control injects a function pointer with an incompatible C++
signature and fails before the target-set test.

## Reduced ownership and terminal examples

Save each example as a separate translation unit and run
`koichiro --format=json example.cpp -- -std=c++20`. Koichiro 0.5.2 accepted
all four examples. Koichiro 0.5.3 reported the findings below with Clang 14.
The rejected cases were exercised only through static checking.

### By-value owner release

The `std::unique_ptr` parameter owns the allocation and destroys it on exit.

```cpp
// @koichiro file
#include <memory>
// @moves(p)
int read(std::unique_ptr<int> p) noexcept {
  return p ? *p : 0;
}
```

Koichiro 0.5.3 reports `CONTRACT_NOT_HONORED` and `LEAK_ON_THROW`.

### Returning a by-value owner

Returning the named parameter transfers the `std::unique_ptr` to the caller.

```cpp
// @koichiro file
#include <memory>
// @moves(p)
std::unique_ptr<int> forward(std::unique_ptr<int> p) noexcept {
  return p;
}
```

Koichiro 0.5.3 reports `CONTRACT_NOT_HONORED`.

### Adopting a pointer into a vector

The temporary owner takes the pointer before insertion. If insertion throws, the temporary destroys the allocation.

```cpp
// @koichiro file
#include <memory>
#include <vector>
// @adopts(p)
void store(std::vector<std::unique_ptr<int>>& values, int* p) {
  values.push_back(std::unique_ptr<int>(p));
}
```

Koichiro 0.5.3 reports `CONTRACT_NOT_HONORED` and `LEAK_ON_THROW`.

### Terminal label inside a block

The forward jump stays in the same block and reaches `std::abort()`. Moving the label to function scope passes with 0.5.3.

```cpp
// @koichiro file
#include <cstdlib>
int f(bool stop) {
  if (stop) {
    goto terminal;
    // @goto_noreturn
    terminal:
    std::abort();
  }
  return 42;
}
```

Koichiro 0.5.3 reports `UNSTRUCTURED_GOTO`.

# Koichiro class reassignment in a loop

[Koichiro 0.4.4](koichiro-v0.4.4.md) accepts the reassignment example.
Removing the assignment still produces both diagnostics. The results below
document the behavior of earlier releases.

[Koichiro issue #42](https://github.com/puffball1567/koichiro/issues/42)
tracks the two diagnostics below. Both inputs also produced the same findings
with Koichiro 0.4.3 at `cde468df5460f4be1e9fcc75e49eac550a94c596`
(Linux x86-64, Nim 2.2.10 release build, Ubuntu clang 14.0.0,
SHA-256 `3a62bf5a650ec96984ddfc8cc34155ec6fda52d6746376f2363855f4b91e3eba`).
This check covered only the two standalone analysis inputs.

Koichiro 0.4.2 at `b814db5db5ae8b9f7014107db7d683c0637946d4` reports
`DOUBLE_MOVE` on line 14 and `USE_AFTER_MOVE` on line 17 of the following
standalone C++20 source. The example uses no Pomeranian headers or runtime.

```cpp
// @koichiro file
// @spatial file
// @initcheck file
#include <string>
#include <utility>
struct Item {
  std::string value;
  explicit Item(std::string s) : value(std::move(s)) {}
  Item(Item&&) noexcept = default;
  Item& operator=(Item&&) noexcept = default;
};
Item cycle(Item current, int n) {
  for (int i = 0; i < n; ++i) {
    Item old = std::move(current);
    current = Item(old.value + "x");
  }
  return current;
}
```

Save as `reset.cpp` and analyze without compiling or executing the input.

```sh
koichiro --format=json reset.cpp -- -std=c++20
sed '/current = Item(old.value/d' reset.cpp > no-reset.cpp
koichiro --format=json no-reset.cpp -- -std=c++20
```

The first example always returns a value that was either unchanged or
reassigned. Each iteration moves from a live object and reads the destination
`old`. The very next statement replaces `current` with a fresh object by
nonthrowing move assignment. If creating the string throws, control leaves
the function. The next iteration and the return cannot read the moved-from
object on that path.

| Input | 0.4.2 at `197d549d` | 0.4.2 at `b814db5d` | Expected under the checker’s move policy |
| --- | --- | --- | --- |
| With replacement | Exit 0 | Exit 1, both findings | Accept |
| Replacement deleted | Exit 0 | Exit 1, both findings | Reject |

Both runs reported file-wide ownership, bounds and initialisation checking
with three checked function-name entries and no unsafe vouches. The older
revision did not track arbitrary class values through `std::move`. Its clean
report for the second input illustrates the difference in coverage.

The same diagnostic pattern blocks the existing
[native control-flow fixture](../../internal/cppfrontendtest/native_controls_fixtures_test.go)
in both the executable and library checks. The new checker returned Red and
the public compiler emitted no C++ for that input. The build gate stays
mandatory. See the [binary identities and related tests](switch-dispatch.md#checker-and-toolchain).

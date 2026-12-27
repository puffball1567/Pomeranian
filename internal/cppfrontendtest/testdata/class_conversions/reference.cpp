// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

using Code = std::int32_t;
struct Reading {
    Code raw;
    explicit operator Code() const { return raw; }
    explicit operator double() const { return double(raw) / 2.0; }
    explicit operator bool() const { return raw != 0; }
};
struct Inverted {
    bool flag;
    explicit operator bool() const { return flag; }
    bool operator!() const { return flag; }
};
Reading observe() {
    std::cout << 99 << '\n';
    return Reading{1};
}
int main() {
    const Reading r{42};
    std::cout << static_cast<Code>(r) << '\n' << std::int32_t(r) << '\n'
              << (double(r) == 21.0) << '\n' << bool(r) << '\n'
              << (Reading{0} && observe()) << '\n' << (r || observe()) << '\n'
              << (!Inverted{true}) << '\n' << static_cast<Code>(observe()) << '\n';
    Code n = 3;
    while (Reading{n}) { --n; }
    std::cout << (r && !Reading{n} ? std::int64_t(static_cast<Code>(r)) : 0) << '\n';
}

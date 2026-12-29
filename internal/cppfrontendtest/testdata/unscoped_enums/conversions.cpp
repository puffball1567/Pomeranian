// @koichiro file
// @spatial file
// @initcheck file
#include "device.hpp"
#include <iostream>

using device::State;
using device::Port;
using device::Wide;

std::int64_t pick(std::int32_t) { return 1; }
std::int64_t pick(double) { return 2; }
std::int64_t base(std::uint16_t) { return 3; }
std::int64_t base(std::int32_t) { return 4; }
std::int64_t scaled(double n) { return static_cast<std::int64_t>(n * 2.0); }
std::int64_t flag(bool n) { return n ? 5 : 6; }

std::int8_t narrowed() { Port last = Port::Last; return last; }

int main() {
    State ready = State::Ready, failed = State::Failed, idle = State::Idle;
    Port last = Port::Last;
    Wide top = Wide::Top;
    std::cout << pick(ready) << '\n' << base(last) << '\n' << scaled(failed) << '\n'
              << flag(ready) * 10 + flag(idle) << '\n';
    const double d = last;
    const bool b = idle;
    const std::int8_t n = last;
    std::uint8_t w = 0;
    w = top;
    std::cout << static_cast<std::int64_t>(d) << '\n' << (b ? 1 : 0) << '\n'
              << std::int64_t{n} << '\n' << std::int64_t{w} << '\n'
              << std::int64_t{narrowed()} << '\n';
    const std::int8_t difference = failed - ready;
    std::cout << std::int64_t{difference} << '\n' << 0 << '\n';
}

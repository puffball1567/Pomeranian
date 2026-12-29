// @koichiro file
// @spatial file
// @initcheck file
#include "device.hpp"
#include "view.hpp"
#include <iostream>

using device::State;
using device::Port;
using device::Wide;

std::int32_t asInteger(State value) { return value; }

std::int64_t dispatch(view::Status value) {
    switch (+value) {
        case 128: return -1;
        case State::Failed: return 1;
        case 0: return 2;
        case view::Status::Ready: return 4;
        default: return 8;
    }
}

std::int64_t identity(State) { return 10; }
std::int64_t identity(std::int8_t) { return 11; }
std::int64_t base_rank(std::int8_t) { return 20; }
std::int64_t base_rank(std::int32_t) { return 21; }
std::int64_t promotion(std::int32_t) { return 30; }
std::int64_t promotion(std::int64_t) { return 31; }

int main() {
    const auto ready = device::readState();
    const view::Status copy = view::echo(ready);
    std::int32_t n = State::Failed;
    std::cout << n << '\n';
    n = copy;
    std::cout << n << '\n' << device::widen(State::Failed) << '\n'
              << asInteger(copy) << '\n' << static_cast<std::int32_t>(Port::Last)
              << '\n' << std::int32_t(State::Failed) << '\n';
    std::cout << identity(copy) << '\n' << base_rank(copy) << '\n' << promotion(copy) << '\n';
    auto bits = dispatch(State::Failed) + dispatch(State::Idle) + dispatch(copy);
    bits += dispatch(static_cast<State>(-1));
    if (copy) bits += 16;
    if (State::Idle) return 2;
    switch (+Port::Last) {
        case -1: return 3;
        case 65535: bits += 32; break;
    }
    switch (Wide::Top) {
        case Wide::Top: bits += 64; break;
    }
    switch (std::int32_t(-128)) {
        case State::Failed: bits += 128; break;
    }
    std::cout << bits << '\n';
}

// @koichiro file
// @spatial file
// @initcheck file
#include "device.hpp"
#include <iostream>

int main() {
    const auto ready = device::readState();
    const auto next = device::Port::Last + 1;
    std::cout << next << '\n' << device::State::Failed + ready << '\n'
              << -device::State::Failed << '\n' << ~ready << '\n'
              << (ready << std::uint64_t{4}) << '\n' << (15 >> device::State::Idle) << '\n'
              << (ready == 42) << '\n' << (0 > device::State::Failed) << '\n'
              << (ready && !device::State::Idle) << '\n'
              << device::Wide::Top + std::int32_t{1} << '\n'
              << ((ready | 1) & 254) << '\n';
}

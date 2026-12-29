// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

constexpr std::uint16_t max_byte = 255;
static std::int64_t from_byte(std::uint8_t value) {
    switch (+value) {
        case -1: return 99;
        case 256: return 98;
        case max_byte: return 2;
        case false: return 1;
        default: return 0;
    }
}

int main() {
    auto sum = from_byte(0) + from_byte(255);
    std::int8_t byte = -1;
    switch (+byte) {
        case 255: return 1;
        case std::int16_t(-1): sum += 4; break;
    }
    std::uint16_t word = 65535;
    switch (+word) {
        case -1: return 2;
        case std::uint32_t(65535): sum += 8; break;
    }
    std::int16_t delta = -32768;
    switch (delta) {
        case -32768: sum += 16; break;
    }
    bool enabled = true;
    const int promoted = enabled;
    switch (promoted) {
        case 1: sum += 32; break;
        case 2: return 3;
    }
    std::uint32_t n = UINT32_MAX;
    switch (n) {
        case std::uint64_t(4294967295): sum += 64; break;
    }
    switch (1) {
        case true: sum += 128; break;
    }
    std::cout << sum << '\n';
}

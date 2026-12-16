// @koichiro file
#include <cstdint>
#include <iostream>
#include <string>

static std::int64_t evaluate(std::int64_t input) {
    const auto x = static_cast<std::uint64_t>(input);
    const std::string header("A\0\xffZ", 4);
    std::uint32_t word = 0;
    for (unsigned char byte : header) word = (word << 8) | byte;

    std::uint64_t sum = x * 3 + word + static_cast<std::uint32_t>(x);
    for (unsigned bit = 0; bit < 64; bit += 8)
        sum += static_cast<std::uint8_t>(x >> bit);
    const auto digits = std::to_string(x);
    for (unsigned char byte : header + digits) sum += byte;
    for (unsigned char byte : "abc\xff" + digits) sum += byte;
    return static_cast<std::int64_t>(sum);
}

int main() {
    std::int64_t input;
    while (std::cin >> input) std::cout << evaluate(input) << '\n';
}

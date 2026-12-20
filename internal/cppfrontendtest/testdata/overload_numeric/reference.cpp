// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>
#include <string>

std::int64_t width(std::int64_t n) { return n + 100000; }
std::int64_t width(std::int32_t n) { return n + 1; }
std::int64_t exact(std::int32_t) { return 500; }
std::int64_t exact(std::uint8_t n) { return n; }
std::int64_t real_size(std::int32_t) { return 700; }
std::int64_t real_size(double n) { return n == 1.5 ? 9 : 0; }
std::int64_t combine(std::int32_t a, std::int32_t b) { return a + b; }
std::int64_t combine(std::int64_t, std::int32_t) { return 600; }
std::int64_t bonus(std::int64_t base, std::int32_t n) { return base + n; }
std::int64_t bonus(std::int64_t, double) { return 800; }
std::int64_t narrow(std::uint8_t n) { return n; }
std::int64_t narrow(std::string) { return 900; }

struct Score {
    std::int64_t value;
    explicit Score(std::int64_t n) : value(n) {}
    explicit Score(const std::string& text) : value(text.size()) {}
    std::int64_t add(std::int64_t n) const { return value + n; }
    std::int64_t add(const std::string& text) const { return value + text.size(); }
};

int main() {
    const std::int16_t small = -3;
    const std::uint16_t large = 65535;
    std::uint16_t wider = 258;
    if (width(small) != -2 || width(large) != 65536) return 1;
    if (width(true) != 2 || width(false) != 1) return 2;
    if (width(std::int64_t{7}) != 100007 || exact(std::uint8_t{6}) != 6) return 3;
    if (real_size(1.5f) != 9 || combine(std::int8_t{1}, small) != -2) return 4;
    if (narrow(wider) != 2) return 5;
    const Score score(true);
    if (score.add(true) != 2 || score.add(false) != 1) return 6;
    std::cout << bonus(10, std::uint8_t{32}) << '\n';
}

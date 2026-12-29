// @koichiro file
// @spatial file
// @initcheck file
#include <cmath>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

// Values pass through non-constant locals so that the reference uses the
// same implicit conversions without literal-conversion diagnostics.
std::int64_t promoted(std::int32_t n) { return std::int64_t{n} * 10; }
std::int64_t narrowed(std::int8_t n) { return n; }
std::int64_t truncated(std::int32_t n) { return n; }
double widened(double n) { return n * 2.0; }
std::int64_t truth(bool flag) { return flag ? 1 : 0; }

std::int64_t rank(std::int32_t) { return 1; }
std::int64_t rank(std::int64_t) { return 2; }
std::int64_t real(double) { return 3; }
std::int64_t real(std::int64_t) { return 4; }
std::int64_t choose(std::int32_t) { return 5; }
std::int64_t choose(std::string) { return 6; }

std::uint8_t narrowResult() { std::int64_t v = 258; return v; }
std::int16_t truncResult() { double v = -7.9; return v; }
bool boolResult() { double v = 0.25; return v; }

struct Cell { std::int16_t value; double scale; };

struct Gauge {
    std::int64_t level = 0;
    void set_value(std::int64_t v) { level = level * 10 + v; }
};

int main() {
    std::int16_t small = -3;
    std::uint8_t u8 = 255;
    std::int64_t i64_384 = 384;
    std::uint32_t u32_max = 4294967295u;
    double neg = -2.75;
    float f95 = 9.5f;
    std::int32_t i21 = 21;
    std::int64_t two = 2;
    double negzero = -0.0, half = 0.5, quarter = 1.25;
    std::int16_t one16 = 1;
    std::int64_t one64 = 1;
    float f15 = 1.5f;
    std::cout << promoted(small) << '\n' << promoted(u8) << '\n' << promoted(true) << '\n'
              << narrowed(i64_384) << '\n' << narrowed(u32_max) << '\n'
              << truncated(neg) << '\n' << truncated(f95) << '\n'
              << static_cast<std::int64_t>(widened(i21)) << '\n'
              << truth(two) + truth(negzero) * 10 + truth(half) * 100 << '\n'
              << rank(one16) * 10 + rank(one64) << '\n'
              << real(f15) * 10 + real(one64) << '\n'
              << choose(quarter) << '\n';
    std::int64_t (*viaPointer)(std::int32_t) = promoted;
    std::int64_t wrapped = 4294967297;
    std::cout << viaPointer(true) + viaPointer(wrapped) << '\n';
    std::int64_t (*viaNarrowPointer)(std::int8_t) = narrowed;
    std::int32_t aboveInt8 = 128;
    std::cout << viaNarrowPointer(aboveInt8) << '\n';

    std::int64_t big = 4294967298;
    std::int32_t minus = -1;
    double cv = -100.9;
    std::uint64_t odd = 9007199254740993u;
    std::int8_t m8 = -1;
    std::uint64_t umax = UINT64_MAX;
    const std::int32_t a = big;
    const std::uint16_t b = minus;
    const std::int8_t c = cv;
    const double d = odd;
    const bool e = m8;
    const float f = 0.1;
    std::int32_t g = 0;
    g = umax;
    std::cout << a << '\n' << b << '\n' << std::int64_t{c} << '\n'
              << (d == 9007199254740992.0 ? 1 : 0) << '\n' << (e ? 1 : 0) << '\n'
              << (f == float(0.1) ? 1 : 0) << '\n' << g << '\n'
              << std::int64_t{narrowResult()} << '\n' << truncResult() << '\n'
              << (boolResult() ? 1 : 0) << '\n';
    const std::int64_t fromArrow = []() -> std::uint8_t { return 200; }();
    std::cout << fromArrow << '\n';
    const std::int8_t narrowByte = 1;
    const std::int16_t widened16 = narrowByte;
    std::int8_t hundred = 100;
    std::int16_t high = 32700;
    const std::int16_t mixed = hundred + high;
    std::cout << widened16 << '\n' << mixed << '\n';

    Cell cell{1, 1.0};
    std::int64_t wide = 65537;
    std::int32_t three = 3;
    cell.value = wide;
    cell.scale = three;
    std::uint8_t values[2] = {0, 0};
    double sum = -1.5 + 2.0;
    std::int32_t big9 = 511;
    values[1] = sum;
    values[0] = big9;
    std::int8_t minus5 = -5;
    float twoHalf = 2.5f;
    std::int32_t minusOne = -1;
    bool yes = true;
    std::uint32_t u32max = 4294967295u;
    std::uint8_t oneByte = 1;
    const Cell listed{minus5, twoHalf};
    const std::int64_t xs[2] = {minusOne, yes};
    const std::vector<std::int64_t> ys{u32max, oneByte};
    std::cout << listed.value + static_cast<std::int64_t>(listed.scale * 2.0) << '\n'
              << xs[0] + xs[1] << '\n' << ys[0] + ys[1] << '\n';
    std::cout << cell.value << '\n' << static_cast<std::int64_t>(cell.scale) << '\n'
              << std::int64_t{values[0]} << '\n' << std::int64_t{values[1]} << '\n';

    Gauge gauge;
    std::int8_t minus3 = -3;
    double almost3 = 2.9;
    gauge.set_value(minus3);
    gauge.set_value(almost3);
    gauge.set_value(true);
    std::cout << gauge.level << '\n';

    std::int32_t i49 = 49;
    int seven = 7;
    std::uint8_t ten = 10;
    bool no = false;
    std::cout << static_cast<std::int64_t>(std::sqrt(i49)) << '\n'
              << static_cast<std::int64_t>(std::floor(seven)) << '\n'
              << static_cast<std::int64_t>(std::exp2(ten)) << '\n'
              << static_cast<std::int64_t>(std::cos(no)) << '\n'
              << 0 << '\n';
}

// @koichiro file
// @spatial file
// @initcheck file
// Integer operations whose behavior C++20 leaves undefined, in constant and
// parameter forms. Used to record which of them Koichiro reports.
#include <climits>
#include <cstdint>

std::int32_t add_parameters(std::int32_t a, std::int32_t b) { return a + b; }
std::int32_t add_constants() { std::int32_t a = INT32_MAX; std::int32_t b = 1; return a + b; }
std::int64_t multiply_constants() { std::int64_t a = INT64_MAX; return a * 2; }
std::int32_t negate_minimum() { std::int32_t a = INT32_MIN; return -a; }
std::int32_t divide_minimum() { std::int32_t a = INT32_MIN; std::int32_t b = -1; return a / b; }
std::int32_t divide_parameters(std::int32_t a, std::int32_t b) { return a / b; }
std::int32_t remainder_minimum() { std::int32_t a = INT32_MIN; std::int32_t b = -1; return a % b; }
std::int32_t shift_oversized() { std::int32_t a = 1; std::int32_t c = 40; return a << c; }
std::int32_t shift_negative() { std::int32_t a = 1; std::int32_t c = -1; return a << c; }
std::int32_t shift_parameters(std::int32_t a, std::int32_t c) { return a >> c; }

int main() {
  return add_constants() + static_cast<int>(multiply_constants()) + negate_minimum() + divide_minimum() +
         remainder_minimum() + shift_oversized() + shift_negative();
}

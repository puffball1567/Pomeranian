// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

const double MODULE_HALF = 1 / 2;
const float MODULE_SINGLE = 7 / 2;

std::int64_t scaled(double x) { return static_cast<std::int64_t>(x * 4.0); }
double fraction() { return 3 / 4; }

int main() {
  const double half = 1 / 2;
  const double negative = -7 / 2;
  const double nested = (1 + 2) / 2;
  const double remainder = 7 % 4;
  const float single = 9 / 4;
  const double unaryLiteral = -1;
  const double mixedLeft = 1 / 2.0;
  double quarter = 3;
  const double mixedRight = quarter / 2;
  std::cout << scaled(MODULE_HALF) << '\n' << scaled(MODULE_SINGLE) << '\n'
            << scaled(half) << '\n' << scaled(negative) << '\n'
            << scaled(nested) << '\n' << scaled(remainder) << '\n'
            << scaled(single) << '\n' << scaled(unaryLiteral) << '\n'
            << scaled(mixedLeft) << '\n' << scaled(mixedRight) << '\n'
            << scaled(fraction()) << '\n' << scaled(5 / 2) << '\n' << 0 << '\n';
}

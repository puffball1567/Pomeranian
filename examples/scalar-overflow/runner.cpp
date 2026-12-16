// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>

int main() {
  uint64_t x = 0, y = 0;
  while (std::cin >> x >> y) {
    std::cout << addByte(x, y) << ' ' << subtractHalf(x, y) << ' '
              << multiplyWord(x, y) << ' ' << allocationSize(x, y) << ' '
              << addLimit(x, y) << ' ' << subtractLimit(x, y) << ' '
              << multiplyLimit(x, y) << ' ' << signedAddLimit(x, y) << ' '
              << signedSubtractLimit(x, y) << ' ' << signedMultiplyLimit(x, y) << '\n';
  }
}

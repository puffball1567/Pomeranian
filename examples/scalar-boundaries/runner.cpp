// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>

int main() {
  uint64_t x = 0, y = 0;
  while (std::cin >> x >> y) {
    std::cout << clampByte(x, y) << ' ' << checkedSigned(x, y) << ' '
              << magnitude(x, y) << ' ' << nextPower(x, y) << ' '
              << roundedCapacity(x, y) << ' ' << alignedSize(x, y) << ' '
              << signedMiddle(x, y) << ' ' << safeQuotient(x, y) << ' '
              << mixedLess(x, y) << '\n';
  }
}

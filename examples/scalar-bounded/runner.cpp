// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>

int main() {
  uint64_t x = 0, y = 0;
  while (std::cin >> x >> y) {
    std::cout << packByte(x, y) << ' ' << signedShift(x, y) << ' '
              << windowBits(x, y) << ' ' << signedBuckets(x, y) << ' '
              << oddQuotient(x, y) << ' ' << oddRemainder(x, y) << '\n';
  }
}

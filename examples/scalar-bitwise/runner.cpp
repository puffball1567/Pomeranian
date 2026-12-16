// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>

int main() {
  uint64_t x = 0, y = 0;
  while (std::cin >> x >> y) {
    std::cout << invertByte(x, y) << ' ' << signedMask(x, y) << ' '
              << mergeFlags(x, y) << '\n';
  }
}

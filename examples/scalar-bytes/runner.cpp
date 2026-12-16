// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>

int main() {
  uint64_t x = 0, y = 0;
  while (std::cin >> x >> y) {
    std::cout << networkTag(x, y) << ' ' << signedField(x, y) << ' '
              << swappedWord(x, y) << ' ' << swappedWide(x, y) << ' '
              << replaceTag(x, y) << ' ' << adjustByte(x, y) << ' '
              << byteAt(x, y) << ' ' << copyBytes(x, y) << ' '
              << twoWords(x, y) << ' ' << firstByte(x, y) << '\n';
  }
}

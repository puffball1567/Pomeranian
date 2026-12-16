// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>

int main() {
  uint64_t x = 0, y = 0;
  while (std::cin >> x >> y) {
    std::cout << addBox(x, y) << ' ' << updateCounter(x, y) << ' '
              << copySibling(x, y) << ' ' << countSamples(x, y) << ' '
              << readSample(x, y) << ' ' << readSigned(x, y) << ' '
              << readField(x, y) << ' ' << readBoxed(x, y) << ' '
              << writeBoxed(x, y) << ' ' << writeField(x, y) << ' '
              << sampleOr(x, y) << ' ' << relativeSample(x, y) << ' '
              << relativeBoxed(x, y) << '\n';
  }
}

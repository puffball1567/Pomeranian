// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>

int main() {
  uint64_t x = 0, y = 0;
  while (std::cin >> x >> y) {
    std::cout << swapStorage(x, y) << ' ' << swapEmpty(x, y) << ' '
              << transferOne(x, y) << ' ' << transferBatch(x, y) << ' '
              << transferEvery(x, y) << ' ' << exchangeItem(x, y) << ' '
              << fillTail(x, y) << ' ' << copyOverlap(x, y) << ' '
              << rotateReverse(x, y) << ' ' << eraseSlice(x, y) << '\n';
  }
}

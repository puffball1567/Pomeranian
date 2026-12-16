// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>

int main() {
  uint64_t x = 0, y = 0;
  while (std::cin >> x >> y) {
    std::cout << releasePair(x, y) << ' ' << releaseEarly(x, y) << ' '
              << releasePartial(x, y) << ' ' << loopBorrow(x, y) << ' '
              << loopLocal(x, y) << ' ' << loopNested(x, y) << ' '
              << loopPost(x, y) << '\n';
  }
}

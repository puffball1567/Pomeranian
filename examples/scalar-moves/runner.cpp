// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>

int main() {
  uint64_t x = 0, y = 0;
  while (std::cin >> x >> y) {
    std::cout << moveBox(x, y) << ' ' << assignBox(x, y) << ' '
              << replaceField(x, y) << ' ' << movePage(x, y) << ' '
              << moveList(x, y) << ' ' << replaceItem(x, y) << ' '
              << growList(x, y) << ' ' << insertItem(x, y) << ' '
              << reorderList(x, y) << ' ' << drainList(x, y) << '\n';
  }
}

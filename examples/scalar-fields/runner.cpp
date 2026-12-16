// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>

int main() {
  uint64_t x = 0, y = 0;
  while (std::cin >> x >> y) {
    std::cout << replaceField(x, y) << ' ' << nestedHeader(x, y) << ' '
              << replaceHeader(x, y) << ' ' << fieldArray(x, y) << ' '
              << rowField(x, y) << ' ' << replaceRow(x, y) << ' '
              << copyRow(x, y) << ' ' << copyPayload(x, y) << ' '
              << patchCell(x, y) << ' ' << checkedField(x, y) << '\n';
  }
}

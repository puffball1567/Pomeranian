// @koichiro file
// @spatial file
// @initcheck file
#include "sample.h"
#include <stdio.h>

int main(void) {
    if (sample_add(-7, 49) != 42 || sample_add(INT32_MIN, 0) != INT32_MIN)
        return 1;
    if (sample_invert(0) != 1 || sample_invert(1) != 0 || sample_invert(255) != 0)
        return 2;
    if (sample_half(-3.5) != -1.75)
        return 3;
    puts("C ABI OK");
    return 0;
}

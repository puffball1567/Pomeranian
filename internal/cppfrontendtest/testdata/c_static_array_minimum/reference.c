// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stdio.h>

int main(void) {
    const int32_t values[4] = {5, 2, 3, 7};
    const int32_t decayed[1] = {2};
    int32_t valid[5] = {0};
    if (minimum_write(5, valid, 28) != 5 || minimum_calls() != 1) return 1;
    printf("%d\n", minimum_read(values) + ordinary_decayed(decayed) + valid[3]);
    return 0;
}

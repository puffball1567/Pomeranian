// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stdio.h>

int main(void) {
    const Row rows[2] = {{2, -3, 1}, {7, 11, 4}};
    const int32_t values[3] = {23, 0, 0};
    printf("%d\n", explicit_rows(rows) + adjusted_rows(rows) +
        typedef_rows(2, rows) + ordinary_values(values));
    return 0;
}

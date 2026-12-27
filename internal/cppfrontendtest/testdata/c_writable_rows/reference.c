// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stdio.h>

int main(void) {
    int32_t rows[2][3] = {{2, -3, 1}, {7, 11, 4}};
    if (edit_rows(2, rows, 6) != 0 || rows[0][1] != 6 || rows[1][2] != -3)
        return 1;
    if (edit_rows(2, rows, 9) != -7 || rows[0][1] != 9 || rows[1][2] != 6)
        return 2;
    if (rows[0][0] != 2 || rows[0][2] != 1 || rows[1][0] != 7 || rows[1][1] != 11)
        return 3;
    puts("42");
    return 0;
}

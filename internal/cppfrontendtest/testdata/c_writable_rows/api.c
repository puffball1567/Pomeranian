// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"

int32_t edit_rows(uint8_t count, int32_t rows[static 2][3], int32_t value) {
    if (count != 2) return -99;
    rows[1][2] = rows[0][1];
    rows[0][1] = value;
    return value == 6 ? 0 : -7;
}

int32_t inspect_rows(uint8_t count, const int32_t (*rows)[3]) {
    if (count != 2) return -99;
    return rows[0][1];
}

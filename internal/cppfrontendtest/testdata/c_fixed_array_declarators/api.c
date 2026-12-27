// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"

int32_t explicit_rows(const int32_t (*rows)[3]) {
    return rows[1][0] + rows[0][1];
}

int32_t adjusted_rows(const int32_t rows[static 2][3]) {
    return rows[0][2] + rows[1][2];
}

int32_t typedef_rows(uint8_t count, const Row *rows) {
    if (count != 2) return -99;
    return rows[1][1] + rows[0][1] + count;
}

int32_t ordinary_values(const int32_t values[3]) {
    return values[0];
}

// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"

static uint32_t calls;

int32_t minimum_read(const int32_t values[static 4]) {
    return values[0] + values[3];
}

int32_t minimum_write(uint32_t count, int32_t values[static 4], int32_t fill) {
    ++calls;
    if (count < 4) return -7;
    values[0] = fill;
    values[1] = fill;
    values[2] = fill;
    values[3] = fill;
    return (int32_t)count;
}

uint32_t minimum_calls(void) { return calls; }

int32_t ordinary_decayed(const int32_t values[4]) { return values[0]; }

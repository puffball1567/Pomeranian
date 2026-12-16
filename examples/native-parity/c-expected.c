// @koichiro file
// @spatial file
// @initcheck file
#include "kernels.h"

/* Independent results for the two C imports, without linking the imported code. */
uint32_t mix32(uint32_t x, uint32_t y) {
    return x + y + y + y;
}

uint64_t mix64(uint64_t x, uint64_t y) {
    return ((x << 8) + x + y) ^ (x >> 33);
}

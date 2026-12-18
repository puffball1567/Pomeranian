// @koichiro file
// @spatial file
// @initcheck file
#include "scalars.h"
#include <float.h>
#include <stdio.h>

int main(void) {
    complete();
    if (pass_i8(INT8_MIN) != INT8_MIN || pass_i8(INT8_MAX) != INT8_MAX)
        return 1;
    if (pass_u8(UINT8_MAX) != UINT8_MAX || pass_u8(0) != 0)
        return 2;
    if (pass_i16(INT16_MIN) != INT16_MIN || pass_i16(INT16_MAX) != INT16_MAX)
        return 3;
    if (pass_u16(UINT16_MAX) != UINT16_MAX || pass_u16(0) != 0)
        return 4;
    if (pass_i32(INT32_MIN) != INT32_MIN || pass_i32(INT32_MAX) != INT32_MAX)
        return 5;
    if (pass_u32(UINT32_MAX) != UINT32_MAX || pass_u32(0) != 0)
        return 6;
    if (pass_i64(INT64_MIN) != INT64_MIN || pass_i64(INT64_MAX) != INT64_MAX)
        return 7;
    if (pass_u64(UINT64_MAX) != UINT64_MAX || pass_u64(0) != 0)
        return 8;
    if (pass_float(-FLT_MAX) != -FLT_MAX || pass_float(FLT_MIN) != FLT_MIN)
        return 9;
    if (pass_double(-DBL_MAX) != -DBL_MAX || pass_double(DBL_MIN) != DBL_MIN)
        return 10;
    if (pass_bool(0) != 0 || pass_bool(1) != 1 || pass_bool(128) != 1)
        return 11;
    puts("scalars OK");
    return 0;
}

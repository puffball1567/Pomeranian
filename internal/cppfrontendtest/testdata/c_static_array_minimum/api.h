#ifndef POME_TEST_STATIC_ARRAY_H
#define POME_TEST_STATIC_ARRAY_H
#include <stdint.h>

#ifdef __cplusplus
#define POME_FIXED_MIN
#define POME_RUNTIME_MIN(n)
#else
#define POME_FIXED_MIN static (2U + 2U)
#define POME_RUNTIME_MIN(n) static n
#endif

/* @borrows(values) */
int32_t minimum_read(const int32_t values[POME_FIXED_MIN]);
int32_t minimum_read(const int32_t *values);

/* @borrows(values) */
/* @counted_by(values: count) */
int32_t minimum_write(uint32_t count, int32_t values[POME_FIXED_MIN], int32_t fill);
uint32_t minimum_calls(void);

/* @borrows(values) */
int32_t ordinary_decayed(const int32_t values[4]);

/* @borrows(values) */
int32_t runtime_minimum(uint32_t count, const int32_t values[POME_RUNTIME_MIN(count)]);

#undef POME_FIXED_MIN
#undef POME_RUNTIME_MIN
#endif

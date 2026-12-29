#ifndef POME_TEST_FIXED_ROWS_H
#define POME_TEST_FIXED_ROWS_H
#include <stdint.h>

typedef int32_t Row[3];

/* @borrows(rows) */
int32_t explicit_rows(const int32_t (*rows)[3]);

/* @borrows(rows) */
#ifdef __cplusplus
int32_t adjusted_rows(const int32_t rows[][3]);
#else
int32_t adjusted_rows(const int32_t rows[static 2][3]);
#endif

/* @borrows(rows) */
int32_t typedef_rows(uint8_t count, const Row *rows);

/* @borrows(values) */
int32_t ordinary_values(const int32_t values[3]);

/* @borrows(rows) */
int32_t mutable_rows(int32_t (*rows)[3]);

#endif

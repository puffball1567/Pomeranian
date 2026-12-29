#ifndef POME_TEST_WRITABLE_ROWS_H
#define POME_TEST_WRITABLE_ROWS_H
#include <stdint.h>

/* @borrows(rows) */
#ifdef __cplusplus
int32_t edit_rows(uint8_t count, int32_t rows[][3], int32_t value);
#else
int32_t edit_rows(uint8_t count, int32_t rows[static 2][3], int32_t value);
#endif

/* @borrows(rows) */
int32_t inspect_rows(uint8_t count, const int32_t (*rows)[3]);

#endif

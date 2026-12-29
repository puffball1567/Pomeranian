#ifndef POME_TEST_C_DIRECT_H
#define POME_TEST_C_DIRECT_H
#include <stdint.h>

typedef struct Slot Slot;
typedef int32_t (*Scale)(int32_t);

/* @allocator fixture::slot { alloc: slot_create, free: slot_close } */

/* @owns(ret) */
/* @nullable */
Slot *slot_create(int32_t value);
/* Writes a new slot for value >= 0. Value 0 also reports status 1. */
/* @owns(*out) */
int32_t slot_open(int32_t value, Slot **out);
/* @frees(slot) */
void slot_close(Slot *slot);
/* @borrows(slot) */
int32_t slot_value(const Slot *slot);
int32_t slot_live(void);
/* Number of slot_open calls that reached C. */
int32_t slot_open_calls(void);

/* Each address returns a stable index in a table of up to eight addresses. */
/* @borrows(rows) */
int32_t row_identity(const int32_t (*rows)[3]);
/* @borrows(rows) */
int32_t copied_identity(const int32_t (*rows)[3]);
/* @borrows(rows) */
int32_t edit_rows(uint8_t count, int32_t (*rows)[3], int32_t value);
/* @borrows(rows) */
int32_t copied_edit_rows(uint8_t count, int32_t (*rows)[3], int32_t value);

/* Returns -1 for null and otherwise the index of the address. */
/* @borrows(values) */
int32_t optional_identity(uint8_t count, const uint8_t *values);
/* Returns -1 for null and otherwise the sum of two values. */
/* @borrows(values) */
int32_t optional_record_sum(const uint8_t *values);

/* Retains scale until it is replaced. */
int32_t scale_register(Scale scale);
/* Calls the retained scale after registration has returned. */
int32_t scale_fire(int32_t value);

#endif

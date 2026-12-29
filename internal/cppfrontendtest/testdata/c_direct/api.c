// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stdlib.h>

struct Slot { int32_t value; };
static int32_t live;
static int32_t opens;
static uintptr_t addresses[8];
static int32_t address_count;
static Scale retained;

Slot *slot_create(int32_t value) {
    if (value < 0) return NULL;
    /* @mem fixture::slot_memory { alloc: malloc, free: free, owner: slot } */
    Slot *slot = malloc(sizeof *slot);
    if (!slot) return NULL;
    slot->value = value;
    ++live;
    return slot;
}

int32_t slot_open(int32_t value, Slot **out) {
    ++opens;
    *out = slot_create(value);
    if (!*out) return -2;
    return value == 0 ? 1 : 0;
}

void slot_close(Slot *slot) {
    --live;
    free(slot);
}

int32_t slot_value(const Slot *slot) { return slot->value; }
int32_t slot_live(void) { return live; }
int32_t slot_open_calls(void) { return opens; }

/* Returns the stable index of an address in a table of up to eight entries.
   A macro keeps the lookup inside each verified entry point. */
#define RETURN_ADDRESS_INDEX(address)                                  \
    do {                                                               \
        const uintptr_t value = (address);                             \
        for (int32_t i = 0; i < 8; ++i) {                              \
            if (i < address_count && addresses[i] == value) return i;  \
        }                                                              \
        for (int32_t i = 0; i < 8; ++i) {                              \
            if (i == address_count) {                                  \
                addresses[i] = value;                                  \
                ++address_count;                                       \
                return i;                                              \
            }                                                          \
        }                                                              \
        return -9;                                                     \
    } while (0)

int32_t row_identity(const int32_t (*rows)[3]) {
    if (rows[1][2] == INT32_MIN) return -8;
    RETURN_ADDRESS_INDEX((uintptr_t)rows);
}

int32_t copied_identity(const int32_t (*rows)[3]) {
    if (rows[1][2] == INT32_MIN) return -8;
    RETURN_ADDRESS_INDEX((uintptr_t)rows);
}

int32_t edit_rows(uint8_t count, int32_t (*rows)[3], int32_t value) {
    if (count != 2) return -99;
    rows[1][2] = rows[0][1];
    rows[0][1] = value;
    RETURN_ADDRESS_INDEX((uintptr_t)rows);
}

int32_t copied_edit_rows(uint8_t count, int32_t (*rows)[3], int32_t value) {
    if (count != 2) return -99;
    rows[1][2] = rows[0][1];
    rows[0][1] = value;
    RETURN_ADDRESS_INDEX((uintptr_t)rows);
}

int32_t optional_identity(uint8_t count, const uint8_t *values) {
    if (!values) return count == 0 ? -1 : -99;
    if (count < 2) return -98;
    if (values[0] + values[1] == 0) return -97;
    RETURN_ADDRESS_INDEX((uintptr_t)values);
}

int32_t optional_record_sum(const uint8_t *values) {
    if (!values) return -1;
    return values[0] + values[1];
}

int32_t scale_register(Scale scale) {
    if (!scale) return -1;
    retained = scale;
    return 0;
}

int32_t scale_fire(int32_t value) {
    if (!retained) return -1;
    return retained(value);
}

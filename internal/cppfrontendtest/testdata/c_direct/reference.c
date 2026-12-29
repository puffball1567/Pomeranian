// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stdio.h>

static int32_t triple(int32_t value) { return value * 3; }

static int32_t handles(void) {
    Slot *failed = NULL;
    /* @mem fixture::failed_slot { free: slot_close, owner: failed } */
    const int32_t failure = slot_open(-1, &failed);
    if (failed) {
        slot_close(failed);
        return -1;
    }
    if (failure != -2) return -1;
    Slot *warned = NULL;
    /* @mem fixture::warned_slot { free: slot_close, owner: warned } */
    const int32_t warning = slot_open(0, &warned);
    if (!warned) return -2;
    const int32_t zero = slot_value(warned);
    slot_close(warned);
    if (warning != 1) return -2;
    Slot *opened = NULL;
    /* @mem fixture::opened_slot { free: slot_close, owner: opened } */
    if (slot_open(40, &opened) != 0 || slot_live() != 1) {
        if (opened) slot_close(opened);
        return -3;
    }
    Slot *made = slot_create(2);
    if (!made || slot_live() != 2) {
        slot_close(opened);
        if (made) slot_close(made);
        return -4;
    }
    const int32_t total = slot_value(opened) + slot_value(made) + zero;
    slot_close(opened);
    slot_close(made);
    if (slot_live() != 0 || slot_open_calls() != 3) return -5;
    return total;
}

static int32_t scoped_value(void) {
    Slot *s = slot_create(5);
    Slot *replacement = slot_create(6);
    if (s) slot_close(s);
    s = replacement;
    if (!s) return -1;
    const int32_t value = slot_value(s);
    slot_close(s);
    return value;
}

static int32_t owned(void) {
    if (scoped_value() != 6 || slot_live() != 0) return -41;
    return 0;
}

static int32_t rows(void) {
    const int32_t a[2][3] = {{1, 2, 3}, {4, 5, 6}};
    const int32_t b[2][3] = {{7, 8, 9}, {10, 11, 12}};
    const int32_t ia = row_identity(a);
    const int32_t ib = row_identity(b);
    if (ia < 0 || ib < 0 || ia == ib || row_identity(a) != ia) return -11;
    /* The copy adapter passes a separate temporary with the same contents. */
    int32_t temporary[2][3] = {{1, 2, 3}, {4, 5, 6}};
    const int32_t copy = copied_identity((const int32_t (*)[3])temporary);
    if (copy < 0 || copy == ia || copy == ib) return -12;
    int32_t m[2][3] = {{2, -3, 1}, {7, 11, 4}};
    const int32_t im = edit_rows(2, m, 6);
    if (im < 0 || im == ia || im == ib || m[0][1] != 6 || m[1][2] != -3) return -13;
    if (row_identity((const int32_t (*)[3])m) != im) return -14;
    int32_t staged[2][3] = {{m[0][0], m[0][1], m[0][2]}, {m[1][0], m[1][1], m[1][2]}};
    const int32_t copied = copied_edit_rows(2, staged, 9);
    m[0][0] = staged[0][0]; m[0][1] = staged[0][1]; m[0][2] = staged[0][2];
    m[1][0] = staged[1][0]; m[1][1] = staged[1][1]; m[1][2] = staged[1][2];
    if (copied < 0 || copied == im || m[0][1] != 9 || m[1][2] != 6) return -15;
    return 0;
}

static int32_t nullable(void) {
    const uint8_t bytes[3] = {1, 2, 3};
    const uint8_t other[2] = {4, 5};
    if (optional_identity(0, NULL) != -1) return -21;
    const int32_t first = optional_identity(3, bytes);
    const int32_t second = optional_identity(2, other);
    if (first < 0 || second < 0 || first == second || optional_identity(3, bytes) != first) return -22;
    const uint8_t pair[2] = {20, 22};
    if (optional_record_sum(NULL) != -1) return -23;
    if (optional_record_sum(pair) != 42) return -24;
    return 0;
}

static int32_t callbacks(void) {
    if (scale_register(triple) != 0) return -31;
    if (scale_fire(14) != 42 || scale_fire(-2) != -6) return -32;
    return 0;
}

int main(void) {
    int32_t status = rows();
    if (status == 0) status = nullable();
    if (status == 0) status = callbacks();
    if (status == 0) status = owned();
    if (status == 0) status = handles();
    printf("%d\n", status);
    return 0;
}

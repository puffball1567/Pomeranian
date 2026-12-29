// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stddef.h>
#include <stdio.h>

static int32_t twice(int32_t value) { return value * 2; }

static int32_t plus_one(int32_t value, void *context) {
    (void)context;
    return value + 1;
}

int main(void) {
    const uint8_t left[] = {1, 2};
    const uint16_t right[] = {3, 4};
    if (sum_buffers(2, left, 10, right, 2) != 20) return 1;
    if (sum_buffers(0, NULL, 0, right, 2) != 7) return 2;
    if (pair_sum(right) != 7) return 3;
    if (apply_transform(21, twice) != 42) return 4;
    if (optional_pair_sum(right) != 7 || optional_pair_sum(NULL) != 9) return 5;
    if (optional_counted_pair(2, right) != 7 || optional_counted_pair(0, NULL) != 11) return 6;
    const uint8_t rows[] = {3, 4, 5, 6, 7, 8};
    const Region packed = {1, 3}, padded = {1, 2};
    if (visit_rows(0, rows, packed, sizeof rows) != 9) return 7;
    if (visit_rows(4, rows, padded, sizeof rows) != 9) return 7;
    if (visit_rows(5, rows, padded, sizeof rows) != -7) return 7;
    if (visit_rows(1, rows, padded, sizeof rows) != -7) return 7;
    if (visit_rows(-1, rows, padded, sizeof rows) != -7) return 7;
    if (visit_rows(0, NULL, padded, 0) != -7) return 7;
    if (visit_rows(0, rows, (Region){UINT64_MAX, 2}, sizeof rows) != -7) return 7;
    if (visit_rows(4, rows, (Region){1, UINT64_MAX}, sizeof rows) != -7) return 7;
    if (visit_rows(4, rows, (Region){1, 0}, sizeof rows) != -7) return 7;
    if (word_bytes(right, sizeof right) != sizeof right) return 8;
    uint8_t dst[] = {1, 2, 3};
    uint16_t words[] = {3, 4};
    if (fill_bytes(sizeof dst, dst, 9) != 3 || dst[0] != 9 || dst[1] != 9 || dst[2] != 9) return 9;
    if (fill_bytes(0, NULL, 9) != 0 || fill_calls() != 2) return 10;
    if (update_words(words, sizeof words) != 4 || words[0] != 4 || words[1] != 6) return 11;
    uint8_t pixels[] = {0, 0, 8, 0, 0};
    if (fill_rows(pixels, sizeof pixels, 2, 2, 3) != 2 || fill_calls() != 3) return 12;
    if (pixels[0] != 1 || pixels[1] != 1 || pixels[2] != 8 || pixels[3] != 2 || pixels[4] != 2) return 13;
    return printf("%d\n", (int)apply_context(NULL, 41, plus_one)) < 0;
}

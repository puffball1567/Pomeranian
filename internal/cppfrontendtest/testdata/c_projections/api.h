#ifndef C_PROJECTIONS_API_H
#define C_PROJECTIONS_API_H

#include <stdint.h>

typedef int32_t (*Transform)(int32_t);
typedef int32_t (*TransformWithContext)(int32_t, void *);

/* @borrows(left) */
/* @borrows(right) */
/* @counted_by(left: left_count) */
/* @counted_by(right: right_count) */
uint64_t sum_buffers(uint16_t left_count, const uint8_t *left, uint32_t offset,
                     const uint16_t *right, uint32_t right_count);

/* @borrows(values) */
uint32_t pair_sum(const uint16_t values[2]);

int32_t apply_transform(int32_t value, Transform transform);
int32_t apply_context(void *context, int32_t value, TransformWithContext transform);

/* @borrows(values) */
uint32_t optional_pair_sum(const uint16_t values[2]);

/* @borrows(values) */
/* @counted_by(values: count) */
uint32_t optional_counted_pair(uint16_t count, const uint16_t *values);

typedef struct Region {
    uint64_t width;
    uint64_t height;
} Region;

/* @borrows(bytes) */
/* @counted_by(bytes: byte_count) */
int32_t visit_rows(int64_t stride, const uint8_t *bytes, Region region, uint8_t byte_count);
uint32_t row_calls(void);

/* @borrows(values) */
uint64_t word_bytes(const uint16_t *values, uint64_t byte_count);

/* @borrows(dst) */
/* @counted_by(dst: count) */
int32_t fill_bytes(uint8_t count, uint8_t *dst, uint8_t value);
uint32_t fill_calls(void);

/* @borrows(dst) */
int32_t update_words(uint16_t *dst, uint16_t byte_count);

/* @borrows(dst) */
/* @counted_by(dst: count) */
int32_t fill_rows(uint8_t *dst, uint16_t count, uint8_t width, uint8_t height, uint8_t stride);

#endif

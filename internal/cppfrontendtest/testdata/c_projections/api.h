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

#endif

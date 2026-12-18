// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"

uint64_t sum_buffers(uint16_t left_count, const uint8_t *left, uint32_t offset,
                     const uint16_t *right, uint32_t right_count) {
    uint64_t total = offset;
    for (uint16_t i = 0; i < left_count; ++i)
        total += left[i];
    for (uint32_t i = 0; i < right_count; ++i)
        total += right[i];
    return total;
}

uint32_t pair_sum(const uint16_t values[2]) {
    return (uint32_t)values[0] + values[1];
}

int32_t apply_transform(int32_t value, Transform transform) {
    return transform(value);
}

int32_t apply_context(void *context, int32_t value, TransformWithContext transform) {
    return transform(value, context);
}

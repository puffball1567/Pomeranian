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

uint32_t optional_pair_sum(const uint16_t values[2]) {
    if (!values) return 9;
    return (uint32_t)values[0] + values[1];
}

uint32_t optional_counted_pair(uint16_t count, const uint16_t *values) {
    if (!values) return count == 0 ? 11 : 0;
    if (count < 2) return 0;
    if (count > 2) return 0;
    return (uint32_t)values[0] + values[1];
}

static uint32_t row_call_count;

int32_t visit_rows(int64_t stride, const uint8_t *bytes, Region region, uint8_t byte_count) {
    ++row_call_count;
    if (region.width == 0 || region.height == 0 || region.width > UINT32_MAX || stride < 0) return -7;
    const uint64_t row = region.width * 2;
    const uint64_t pitch = stride == 0 ? row : (uint64_t)stride;
    if (pitch < row || pitch > UINT32_MAX || region.height > UINT32_MAX) return -7;
    const uint64_t required = (region.height - 1) * pitch + row;
    if (!bytes || byte_count < 1 || required > byte_count) return -7;
    return bytes[0] + byte_count;
}

uint32_t row_calls(void) { return row_call_count; }

uint64_t word_bytes(const uint16_t *values, uint64_t byte_count) {
    if (values == 0) return 0;
    return byte_count;
}

static uint32_t fills;

int32_t fill_bytes(uint8_t count, uint8_t *dst, uint8_t value) {
    ++fills;
    if (!count) return dst == 0 ? 0 : -1;
    for (uint16_t i = 0; i < count; ++i)
        dst[i] = value;
    return count;
}

uint32_t fill_calls(void) { return fills; }

int32_t update_words(uint16_t *dst, uint16_t byte_count) {
    if (byte_count != 2 * sizeof(*dst)) return -1;
    dst[0] += 1;
    dst[1] += 2;
    return byte_count;
}

int32_t fill_rows(uint8_t *dst, uint16_t count, uint8_t width, uint8_t height, uint8_t stride) {
    ++fills;
    const unsigned pitch = stride ? stride : width;
    if (!width || !height || pitch < width || (height - 1u) * pitch + width > count) return -1;
    for (unsigned y = 0; y < height; ++y) {
        for (unsigned x = 0; x < width; ++x) {
            const unsigned index = y * pitch + x;
            if (index >= count) return -1;
            dst[index] = (uint8_t)(y + 1u);
        }
    }
    return height;
}

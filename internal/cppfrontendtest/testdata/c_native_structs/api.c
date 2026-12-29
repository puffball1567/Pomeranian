#include "api.h"

Reading adjust_reading(Reading value, uint32_t step) {
    value.channel += step;
    value.delta = value.delta - 3;
    value.enabled = !value.enabled;
    value.total += step;
    value.origin.x = (int16_t)(value.origin.x + 1);
    value.lanes[1][2] = (uint8_t)(value.lanes[1][2] + step);
    return value;
}

int64_t reading_digest(Reading value) {
    return (int64_t)value.channel + (int64_t)value.delta * 100 + (value.enabled ? 10000 : 0) +
           (int64_t)value.origin.x * 100000 + (int64_t)value.total + value.lanes[1][2] + value.tag;
}

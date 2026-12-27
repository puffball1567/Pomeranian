// @koichiro file
// @spatial file
// @initcheck file
extern "C" {
#include "api.h"
}
#include <cstddef>
#include <cstdio>

static_assert(sizeof(PackedReading) == 9 && alignof(PackedReading) == 1);
static_assert(offsetof(PackedReading, serial) == 1 && offsetof(PackedReading, items) == 5);
static_assert(sizeof(PackedFrame) == 18 && alignof(PackedFrame) == 2);
static_assert(offsetof(PackedFrame, token) == 2 && offsetof(PackedFrame, reading) == 6);
static_assert(offsetof(PackedFrame, trailer) == 16);

int main() {
    const PackedFrame input{2, 10, {3, 6, {2, 7}}, 8};
    const auto updated = step_frame(input);
    if (input.token != 10 || input.reading.serial != 6 || input.reading.items[0] != 2 || input.trailer != 8) {
        return 1;
    }
    const auto wrapped = step_reading(PackedReading{2, UINT32_MAX, {UINT16_MAX, 0}});
    if (wrapped.serial != 1 || wrapped.items[0] != 3 || updated.reading.items[1] != 7) {
        return 2;
    }
    std::printf("%u\n", unsigned(updated.token) + updated.reading.serial + updated.reading.items[0] + updated.trailer);
}

// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stddef.h>

_Static_assert(sizeof(PackedReading) == 9, "packed attribute size");
_Static_assert(_Alignof(PackedReading) == 1, "packed attribute alignment");
_Static_assert(offsetof(PackedReading, serial) == 1, "packed attribute offset");
_Static_assert(offsetof(PackedReading, items) == 5, "packed array offset");
_Static_assert(sizeof(PackedFrame) == 18, "pragma pack size");
_Static_assert(_Alignof(PackedFrame) == 2, "pragma pack alignment");
_Static_assert(offsetof(PackedFrame, token) == 2, "pragma pack offset");
_Static_assert(offsetof(PackedFrame, reading) == 6, "packed record offset");
_Static_assert(offsetof(PackedFrame, trailer) == 16, "trailer offset");

PackedReading step_reading(PackedReading input) {
    input.serial += input.tag;
    input.items[0] += 4;
    return input;
}

PackedFrame step_frame(PackedFrame input) {
    input.token += input.reading.items[1];
    input.reading = step_reading(input.reading);
    input.trailer += input.kind;
    return input;
}

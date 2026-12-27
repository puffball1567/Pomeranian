#ifndef POME_TEST_NATIVE_STRUCTS_H
#define POME_TEST_NATIVE_STRUCTS_H
#include <stdbool.h>
#include <stdint.h>

/* Members are out of alphabetical order. The packed record contains
   bit-fields, a zero-width separator, a nested struct and a fixed array. */
typedef struct Point { int16_t y; int16_t x; } Point;

#pragma pack(push, 1)
typedef struct Reading {
    uint8_t tag;
    int32_t delta : 5;
    uint32_t channel : 5;
    bool enabled : 1;
    uint32_t : 0;
    uint64_t total;
    Point origin;
    uint8_t lanes[2][3];
} Reading;
#pragma pack(pop)

Reading adjust_reading(Reading value, uint32_t step);
int64_t reading_digest(Reading value);
#endif

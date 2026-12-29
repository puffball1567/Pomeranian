#ifndef POME_TEST_RECORD_BIT_FIELDS_H
#define POME_TEST_RECORD_BIT_FIELDS_H
#include <stdbool.h>
#include <stdint.h>

typedef unsigned int ChannelBits;
typedef struct Reading {
    signed int delta : 4;
    unsigned int : 2;
    ChannelBits channel : 5;
    unsigned int : 0;
    bool enabled : 1;
    unsigned int quality : 6;
    int32_t marker;
} Reading;

typedef struct Frame {
    Reading readings[2];
    int32_t count;
} Frame;

Frame shift_frame(Frame input);
typedef int32_t OffsetRow[2];
typedef struct ExtendedBits {
    const uint8_t format : 3;
    int8_t small : 5;
    const int16_t trim : 12;
    uint16_t medium : 13;
    uint64_t large : 45;
    int64_t signed_large : 44;
    const OffsetRow offsets;
} ExtendedBits;

typedef struct Envelope {
    const ExtendedBits data[2];
    uint32_t epoch;
} Envelope;

Envelope exchange_envelope(Envelope input);
typedef struct CompactBits {
    const uint8_t kind : 3;
    uint8_t flags : 5;
} CompactBits;

CompactBits invert_flags(CompactBits input);
typedef struct { volatile unsigned int value : 3; } VolatileBits;
#endif

#ifndef POME_TEST_PACKED_RECORDS_H
#define POME_TEST_PACKED_RECORDS_H
#include <stdint.h>

typedef struct __attribute__((packed)) PackedReading {
#if defined(__cplusplus) && defined(POME_TEST_MEMBER_MISMATCH)
    uint32_t serial;
    uint8_t tag;
#else
    uint8_t tag;
    uint32_t serial;
#endif
    uint16_t items[2];
} PackedReading;

#if defined(__cplusplus) && defined(POME_TEST_PACK_MISMATCH)
#pragma pack(push, 4)
#else
#pragma pack(push, 2)
#endif
typedef struct PackedFrame {
    uint8_t kind;
    uint32_t token;
    PackedReading reading;
    uint16_t trailer;
} PackedFrame;
#pragma pack(pop)

PackedReading step_reading(PackedReading input);
PackedFrame step_frame(PackedFrame input);
#endif

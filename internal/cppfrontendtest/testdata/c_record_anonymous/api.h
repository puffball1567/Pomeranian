#ifndef POME_TEST_RECORD_ANONYMOUS_H
#define POME_TEST_RECORD_ANONYMOUS_H
#include <stdint.h>

typedef int16_t SampleRow[3];
typedef struct { int32_t x, y; } Point;
typedef struct {
    const int32_t tag;
    struct {
        struct { int32_t counter; const int32_t marker; };
        const SampleRow grid[2];
        Point points[2];
    };
    union { int32_t sample; };
    int32_t suffix;
} Packet;

typedef struct {
    union { int32_t integer; float floating; };
} Ambiguous;

Packet advance_packet(Packet packet);
int32_t packet_score(Packet packet);
#endif

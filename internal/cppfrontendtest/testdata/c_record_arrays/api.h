#ifndef POME_TEST_RECORD_ARRAYS_H
#define POME_TEST_RECORD_ARRAYS_H
#include <stdint.h>
#if !defined(__cplusplus) && __STDC_VERSION__ != 201710L
#error This C fixture requires C17.
#endif

typedef int32_t Row[3];
typedef struct { int32_t x, y; } Point;
typedef struct {
    Row cells[2];
    Point points[2];
    uint8_t flags[2];
} Tile;

Tile shift_tile(Tile tile);
int32_t tile_score(Tile tile);
int32_t tile_offset();
int32_t tile_offset(void);
typedef int32_t DefaultWeight(void);
DefaultWeight tile_weight;
int32_t unspecified();
typedef struct { int32_t count; int32_t values[]; } Tail;
typedef struct { int32_t *items[2]; } Addresses;
typedef struct { int32_t grid[17][16]; } LargeGrid;
#endif

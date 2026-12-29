// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"

int32_t tile_offset(void) { return 3; }
int32_t tile_weight(void) { return 2; }

Tile shift_tile(Tile tile) {
    tile.cells[1][2] += tile.points[1].y;
    tile.points[0].x = tile.cells[0][1];
    tile.flags[1] = tile.flags[0];
    return tile;
}

int32_t tile_score(Tile tile) {
    return tile.cells[1][2] + tile.points[0].x + tile.flags[1];
}

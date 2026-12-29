// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stdio.h>
int main(void) {
    const Tile input = {{{1, 4, 3}, {5, 6, 10}}, {{7, 8}, {9, 12}}, {9, 2}};
    const Tile output = shift_tile(input);
    if (input.cells[1][2] != 10 || input.points[0].x != 7 || input.flags[1] != 2) return 1;
    if (output.cells[1][2] != 22 || output.points[0].x != 4 || output.flags[1] != 9) return 2;
    printf("%d\n", tile_score(output) + tile_offset() + tile_weight() * 2);
    return 0;
}

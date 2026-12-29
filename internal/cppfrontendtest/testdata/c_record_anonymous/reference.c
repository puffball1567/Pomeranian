// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stdio.h>

int main(void) {
    const Packet input = {
        .tag = 3, .counter = 1, .marker = 5, .grid = {{2, 3, 4}, {5, 6, 7}},
        .points = {{4, 2}, {6, 1}}, .sample = 8, .suffix = 9,
    };
    const Packet output = advance_packet(input);
    if (input.counter != 1 || input.points[0].y != 2 || input.sample != 8 || input.suffix != 9) return 1;
    if (output.tag != 3 || output.marker != 5 || output.grid[1][2] != 7) return 2;
    if (output.counter != 8 || output.points[0].y != 6 || output.sample != 11 || output.suffix != 12) return 3;
    printf("%d\n", packet_score(output));
    return 0;
}

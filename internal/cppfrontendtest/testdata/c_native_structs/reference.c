#include "api.h"
#include <stdio.h>

/* Handwritten C equivalent of main.pome, compiled against the same header. */
int main(void) {
    Reading input = {.tag = 7, .delta = -14, .enabled = true, .total = 1000,
                     .origin = {.y = -2, .x = 40}, .lanes = {{1, 2, 3}, {4, 5, 250}}};
    input.channel = 97u & 31u;
    const Reading output = adjust_reading(input, 40);
    if (input.channel != 1 || input.lanes[1][2] != 250) return 1;
    if (output.channel != 9 || output.delta != 15 || output.enabled || output.origin.x != 41) return 2;
    printf("%lld\n", (long long)(reading_digest(output) + output.lanes[1][2]));
    return 0;
}

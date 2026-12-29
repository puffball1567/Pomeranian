// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stdio.h>

typedef struct Samples {
    int32_t first, second, last;
    uint64_t serial;
} Samples;

static uint32_t observe(Source *source, const Event *event, void *data) {
    (void)source;
    Samples *samples = data;
    if (event->serial == 1) samples->first = event->kind;
    if (event->serial == 2) samples->second = event->kind;
    samples->last = event->kind;
    samples->serial = event->serial;
    return 7;
}

int main(void) {
    Samples samples = {0};
    Source *source = open_source();
    if (!source) return 1;
    View *view = open_view(source);
    if (!view) { close_source(source); return 2; }
    int32_t result = read_view(view);
    close_view(view);
    uint64_t id = 0;
    if (subscribe(source, "first", observe, &samples, &id) != 0 ||
        subscribe(source, "busy", observe, &samples, &id) == 0 ||
        publish(source, 10) != 7 || publish(source, 20) != 7 ||
        publish(source, 30) != 7 || unsubscribe(source, 99) == 0 ||
        publish(source, 40) != 7 || samples.first != 10 || samples.second != 20 ||
        samples.last != 40 || samples.serial != 4 || unsubscribe(source, id) != 0 ||
        subscribe(source, "again", observe, &samples, &id) != 0 ||
        publish(source, 50) != 7 || samples.last != 50) result = 0;
    close_source(source);
    return printf("%d\n", result - live_objects()) < 0;
}

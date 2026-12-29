// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <stdlib.h>

struct Source {
    Observer observer;
    void *data;
    uint64_t serial;
    int32_t views;
};
struct View { Source *source; };
static int32_t live;
static int32_t errors;

Source *open_source(void) {
    /* @mem fixture::source_memory { alloc: malloc, free: free, owner: source } */
    Source *source = malloc(sizeof *source);
    if (!source) return NULL;
    *source = (Source){0};
    ++live;
    return source;
}

/* @frees(source) */
void close_source(Source *source) {
    if (source->views != 0) ++errors;
    if (source->observer && publish(source, -1) != 7) ++errors;
    --live;
    free(source);
}

int32_t subscribe(Source *source, const char *name, Observer callback, void *data, uint64_t *id) {
    if (!name || !callback || !data || source->observer) return -1;
    source->observer = callback;
    source->data = data;
    *id = 12;
    return 0;
}

int32_t unsubscribe(Source *source, uint64_t id) {
    if (!source->observer || id != 12) return -1;
    if (publish(source, -1) != 7) ++errors;
    source->observer = NULL;
    source->data = NULL;
    return 0;
}

uint32_t publish(Source *source, int32_t kind) {
    Event event = {kind, ++source->serial, "temporary"};
    return source->observer(source, &event, source->data);
}

View *open_view(Source *source) {
    /* @mem fixture::view_memory { alloc: malloc, free: free, owner: view } */
    View *view = malloc(sizeof *view);
    if (!view) return NULL;
    view->source = source;
    ++source->views;
    ++live;
    return view;
}

int32_t read_view(const View *view) { return view->source->views + 41; }

/* @frees(view) */
void close_view(View *view) {
    --view->source->views;
    --live;
    free(view);
}

int32_t live_objects(void) { return live + errors; }

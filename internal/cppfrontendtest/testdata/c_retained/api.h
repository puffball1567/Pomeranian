#ifndef TEST_EVENTS_H
#define TEST_EVENTS_H
#include <stdint.h>

typedef struct Source Source;
typedef struct View View;
typedef struct Event {
    int32_t kind;
    uint64_t serial;
    const char *transient;
} Event;
typedef uint32_t (*Observer)(Source *, const Event *, void *);

Source *open_source(void);
void close_source(Source *source);
int32_t subscribe(Source *source, const char *name, Observer callback, void *data, uint64_t *id);
int32_t unsubscribe(Source *source, uint64_t id);
uint32_t publish(Source *source, int32_t kind);
View *open_view(Source *source);
int32_t read_view(const View *view);
void close_view(View *view);
int32_t live_objects(void);
#endif

#ifndef POMERANIAN_STDIO_STREAMS_H
#define POMERANIAN_STDIO_STREAMS_H
#include <stdio.h>

/* setvbuf retains a caller-supplied buffer, so the import uses a helper that
   selects the buffering mode with storage allocated by the C library. */
static inline int stream_buffering(FILE *stream, int mode, size_t size) {
    return setvbuf(stream, NULL, mode, size);
}
#endif
